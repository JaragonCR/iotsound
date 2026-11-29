#!/bin/bash
set -e

SOUND_SUPERVISOR_PORT=${SOUND_SUPERVISOR_PORT:-80}
SOUND_SUPERVISOR="localhost:$SOUND_SUPERVISOR_PORT"
# host networking: audio and sound-supervisor share the host network stack
export PULSE_SERVER="tcp:127.0.0.1:4317"
# Wait for sound supervisor to start
while ! curl --silent --output /dev/null "$SOUND_SUPERVISOR/ping"; do sleep 5; echo "Waiting for sound supervisor to start at $SOUND_SUPERVISOR"; done

# Get mode from sound supervisor.
# mode: default to MULTI_ROOM
MODE=$(curl --silent "$SOUND_SUPERVISOR/mode" || true)

# Multi-room server can't run properly in some platforms because of resource constraints, so we disable them
declare -A blacklisted=(
  ["raspberry-pi"]=0
  ["raspberry-pi2"]=1
)

if [[ -n "${blacklisted[$BALENA_DEVICE_TYPE]}" ]]; then
  echo "Multi-room server blacklisted for $BALENA_DEVICE_TYPE. Exiting..."

  if [[ "$MODE" == "MULTI_ROOM" ]]; then
    echo "Multi-room has been disabled on this device type due to performance constraints."
    echo "You should use this device with role='join' if you have other devices in the fleet, or role='disabled' if this is your only device."
  fi
  exit 0
fi

if [[ "$MODE" == "MULTI_ROOM" ]]; then
  echo "Starting multi-room server..."

  # Default 600ms: high-latency output sinks (e.g. Pi 3 HDMI/mailbox, ~450-500ms) underrun
  # with a 400ms buffer, so the out-of-box value must clear typical sink latency + margin.
  # Override per-fleet/device with SOUND_MULTIROOM_BUFFER_MS for lower-latency hardware.
  REQUESTED_BUFFER_MS=${SOUND_MULTIROOM_BUFFER_MS:-600}
  CLIENT_LATENCY_MS=${SOUND_MULTIROOM_LATENCY:-0}
  if ! [[ "$REQUESTED_BUFFER_MS" =~ ^[0-9]+$ ]]; then
    echo "[multiroom-server] WARN: invalid SOUND_MULTIROOM_BUFFER_MS '$REQUESTED_BUFFER_MS', falling back to 600ms"
    REQUESTED_BUFFER_MS=600
  fi
  if ! [[ "$CLIENT_LATENCY_MS" =~ ^-?[0-9]+$ ]]; then
    echo "[multiroom-server] WARN: invalid SOUND_MULTIROOM_LATENCY '$CLIENT_LATENCY_MS', falling back to 0ms"
    CLIENT_LATENCY_MS=0
  fi

  MIN_BUFFER_MS=$(( CLIENT_LATENCY_MS + 100 ))
  if [ "$MIN_BUFFER_MS" -lt 100 ]; then
    MIN_BUFFER_MS=100
  fi

  BUFFER_MS="$REQUESTED_BUFFER_MS"
  if [ "$BUFFER_MS" -lt "$MIN_BUFFER_MS" ]; then
    BUFFER_MS="$MIN_BUFFER_MS"
  fi
  echo "- Snapcast buffer: ${BUFFER_MS}ms (requested ${REQUESTED_BUFFER_MS}ms, minimum ${MIN_BUFFER_MS}ms)"

  # Stream codec. flac (lossless, ~half the bandwidth of pcm) is snapcast's default and
  # is more robust on lossy WiFi — fewer burst-induced dropouts. pcm has zero codec
  # latency but heavier bandwidth. A/B these on hardware via SOUND_MULTIROOM_CODEC.
  CODEC="${SOUND_MULTIROOM_CODEC:-flac}"
  case "$CODEC" in
    pcm|flac|ogg|opus) ;;
    *) echo "[multiroom-server] WARN: invalid SOUND_MULTIROOM_CODEC '$CODEC', using flac"; CODEC="flac" ;;
  esac
  echo "- Snapcast codec: ${CODEC}"

  # Stream bit depth. Sources go up to 24-bit (Spotify lossless) and PipeWire mixes in 32-bit
  # float, so 32 is the default. Snapcast carries 24-bit in a 32-bit container, so on pcm 24
  # and 32 cost the same (3.1 Mbit/s; 16-bit is 1.5). A Raspberry Pi 3 on 2.4 GHz Wi-Fi carried
  # 3.1 Mbit/s both ways in testing. The lossy codecs always encode 16-bit.
  BITS=$(printf '%s' "${SOUND_MULTIROOM_BITS:-32}" | tr -cd '0-9')
  case "$BITS" in
    16|24|32) ;;
    *) echo "[multiroom-server] WARN: invalid SOUND_MULTIROOM_BITS '${SOUND_MULTIROOM_BITS:-}', using 32"; BITS=32 ;;
  esac
  case "$CODEC" in
    opus|ogg) [ "$BITS" != 16 ] && echo "- ${CODEC} is lossy and encodes 16-bit: using 16-bit"; BITS=16 ;;
  esac
  case "$BITS" in
    16) PACAT_FORMAT=s16le ;;
    24) PACAT_FORMAT=s24-32le ;;
    32) PACAT_FORMAT=s32le ;;
  esac
  SAMPLE_FORMAT="48000:${BITS}:2"
  echo "- Snapcast sample format: ${SAMPLE_FORMAT}"

  # snapserver rewrites server.json in datadir, synchronously on its only I/O thread, on every
  # client connect and volume change. On the container filesystem that is an SD card write: when
  # the card was busy (image pull, log rotation, Spotify caching a lossless track) the write
  # blocked for seconds, snapserver stopped reading audio and every speaker went silent. Keep
  # the state in RAM. Nothing in it needs to survive a restart: the supervisor re-applies volume.
  SNAP_DATADIR=/dev/shm/snapcast
  mkdir -p "$SNAP_DATADIR"

  # Write dynamic snapserver config with the current effective buffer
  cat > /tmp/snapserver.conf << SNAPEOF
