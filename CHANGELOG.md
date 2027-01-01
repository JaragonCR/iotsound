# Changelog

All notable changes to this project will be documented in this file.
This project adheres to [Semantic Versioning](https://semver.org/).
Releases are automated by [Versionist](https://github.com/product-os/versionist).

# v5.3.0
## (2027-01-01)

* feat(karaoke): calibrate the speaker delay at start-up [JaragonCR]
* feat(karaoke): measure the speaker delay and keep the video in sync with it [JaragonCR]

# v5.2.2
## (2027-01-01)

* docs: require merge commits and record the 5.2.2 device tests [JaragonCR]
* fix: karaoke audio and queueing, multiroom and Soloist resilience, dependency and security updates (#64) [JaragonCR]

# v5.2.1
## (2026-11-13)

* fix(supervisor): restart AirPlay too when PulseAudio is replaced underneath it [JaragonCR]
* chore(multiroom): keep snapclient's error output in the container log [JaragonCR]
* fix(multiroom): default the stream back to 32-bit [JaragonCR]
* fix(audio): a paused stream does not count as playing [JaragonCR]
* fix(multiroom): default the stream to 16-bit, keep 24 and 32 as opt-in [JaragonCR]
* feat(multiroom): carry the Snapcast stream at 32-bit by default, set by SOUND_MULTIROOM_BITS [JaragonCR]
* fix(airplay): keep Shairport's default 32-bit output [JaragonCR]
* fix(spotify): judge the Soloist inactive guard by its audio stream and restart instead of pausing [JaragonCR]
* fix(airplay): use a 45 dB flat volume curve [JaragonCR]
* fix(airplay): make the whole AirPlay volume slider audible [JaragonCR]
* fix(spotify): pause Soloist when it plays without being the active Connect device [JaragonCR]
* docs: move dated design notes and the karaoke handoff prompt to docs/archive [JaragonCR]
* docs: bring every guide in line with the code [JaragonCR]
* feat(spotify): keep the Soloist audio cache in RAM on devices with enough memory [JaragonCR]
* fix(multiroom): keep snapserver state off the SD card and stop rewriting it every 30s [JaragonCR]
* fix(audio): drop the snapclient stream rule, it mutes snapclient on WirePlumber 0.5.15 [JaragonCR]
* docs: update Alpine and Node versions named in the guides [JaragonCR]
* docs(deps): regenerate the dependency table after the bumps [JaragonCR]
* build(deps): bump Alpine from 3.23 to 3.24 in audio, hostname and bluetooth [JaragonCR]
* build(deps): bump shairport-sync from 5.2.2.2 to 5.6.3 [JaragonCR]
* build(deps): bump modernc.org/sqlite from 1.34.5 to 1.62.0 [JaragonCR]
* build(deps): bump Python from 3.13 to 3.15 in wifi-watchdog [JaragonCR]
* build(deps): bump Node.js from 24 to 26 and npm from 11.19.0 to 12.2.2 [JaragonCR]
* build(deps): bump typescript from 5.9.3 to 7.0.2 [JaragonCR]
* build(deps): bump balena-sdk from 23.2.15 to 23.2.24 [JaragonCR]
* build(deps): bump express from 5.2.1 to 5.3.0 [JaragonCR]
* chore(deps): add a dependency inventory, an upstream check script and a per-PR freshness rule [JaragonCR]

# v5.2.0
## (2026-11-12)

* feat(install): set avoid_warnings=2 on new fleets and document the override [JaragonCR]
* docs(multiroom): document stream codec options and the Raspberry Pi 3 pcm workaround [JaragonCR]
* chore(audio): log which PipeWire process exited and keep its log [JaragonCR]
* fix(supervisor): restart the Spotify service when PulseAudio is replaced underneath it [JaragonCR]
* fix(audio): stop WirePlumber restoring a Spotify volume onto snapclient's stream [JaragonCR]
* feat(spotify): optional Spotify Soloist engine with go-librespot fallback [JaragonCR]
* fix(multiroom): confirm a quiet master over unicast before dropping it [JaragonCR]
* fix(supervisor): reconcile input routing with the role whenever PulseAudio comes up [JaragonCR]

# v5.1.9
## (2026-11-11)

* feat(multiroom): master heartbeat beacon so speakers that miss the mDNS announcement still join [JaragonCR]
* chore(deps): bump axios, proxy-addr, minimatch and brace-expansion to clear 15 Dependabot alerts [JaragonCR]
* fix(supervisor): retry plugin start calls so sources come back after a clean reboot [JaragonCR]
* fix(supervisor): ship the VERSION file so /version reports the real release [JaragonCR]
* fix(watchdog): detect real playback so WiFi recovery can actually run [JaragonCR]
* fix(compose): publish PulseAudio 4317 on host loopback only [JaragonCR]
* fix(supervisor): talk to PulseAudio over loopback instead of the LAN address captured at boot [JaragonCR]
* docs: correct the Bluetooth name variable and document SOUND_SPOTIFY_ZEROCONF_BACKEND [JaragonCR]
* perf(supervisor): poll PulseAudio every 5s with one pactl call instead of two per second [JaragonCR]
* fix(multiroom): fall back to the real default when SOUND_MULTIROOM_LATENCY is invalid [JaragonCR]
* fix(bluetooth): pass the selected HCI interface to the agent [JaragonCR]
* fix(karaoke): guard the download-finished update against a failed query [JaragonCR]
* fix(karaoke): Queue, Sing Again and favorite buttons work for titles with apostrophes [JaragonCR]
* fix(karaoke): skip songs whose file is missing and cap the Invidious search time [JaragonCR]
* perf(karaoke): stop writing to SQLite on every /api/data poll [JaragonCR]
* fix(karaoke): reject non-http urls and stop yt-dlp from parsing the url as an option [JaragonCR]
* fix(karaoke): parse yt-dlp output line by line so finished downloads are not marked failed [JaragonCR]
* fix(karaoke): a song deleted while downloading no longer comes back into the queue [JaragonCR]
* fix(supervisor): return 200 from /device endpoints and 400 on a missing JSON body [JaragonCR]
* fix(supervisor): keep the configured loopback latency on live reroutes [JaragonCR]
* fix(multiroom): keep newest-source-wins correct when a device clock is behind [JaragonCR]
* fix(audio): restart the container when pipewire or wireplumber exits [JaragonCR]
* fix(audio): only unload stale mic-monitor loopbacks before loading a new one [JaragonCR]
* fix(audio): do not link the lowpass filter to a missing highpass node [JaragonCR]
* fix(audio,supervisor): resync play state so a supervisor restart mid-song does not go silent [JaragonCR]
* fix(hostname): do not reboot when the hostname PATCH fails [JaragonCR]
* fix(librespot): do not print the Spotify access token to the logs [JaragonCR]
* fix(librespot): register Spotify Connect through avahi instead of the built-in mDNS responder [JaragonCR]

# v5.1.8
## (2026-11-08)

* fix(multiroom,audio,librespot): prevent snapclient boot race onto balena-sound.input and refresh go-librespot [JaragonCR]
* fix(supervisor): use Snapcast Client.SetVolume and keep-alive RPC agent for group volume [JaragonCR]
* fix(compose): remove unsupported service.logging and container_name from wifi-watchdog [JaragonCR]
* chore(deps): bump handlebars, follow-redirects, body-parser, and zod to resolve Dependabot alerts [JaragonCR]
* docs: add AGENTS.md/CLAUDE.md and sync architecture docs and Mermaid graphs [JaragonCR]
* chore: remove dead scripts/wireplumber stubs, clean Dockerfiles and repo URLs [JaragonCR]
* audio: support numeric AUDIO_OUTPUT/AUDIO_INPUT, SOUND_VOLUME, and configurable settle sleep [JaragonCR]
* fix(supervisor): align master tiebreak, unify Snapcast/PA volume authority, and support live role/group updates [JaragonCR]
* fix(karaoke): remove unused karaoke-fetcher sidecar and avoid spurious stop signal [JaragonCR]
* fix(watchdog): honor WIFI_* env vars, check host PIDs, and skip recovery on Ethernet [JaragonCR]

# v5.1.7
## (2026-09-06)

* chore(ci): remove redundant workflows, leaving Flowzone as the only trigger [JaragonCR]
* fix(ci): add push trigger to Flowzone so merges deploy releases [JaragonCR]

# v5.1.6
## (2026-09-05)

* chore(deps): annotate dependency bump as patch [github-actions[bot]]

# v5.1.5
## (2026-09-05)

* chore(versionist): auto-maintain every release-version location [JaragonCR]
* docs: fork-rebrand links, fix stale defaults and dead references [JaragonCR]
* fix(deps): bump js-yaml to 5.x and modernize dep/Docker versions [JaragonCR]

# v5.1.4
## (2026-09-05)

* fix(librespot): install libmpg123 for upstream mp3 support [JaragonCR]

# v5.1.3
## (2026-08-06)

* chore(librespot): build go-librespot from upstream latest, drop fork [JaragonCR]

# v5.1.2
## (2026-07-25)

* fix(deps): patch flagged security advisories in sound-supervisor [JaragonCR]

# v5.1.1
## (2026-07-24)

* fix(multiroom): raise default snapcast buffer 400->600ms for high-latency sinks [JaragonCR]
* fix(multiroom): reset snapserver FLAC stream on demote to stop client segfault loop [JaragonCR]

# v5.1.0
## (2026-06-07)

* feat(multiroom): transient source-master, Option C direct-to-DAC sync, hardening [JaragonCR]
* chore(multiroom): remove dead latency knobs, default latency 0, doc cleanup, qs bump [JaragonCR]
* fix(multiroom): give SOLO an exit — promote when no master remains [JaragonCR]
* fix(multiroom): newest source wins the group (replace lowest-UUID tiebreak) [JaragonCR]
* fix(multiroom): self-heal wedged snapserver; keep unreachable masters discoverable [JaragonCR]
* fix(multiroom): Option C sink selection — match audio container, never use null default [JaragonCR]
* feat(multiroom): transient source-master + Option C direct-to-DAC sync [JaragonCR]
* docs(multiroom): add transient source-master redesign spec [JaragonCR]
* fix(multiroom): remove dead static snapserver.conf; expand sync design options [JaragonCR]
* fix(multiroom): harden election tiebreak + advert stability; add sync audit [JaragonCR]
* fix(mdns): reject balena bridge addresses [JaragonCR]

# v5.0.1
## (2026-05-16)

* fix(multiroom): harden discovery and latency calibration [JaragonCR]

# v5.0.0
## (2026-05-07)

* docs(readme): hard pass for v5.0 — remove completed version tables and stale content [JaragonCR]
* feat: v5.0 — Multiroom 2.0, Karaoke, and platform hardening [JaragonCR]
* docs: link issue #39 in README hardware tested section [JaragonCR]
* docs: add v5.0 testing matrix and hardware help-wanted [JaragonCR]
* docs: fix stale defaults and update multiroom troubleshooting [JaragonCR]
* fix(sound-supervisor): retry safeService on 423 supervisor lock [JaragonCR]
* docs: note WPA3/PMF multicast issue on Pi 3 BCM43438 [JaragonCR]
* feat(ui): show client latency role in multi-room buffer card [JaragonCR]
* fix(librespot): wait for routable network before starting daemon [JaragonCR]
* docs: document role-aware snapclient latency defaults [JaragonCR]
* feat(multiroom): role-aware snapclient latency defaults [JaragonCR]
* fix(debug): use entrypoint override for support-toolkit; document LOG_LEVEL=debug [JaragonCR]
* feat(debug): add support-toolkit container gated on LOG_LEVEL=debug [JaragonCR]
* fix(mdns): stop discovery on master to prevent advertiser interference [JaragonCR]
* fix(mdns): remove interface binding from mDNS browser [JaragonCR]
* fix(mdns): unbind advertiser from specific interface [JaragonCR]
* fix(multiroom): silence ControlSessionHTTP ENOTCONN noise in snapserver [JaragonCR]
* fix(multiroom): gate wait heartbeat behind SOUND_SUPERVISOR_DEBUG [JaragonCR]
* fix(multiroom): reduce waiting heartbeat to 5min, drop debug log [JaragonCR]
* fix(multiroom): exit with snapclient's code and log fallback check [JaragonCR]
* fix(multiroom): bind mDNS multicast to LAN interface [JaragonCR]
* fix(multiroom-client): wait indefinitely for snapcast target [JaragonCR]
* fix(hostname): reboot after apply, suppress repeated match logs [JaragonCR]
* fix(hostname): read host-config API to detect current hostname [JaragonCR]
* fix(hostname): read host-config API instead of hostname command [JaragonCR]
* fix(multiroom): host networking, fallback routing, snapclient pulse build [JaragonCR]
* fix(karaoke): stabilize local audio and volume sync [JaragonCR]
* chore(deps): harden release base images and packages [JaragonCR]
* fix(audio): target hardware sinks for volume [JaragonCR]
* fix(supervisor): manage karaoke as source plugin [JaragonCR]
* meta: mark karaoke sprint as major release [JaragonCR]
* fix(multiroom): raise standalone snapcast buffer [JaragonCR]
* feat(karaoke): isolate local audio ownership [JaragonCR]
* fix(karaoke): force 2s GOP so hls_time 2 produces 2s segments [JaragonCR]
* fix(karaoke): HLS always-on with audio; mode change only toggles speakers [JaragonCR]
* fix(karaoke): volume slider controls video.volume in stream mode [JaragonCR]
* fix(karaoke): fix nil panic, stale mode-change restart, and CPU overhead [JaragonCR]
* fix(karaoke): fix HLS out-of-order with EVENT playlist + position seek [JaragonCR]
* fix(karaoke): client-side dedup history by yt_id [JaragonCR]
* fix(karaoke): add -re to HLS ffmpeg, deduplicate history by yt_id [JaragonCR]
* fix(karaoke): drop append_list, clean HLS dir per-song, fix stream pitch shift [JaragonCR]
* fix(karaoke): show Next Up in singer view whenever now_playing+next_up exist [JaragonCR]
* fix(karaoke): stable HLS stream, Next Up while downloading, no waiting flash [JaragonCR]
* fix(karaoke): hot-swap audio mode mid-play, Next Up top-right, stop flickering [JaragonCR]
* feat(karaoke): queue advancement, audio mode, up-next screen, QR, singer view fixes [JaragonCR]
* fix(karaoke): add yt-dlp, fix search encoding, fix form parsing, add UI link [JaragonCR]
* feat(karaoke): scaffold karaoke + karaoke-fetcher containers [JaragonCR]

# v4.7.0
## (2026-05-02)

* docs: add SECURITY.md with vulnerability reporting policy [JaragonCR]
* perf(multiroom): pre-warm containers for <500ms first-play latency [JaragonCR]

# v4.6.1
## (2026-05-02)

* fix(audit): post-Multiroom-2.0 cleanup — docs, stale vars, master override [JaragonCR]
* chore: delete root package-lock.json — no dependencies, pure noise [JaragonCR]
* chore: delete package-lock.json — npm install doesn't require it [JaragonCR]
* docs: remove airplay from pending — already on shairport-sync 5.0.4 [JaragonCR]

# v4.6.0
## (2026-05-02)

* chore: trigger versionist for Multiroom 2.0 commits [JaragonCR]
* docs: update README and MULTIROOM.md for v4.6.0 Multiroom 2.0 [JaragonCR]
* feat(ui): group selector with pinned default + known groups dropdown [JaragonCR]
* chore: rename default group from 'iotsound-default' to 'default' [JaragonCR]
* feat(ui): replace mode buttons with role selector + group name input [JaragonCR]
* chore(deps): remove cote — replaced by Avahi mDNS in Multiroom 2.0 [JaragonCR]
* feat(multiroom): optimistic master promotion + fix client backoff [JaragonCR]
* fix(audio): replace WirePlumber play-detect with pactl subscribe watcher [JaragonCR]
* debug(audio): log all WirePlumber links to identify node names [JaragonCR]
* fix(audio): switch play-detect to link-based WirePlumber events [JaragonCR]
* feat(multiroom-2): lazy AUTO election + 30s stop demotion [JaragonCR]
* fix(sound-supervisor): guard Object.entries against null config values [JaragonCR]
* feat(multiroom-2): Spike-4 master election + role-gated snapserver [JaragonCR]
* fix(startup): add pulseaudio-utils and reduce PA wait noise in multiroom-client [JaragonCR]
* fix(startup): replace /dev/tcp check with pactl info in multiroom-client [JaragonCR]
* fix(logs): remove noisy mdns-browse poll log [JaragonCR]
* fix(latency): reduce audio pipeline delay from ~3s to ~650ms [JaragonCR]
* fix(resilience): add PA readiness wait and restart guards to librespot and multiroom-server [JaragonCR]
* revert(multiroom-client): remove PULSE_LATENCY_MSEC=50 from snapclient [JaragonCR]
* fix(audio): remove PipeWire quantum cap — breaks plugin controls [JaragonCR]
* fix(audio): cap PipeWire quantum and snapclient output buffer at runtime [JaragonCR]
* revert(audio): restore loopback latencies and remove quantum cap [JaragonCR]
* fix(audio): cap PipeWire quantum and reduce loopback latency [JaragonCR]
* fix(multiroom-client): use /dev/tcp PA readiness check (pactl not installed) [JaragonCR]
* fix(multiroom): wait for PulseAudio ready + pacat watchdog [JaragonCR]
* fix(multiroom): replace avahi CLI with bonjour-service pure-Node mDNS [JaragonCR]
* feat(multiroom): Avahi advertisement + mDNS discovery + group volume sync (Spike-2+3) [JaragonCR]
* fix(multiroom): set pacat capture latency to 50ms [JaragonCR]
* feat(multiroom): dynamic snapcast buffer based on connected clients [JaragonCR]
* fix(multiroom): reduce snapcast latency to 400ms with PCM codec [JaragonCR]
* fix(multiroom-client): use --player pulse to bypass ALSA entirely [JaragonCR]
* fix(multiroom-server): capture via pacat FIFO instead of ALSA-Pulse [JaragonCR]
* fix(multiroom): use explicit PCM definitions with server/device in asound.conf [JaragonCR]
* fix(multiroom): match snapserver sample rate to PipeWire default (48000Hz) [JaragonCR]
* fix(multiroom): configure ALSA pulse PCM so snapcast uses PulseAudio [JaragonCR]
* fix(multiroom): override PULSE_SERVER to gateway IP at runtime [JaragonCR]
* fix(sound-supervisor): restore GET /mode and GET /multiroom/master [JaragonCR]
* debug(audio): watch Stream/Output/Audio nodes for play detection [JaragonCR]
* debug(audio): log all WirePlumber node names to find balena-sound.input [JaragonCR]
* fix(audio): move play-detect script to WirePlumber data dir [JaragonCR]
* fix(audio): port WirePlumber play-detect to 0.5 conf+script format [JaragonCR]
* chore(audio): use print() in play-detect lua and quiet wireplumber [JaragonCR]
* chore(audio): lower wireplumber debug level and log config dirs [JaragonCR]
* chore(audio): log wireplumber version and enable debug output [JaragonCR]
* chore(audio): pipe wireplumber logs to container stdout [JaragonCR]
* chore(audio): bust docker cache to force start.sh rebuild [JaragonCR]
* fix(librespot): add missing flac runtime library [JaragonCR]
* feat(multiroom-2): role system + WirePlumber play-detect spike [JaragonCR]
* chore: ignore CLAUDE.md and .claude/ session files [JaragonCR]
* fix(librespot): add missing runtime libs and drop ALSA bridge [JaragonCR]

# v4.5.0
## (2026-04-28)

* fix(audio): add eudev and start udevd for WirePlumber ALSA discovery [JaragonCR]
* feat(deps): Wave 4 — drop balenalib from audio block [JaragonCR]
* fix(compose): align restart policies with service ownership model [JaragonCR]
* fix: correct service names in mode switch (spotify→librespot, drop upnp) [JaragonCR]
* fix: apply current mode on startup to recover stopped services [JaragonCR]
* fix(ts): widen safeService type to Promise<unknown> [JaragonCR]
* fix: harden bluetooth and airplay autostart after reboot [JaragonCR]
* fix: setMode crash, mode persistence, and librespot YAML injection [JaragonCR]
* fix(airplay): fix backend name pa→pulseaudio for shairport-sync 5.x [JaragonCR]
* feat(deps): bump airplay to shairport-sync 5.0.4, drop ALSA bridge [JaragonCR]
* fix(bluetooth): add bash and remove balenalib entrypoint call [JaragonCR]
* feat(config): default SOUND_MODE to STANDALONE for all devices [JaragonCR]
* fix(deps): add libboost-dev and libexpat1-dev to snapcast builder [JaragonCR]
* fix(deps): add ca-certificates to snapcast builder stage [JaragonCR]
* feat(deps): Wave 3B — build snapcast from source at pinned tag [JaragonCR]
* feat(deps): Wave 3A — drop balenalib from watchdog and bluetooth [JaragonCR]
* feat(ui): add multiroom on/off toggle to sound-supervisor web UI [JaragonCR]
* docs(multiroom): clarify whole-house broadcast behavior and zone control [JaragonCR]
* docs: add MULTIROOM.md — architecture, usage, and future direction [JaragonCR]
* fix(deps): add iproute2 to multiroom images for ip route lookup [JaragonCR]
* feat(deps): Wave 2 — replace private multiroom registry with Debian packages [JaragonCR]
* feat(deps): Wave 1 — drop Buster EOL and pin hostname base image [JaragonCR]

# v4.4.0
## (2026-04-25)

* docs: expand fleet variables reference to full 40+ var coverage [JaragonCR]
* feat(deps): migrate sound-supervisor to node:24-bookworm-slim [JaragonCR]

# v4.3.0
## (2026-04-24)

* feat(deps): upgrade balena-sdk 15→23, fix uuid vuln, fix PA hang [JaragonCR]

# v4.2.9
## (2026-04-22)

* chore(deps): annotate dependency bump as patch [github-actions[bot]]
* fix(ci): fix YAML/shellcheck error in annotate-dependabot workflow [JaragonCR]
* feat(ci): add workflow to annotate Dependabot PRs with Change-type: patch [JaragonCR]

# v4.2.8
## (2026-04-22)

* fix(ci): make Dependabot patch detection robust against versionist field names [JaragonCR]

# v4.2.7
## (2026-04-22)

* fix(ci): restore clean flowzone.yml — remove pull_request_target [JaragonCR]

# v4.2.6
## (2026-04-22)

* fix(ci): use branch prefix instead of actor to detect Dependabot [JaragonCR]
* fix(ci): use pull_request_target for Dependabot to access secrets [JaragonCR]

# v4.2.5
## (2026-04-22)

* fix(versionist): scan commit body for Change-type as footer fallback [JaragonCR]

# v4.2.4
## (2026-04-22)

* fix(sound-supervisor): replace hardcoded sink indexes in setMode() [JaragonCR]
* fix(sound-supervisor): add name-based sink lookup to PulseAudioWrapper [JaragonCR]
* fix(sound-supervisor): consolidate balena SDK into single BalenaClient [JaragonCR]
* fix(sound-supervisor): remove orphaned dependencies [JaragonCR]
* fix(balena): add raspberrypi5 to supportedDeviceTypes [JaragonCR]
* fix(audio): correct phase numbering in start.sh log sections [JaragonCR]
* fix(sound-supervisor): replace deprecated npm install --production [JaragonCR]
* fix(watchdog): switch to balenalib base image, drop unused packages [JaragonCR]
* fix(librespot): quote all string values in generated YAML config [JaragonCR]
* fix(airplay): vendor alsa-bridge script instead of curl | sh [JaragonCR]
* fix(librespot): pin alpine to 3.21 and vendor alsa-bridge script [JaragonCR]

# v4.2.3
## (2026-03-30)

* fix(ci): pass secrets to Flowzone with inherit [JaragonCR]

# v4.2.2
## (2026-03-30)

* fix(bluetooth): modernize agent entrypoint, fix re-pairing and restart loop [JaragonCR]

# v4.2.1
## (2026-03-03)

* fix: Add hardware audio device detection and microphone filtering [JaragonCR]

# v4.2.0
## (2026-03-03)

* feature: Hardware audio device detection with microphone filtering [JaragonCR]

# v4.1.0
## (2026-03-03)

* minor: Add WiFi watchdog service for automatic recovery [JaragonCR]

# v4.0.4
## (2026-03-03)

* patch: improve audio service initialization sequencing [JaragonCR]
* patch: improve audio service initialization sequencing [JaragonCR]
* patch: improve audio service initialization sequencing [JaragonCR]
* patch: improve audio service initialization sequencing [JaragonCR]
* patch: improve audio service initialization sequencing [JaragonCR]
* patch: improve audio service initialization sequencing [JaragonCR]

# v4.0.3
## (2026-03-03)

* patch: implement robust sink detection and fix variable expansion [JaragonCR]

# v4.0.2
## (2026-03-03)

* patch: ensure audio service starts on pipewire by checking for config files [JaragonCR]

# v4.0.1
## (2026-03-03)

* fix: validate PipeWire sink name before writing to pa config [JaragonCR]
* fix: pass FLOWZONE_TOKEN explicitly to flowzone reusable workflow [JaragonCR]
* docs: test Versionist integration [JaragonCR]
* docs: test Versionist integration [JaragonCR]
* feat: add versionist.conf.js to sync balena.yml and VERSION on release [JaragonCR]
* fix: add root package.json for Versionist version tracking [JaragonCR]

## 4.0.0 - 2026-03-02

### Major modernization of IoTSound fork

* Replace PulseAudio 15 with PipeWire + WirePlumber on Alpine 3.21
* Replace abandoned balena-audio npm package with PulseAudioWrapper
* Replace librespot with go-librespot for Spotify Connect
* Upgrade Node.js 14 → 20 LTS
* Upgrade TypeScript 3.9.7 → 5.4.5, tsconfig target ES2022
* Fix 13 CVEs via Dependabot (axios, express, async, lodash, js-yaml, braces, socket.io-parser and more)
* Fix hostname variable resolution (Day 1 issue)
* Modernize bluetooth plugin: vendor bluetooth-agent, upgrade Python 3.8 → 3.12
* Remove git clone at build time pattern from bluetooth container
* Add Versionist / Flowzone integration for automated versioning
* Add COMMIT_RULES.md for contribution guidelines