[server]
datadir = ${SNAP_DATADIR}/

[http]
enabled = true
bind_to_address = 0.0.0.0
port = 1780
doc_root = /var/www/

[stream]
stream = pipe:///tmp/snapserver-audio?name=balenaSound&sampleformat=${SAMPLE_FORMAT}&codec=${CODEC}&bufferMs=${BUFFER_MS}
sampleformat = ${SAMPLE_FORMAT}

[logging]
filter = *:error,ControlSessionHTTP:fatal
SNAPEOF

  FIFO=/tmp/snapserver-audio
  rm -f "$FIFO"
  mkfifo "$FIFO"

  # PACAT_PID is global — updated by start_pacat() and read by the watchdog.
  PACAT_PID=""

  start_pacat() {
    # Wait for snapcast.monitor to exist before starting — prevents the startup
    # race where the audio container hasn't loaded the snapcast sink module yet.
    # Timeout after 120s so the container exits and on-failure restarts it if PA is down.
    local waited=0
    until PULSE_SERVER="tcp:127.0.0.1:4317" pactl list short sources 2>/dev/null | grep -q "snapcast.monitor"; do
      echo "[pacat] Waiting for PulseAudio snapcast.monitor... (${waited}s)"
      sleep 2
      waited=$((waited + 2))
      if [ "$waited" -ge 120 ]; then
        echo "[pacat] ERROR: snapcast.monitor unavailable after 120s — exiting for container restart"
        exit 1
      fi
    done
    PULSE_SERVER="tcp:127.0.0.1:4317" pacat \
      --record \
      --device=snapcast.monitor \
      --format=${PACAT_FORMAT} \
      --rate=48000 \
      --channels=2 \
      --raw \
      --latency-msec=${SOUND_MULTIROOM_CAPTURE_MS:-50} \
      > "$FIFO" &
    PACAT_PID=$!
    echo "[pacat] Started (PID: $PACAT_PID)"
  }

  # Stop pacat in place (transient-master demotion). snapserver stays alive; the FIFO
  # write-end is released separately (see release_fifo) so the stream resets cleanly.
  stop_pacat() {
    if [[ -n "$PACAT_PID" ]] && kill -0 "$PACAT_PID" 2>/dev/null; then
      echo "[pacat] Stopping (PID $PACAT_PID)"
      kill "$PACAT_PID" 2>/dev/null || true
      wait "$PACAT_PID" 2>/dev/null || true
    fi
    PACAT_PID=""
  }

  # FIFO write-end lifecycle (fd 3). The write-end is held open ONLY while this device is
  # the sourcing master:
  #  - Held WHILE ACTIVE so a pacat crash/restart mid-song never drops the last writer →
  #    snapserver sees no EOF and playback stays seamless across pacat recovery.
  #  - RELEASED ON DEMOTE so snapserver reads EOF and the pipe stream goes cleanly idle.
  #    On the next promote it re-emits a fresh FLAC header to (re)connecting clients.
  # This is the wedge fix: previously fd 3 was held open forever, so a demote→promote left
  # snapserver's FLAC encoder mid-stream with no fresh header → reconnecting snapclients
  # segfaulted. Tying the write-end to the active state lets snapserver reset the stream.
  HOLDING_FIFO=0
  hold_fifo() {
    if [[ "$HOLDING_FIFO" == "0" ]]; then
      # Open read-write (<>) rather than write-only (>): on Linux this never blocks,
      # so a re-open on promote cannot hang the reconcile loop even if snapserver is
      # momentarily not reading. We only ever hold it (never read fd 3), so snapserver
      # still consumes all of pacat's data.
      exec 3<>"$FIFO"
      HOLDING_FIFO=1
    fi
  }
  release_fifo() {
    if [[ "$HOLDING_FIFO" == "1" ]]; then
      exec 3>&-
      HOLDING_FIFO=0
      echo "[multiroom-server] Released FIFO write-end — stream idle until next promote"
    fi
  }

  # Returns "active", "inactive", or "unreachable" when sound-supervisor does not answer
  # (e.g. while sound-supervisor restarts). Holding the current state on "unreachable"
  # keeps pacat and the FIFO open so a supervisor restart never cuts an active stream.
  supervisor_active_state() {
    local body
    if ! body=$(curl -sf -m 2 "$SOUND_SUPERVISOR/multiroom/active" 2>/dev/null); then
      echo "unreachable"
      return 0
    fi
    if printf '%s' "$body" | grep -q '"active":true'; then
      echo "active"
    else
      echo "inactive"
    fi
  }

  # True only when snapserver is actually accepting JSON-RPC on 1780. boost.asio leaves
  # snapserver ALIVE after an acceptor bind failure (the "Address already in use" race
  # during a container update, when the previous snapserver still holds the host ports),
  # so a process-liveness check is not enough — clients would connect to nothing and play
  # silence. This is the real health signal.
  snapserver_listening() {
    curl -sf -m 2 -X POST -H 'Content-Type: application/json' \
      --data '{"id":0,"jsonrpc":"2.0","method":"Server.GetStatus"}' \
      http://localhost:1780/jsonrpc >/dev/null 2>&1
  }

  # Start snapserver in background (it blocks on FIFO open until a writer appears).
  /usr/bin/snapserver --config /tmp/snapserver.conf &
  SNAPSERVER_PID=$!

  # Open the FIFO write-end once at startup so snapserver's blocking pipe-open completes
  # and it can bind its control/stream ports. From here the write-end is reconciled against
  # the active state in the loop below (held while sourcing, released on demote).
  hold_fifo

  # Confirm snapserver actually bound its ports before doing anything else. If it is wedged
  # (alive but not listening, e.g. a port still held by a previous instance), exit so the
  # container restarts cleanly and rebinds, instead of silently serving no audio.
  _sn_wait=0
  until snapserver_listening; do
    if ! kill -0 "$SNAPSERVER_PID" 2>/dev/null; then
      echo "[multiroom-server] snapserver exited during startup — restarting container"; exit 1
    fi
    _sn_wait=$((_sn_wait + 1))
    if [ "$_sn_wait" -ge 15 ]; then
      echo "[multiroom-server] snapserver not listening after 30s (port conflict?) — restarting container"
      kill "$SNAPSERVER_PID" 2>/dev/null || true; exit 1
    fi
    sleep 2
  done

  # Reconcile loop: pacat runs only while the supervisor reports this device as the
  # SOURCING master (/multiroom/active). Promotion and demotion are an in-place pacat
  # start/stop — snapserver stays up, so there is no container churn and no audio-graph
  # teardown. The FIFO write-end is held while active and released on demote so snapserver
  # resets its FLAC stream between sessions (see hold_fifo/release_fifo). Also covers pacat
  # crash recovery, and self-heals a snapserver that stops listening mid-life.
  POLL_S="${SOUND_MULTIROOM_POLL_S:-2}"
  echo "[multiroom-server] snapserver listening on 1780 — reconciling pacat against /multiroom/active (every ${POLL_S}s)"
  _unhealthy=0
  while kill -0 "$SNAPSERVER_PID" 2>/dev/null; do
    if snapserver_listening; then
      _unhealthy=0
    else
      _unhealthy=$((_unhealthy + 1))
      if [ "$_unhealthy" -ge 5 ]; then
        echo "[multiroom-server] snapserver alive but not listening — restarting container"
        kill "$SNAPSERVER_PID" 2>/dev/null || true; exit 1
      fi
    fi
    case "$(supervisor_active_state)" in
      active)
        # Hold the write-end while sourcing so a pacat crash/restart stays seamless.
        hold_fifo
        if [[ -z "$PACAT_PID" ]] || ! kill -0 "$PACAT_PID" 2>/dev/null; then
          [[ -n "$PACAT_PID" ]] && echo "[pacat-watchdog] pacat exited — restarting"
          start_pacat
        fi
        ;;
      inactive)
        if [[ -n "$PACAT_PID" ]]; then
          echo "[multiroom-server] Demoted — stopping pacat in place"
          stop_pacat
        fi
        # Release the write-end after pacat is down so snapserver reads EOF and resets the
        # stream — the next promote emits a fresh FLAC header instead of a wedged mid-stream.
        release_fifo
        ;;
      unreachable)
        # Keep current state while sound-supervisor restarts; still recover pacat if it died
        # while we were actively sourcing.
        if [[ -n "$PACAT_PID" ]] && ! kill -0 "$PACAT_PID" 2>/dev/null; then
          echo "[pacat-watchdog] pacat exited while supervisor unreachable — restarting"
          start_pacat
        fi
        ;;
    esac
    sleep "$POLL_S"
  done

  wait "$SNAPSERVER_PID"
else
  echo "Multi-room server disabled. Exiting..."
  exit 0
fi
