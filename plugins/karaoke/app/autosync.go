package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"math/cmplx"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Automatic A/V sync.
//
// Speaker audio reaches the DAC late: player start-up, loopbacks and the Snapcast buffer all
// add delay, and it varies with the multiroom settings. Instead of guessing, record the
// monitor of the hardware sink for a few seconds, find that audio in the song file by
// cross-correlation, and tell the video page how far behind the song clock the speakers are.

const (
	syncRate          = 4000 // Hz, enough to tell where we are in a song, cheap on a Pi
	syncCaptureSec    = 8
	syncMaxDelaySec   = 6
	syncAgreeMs       = 80   // two measurements this close confirm each other
	syncDefaultDelay  = 1300 // before the first measurement: 700 ms Snapcast + hops + start-up
	syncMinScore      = 0.25
	syncMinPeakRatio  = 1.25
	syncMaxAttempts   = 8
	syncAttemptPause  = 4 * time.Second
	autoDelayKey      = "auto_delay_ms"
	syncTrimKey       = "sync_trim_ms"
	syncTrimLimitMs   = 5000
	syncTrimRoundToMs = 10
	primeCaptureSec   = 4
	primeLevel        = 0.002 // about -54 dBFS: clear in the digital monitor, lost in the room
)

var (
	autoDelayMu sync.Mutex
	autoDelayMs = -1 // -1: not loaded yet
)

// autoDelay is the last confirmed speaker delay. It is stored, so the first song after a
// restart starts from the previous measurement.
func autoDelay() int {
	autoDelayMu.Lock()
	defer autoDelayMu.Unlock()
	if autoDelayMs < 0 {
		v, err := strconv.Atoi(configGet(autoDelayKey, strconv.Itoa(syncDefaultDelay)))
		if err != nil || v < 0 || v > syncMaxDelaySec*1000 {
			v = syncDefaultDelay
		}
		autoDelayMs = v
	}
	return autoDelayMs
}

func setAutoDelay(ms int) {
	autoDelayMu.Lock()
	autoDelayMs = ms
	autoDelayMu.Unlock()
	configSet(autoDelayKey, strconv.Itoa(ms))
}

// runAutoSync measures until a result is confirmed by the stored value or by the measurement
// before it, so one bad match cannot move the video.
func runAutoSync(ctx context.Context, filename string, songStart time.Time, pitch float64) {
	previous := autoDelay()
	wait := time.Duration(previous)*time.Millisecond + 2*time.Second
	for attempt := 1; attempt <= syncMaxAttempts; attempt++ {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		wait = syncAttemptPause
		delay, score, err := measureDelay(ctx, filename, songStart, pitch, syncCaptureSec)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			logDebugf("[sync] attempt %d: %v", attempt, err)
			continue
		}
		logDebugf("[sync] attempt %d: speakers %d ms behind (score %.2f)", attempt, delay, score)
		if abs(delay-previous) <= syncAgreeMs {
			setAutoDelay(delay)
			logInfof("[sync] speakers are %d ms behind, video follows", delay)
			return
		}
		previous = delay
	}
	logWarnf("[sync] could not measure the speaker delay, keeping %d ms", autoDelay())
}

// ── Calibration at start-up ──────────────────────────────────────────────────

var (
	primeMu     sync.Mutex
	primeCancel context.CancelFunc // set while calibrating
	primeDone   chan struct{}
)

// primeWorker measures the delay once after every start, so the first singer already has the
// right value. Settings that change the delay restart the services, so a start is also when
// the stored value may be out of date.
func primeWorker() {
	time.Sleep(20 * time.Second) // let the audio and multiroom services settle
	for attempt := 1; attempt <= 60; attempt++ {
		if speakersIdle() {
			delay, err := prime()
			if err == nil {
				logInfof("[sync] calibrated: speakers are %d ms behind", delay)
				return
			}
			logDebugf("[sync] calibration attempt %d: %v", attempt, err)
		}
		time.Sleep(30 * time.Second)
	}
	logWarnf("[sync] never found a quiet moment to calibrate, the first song will")
}

// speakersIdle is true when neither this device nor its group is playing anything.
func speakersIdle() bool {
	stateMu.Lock()
	idle := playerState == "idle"
	stateMu.Unlock()
	if !idle {
		return false
	}
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(soundSuper + "/multiroom/master")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	master, err := io.ReadAll(io.LimitReader(resp.Body, 256))
	if err != nil || resp.StatusCode != http.StatusOK || len(bytes.TrimSpace(master)) > 0 {
		return false // another speaker may be playing to the group
	}
	sinks, err := exec.Command("pactl", "list", "short", "sinks").Output()
	if err != nil {
		return false
	}
	inputs, err := exec.Command("pactl", "list", "short", "sink-inputs").Output()
	if err != nil {
		return false
	}
	return !sinkInUse(string(sinks), string(inputs), "balena-sound.input")
}

// sinkInUse reads the tab separated `pactl list short` tables.
func sinkInUse(sinks, inputs, name string) bool {
	id := ""
	for _, line := range strings.Split(sinks, "\n") {
		if f := strings.Fields(line); len(f) > 1 && f[1] == name {
			id = f[0]
		}
	}
	if id == "" {
		return true // the audio service is not ready
	}
	for _, line := range strings.Split(inputs, "\n") {
		if f := strings.Fields(line); len(f) > 1 && f[1] == id {
			return true
		}
	}
	return false
}

// prime plays noise too quiet to hear through the same path as a song and measures it.
func prime() (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	done := make(chan struct{})
	primeMu.Lock()
	primeCancel, primeDone = cancel, done
	primeMu.Unlock()
	defer func() {
		cancel()
		primeMu.Lock()
		primeCancel = nil
		primeMu.Unlock()
		close(done)
	}()

	noise := filepath.Join(dataPath, "calibration.wav")
	if out, err := exec.CommandContext(ctx, "ffmpeg", "-y", "-hide_banner", "-loglevel", "error", "-nostdin",
		"-f", "lavfi", "-i", fmt.Sprintf("anoisesrc=colour=white:sample_rate=48000:seed=7:duration=35:amplitude=%g", primeLevel),
		"-ac", "2", "-c:a", "pcm_f32le", noise).CombinedOutput(); err != nil {
		return 0, fmt.Errorf("noise file: %w (%s)", err, bytes.TrimSpace(out))
	}
	defer os.Remove(noise)

	notifyPlayback(true)
	if ctx.Err() != nil {
		return 0, ctx.Err()
	}
	start := time.Now()
	cmd := makePipeWireCmd(noise, 0, 1, 0)
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	defer func() { killCmd(cmd); cmd.Wait() }()

	// The multiroom server takes up to two seconds to join, plus the delay itself.
	wait, previous := 5*time.Second, -1
	for {
		select {
		case <-ctx.Done():
			return 0, errors.New("no steady result")
		case <-time.After(wait):
		}
		wait = 500 * time.Millisecond
		delay, score, err := measureDelay(ctx, noise, start, 1, primeCaptureSec)
		if err != nil {
			logDebugf("[sync] calibration: %v", err)
			continue
		}
		logDebugf("[sync] calibration: %d ms (score %.2f)", delay, score)
		if previous >= 0 && abs(delay-previous) <= syncAgreeMs/2 {
			setAutoDelay(delay)
			return delay, nil
		}
		previous = delay
	}
}

// stopPrime clears the way for a song.
func stopPrime() {
	primeMu.Lock()
	cancel, done := primeCancel, primeDone
	primeMu.Unlock()
	if cancel != nil {
		cancel()
		<-done
	}
}

func measureDelay(ctx context.Context, filename string, songStart time.Time, pitch float64, seconds int) (int, float64, error) {
	sink := micMonitorSink()
	if sink == "balena-sound.input" {
		return 0, 0, errors.New("no hardware sink to listen to")
	}
	rec, recStart, err := captureMonitor(ctx, sink, seconds)
	if err != nil {
		return 0, 0, err
	}
	// Where the song clock was when the recording began. The speakers are at or behind it.
	clock := recStart.Sub(songStart).Seconds()
	refStart := math.Max(0, clock-syncMaxDelaySec)
	ref, err := decodeSection(ctx, filename, refStart, clock-refStart+float64(seconds)+0.5)
	if err != nil {
		return 0, 0, err
	}
	rate := float64(syncRate)
	recCh, refCh := [][]float64{whiten(rec)}, [][]float64{whiten(ref)}
	if pitch != 1 {
		recCh, refCh = melody(rec, 1), melody(ref, 1/pitch)
		rate /= melodyHop
	}
	lag, score, err := findOffset(recCh, refCh, int(rate/10))
	if err != nil {
		return 0, score, err
	}
	delay := int(math.Round((clock - refStart - float64(lag)/rate) * 1000))
	if delay < 0 || delay > syncMaxDelaySec*1000 {
		return 0, score, fmt.Errorf("implausible delay %d ms", delay)
	}
	return delay, score, nil
}

// captureMonitor records what the sink plays and works out when the first sample was played.
func captureMonitor(ctx context.Context, sink string, seconds int) ([]float64, time.Time, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Duration(seconds+5)*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "parec", "--device="+sink+".monitor", "--format=float32le",
		"--rate="+strconv.Itoa(syncRate), "--channels=1", "--latency-msec=40", "--raw",
		"--client-name=karaoke-sync")
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, time.Time{}, err
	}
	if err := cmd.Start(); err != nil {
		return nil, time.Time{}, err
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()

	want := seconds * syncRate * 4
	buf := make([]byte, 0, want)
	chunk := make([]byte, 4096)
	var start time.Time
	for len(buf) < want {
		n, err := out.Read(chunk)
		if n > 0 {
			buf = append(buf, chunk[:n]...)
			// Chunks only ever arrive late, so the earliest estimate is the best one.
			est := time.Now().Add(-time.Duration(len(buf)/4) * time.Second / syncRate)
			if start.IsZero() || est.Before(start) {
				start = est
			}
		}
		if err != nil {
			return nil, time.Time{}, fmt.Errorf("recording stopped early: %w", err)
		}
	}
	return samples(buf), start, nil
}

func decodeSection(ctx context.Context, filename string, from, length float64) ([]float64, error) {
	cmd := exec.CommandContext(ctx, "ffmpeg", "-hide_banner", "-loglevel", "error", "-nostdin",
		"-ss", fmt.Sprintf("%.3f", from), "-t", fmt.Sprintf("%.3f", length), "-i", filename,
		"-vn", "-ac", "1", "-ar", strconv.Itoa(syncRate), "-f", "f32le", "-")
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	b, readErr := io.ReadAll(out)
	if err := cmd.Wait(); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	return samples(b), readErr
}

// samples decodes 32-bit floats, scaled to the 16-bit range. Float keeps the very quiet
// calibration noise intact.
func samples(b []byte) []float64 {
	s := make([]float64, len(b)/4)
	for i := range s {
		s[i] = 32768 * float64(math.Float32frombits(binary.LittleEndian.Uint32(b[4*i:])))
	}
	return s
}

// whiten is a first difference: it keeps heavy bass from dominating the match.
func whiten(s []float64) []float64 {
	o := make([]float64, len(s))
	for i := 1; i < len(s); i++ {
		o[i] = s[i] - s[i-1]
	}
	return o
}

const (
	melodyFrame = 256            // 64 ms, resolves notes
	melodyHop   = syncRate / 200 // 5 ms
)

// melody turns audio into loudness over time at a set of frequencies. A key change moves every
// frequency by the same factor and breaks the waveform match, so read the original song at
// scale 1/pitch and the two line up again.
func melody(s []float64, scale float64) [][]float64 {
	frames := 0
	if len(s) >= melodyFrame {
		frames = (len(s)-melodyFrame)/melodyHop + 1
	}
	var bins []float64
	for b := 8.0; b < 80; b += 2 { // 125 to 1250 Hz in the recording
		bins = append(bins, b*scale)
	}
	out := make([][]float64, len(bins))
	for c := range out {
		out[c] = make([]float64, frames)
	}
	x := make([]complex128, melodyFrame)
	for f := 0; f < frames; f++ {
		for i := range x {
			w := 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/melodyFrame)
			x[i] = complex(w*s[f*melodyHop+i], 0)
		}
		fft(x, false)
		for c, b := range bins {
			k, frac := int(b), b-math.Floor(b)
			if k+1 < melodyFrame/2 {
				out[c][f] = math.Log1p(cmplx.Abs(x[k])*(1-frac) + cmplx.Abs(x[k+1])*frac)
			}
		}
	}
	for _, ch := range out {
		mean := 0.0
		for _, v := range ch {
			mean += v / float64(len(ch))
		}
		for i := range ch {
			ch[i] -= mean
		}
	}
	return out
}

// findOffset returns where rec sits inside ref, by normalised cross-correlation summed over
// channels. It refuses a weak match, or one with a close rival (a repeating beat) more than
// guard samples away.
func findOffset(rec, ref [][]float64, guard int) (int, float64, error) {
	recLen, refLen := len(rec[0]), len(ref[0])
	lags := refLen - recLen + 1
	if recLen == 0 || lags < 1 {
		return 0, 0, errors.New("not enough audio to compare")
	}
	n := 1
	for n < refLen+recLen {
		n <<= 1
	}
	match := make([]float64, lags)
	energy := make([]float64, refLen+1)
	recEnergy := 0.0
	for c := range rec {
		a, b := make([]complex128, n), make([]complex128, n)
		sum := 0.0
		for i, v := range ref[c] {
			a[i] = complex(v, 0)
			sum += v * v
			energy[i+1] += sum
		}
		for i, v := range rec[c] {
			b[i] = complex(v, 0)
			recEnergy += v * v
		}
		fft(a, false)
		fft(b, false)
		for i := range a {
			a[i] *= cmplx.Conj(b[i])
		}
		fft(a, true)
		for l := range match {
			match[l] += real(a[l])
		}
	}
	scores := make([]float64, lags)
	best := 0
	for l := range scores {
		if d := math.Sqrt(recEnergy * (energy[l+recLen] - energy[l])); d > 1e-9 {
			scores[l] = match[l] / d
		}
		if scores[l] > scores[best] {
			best = l
		}
	}
	rival := 0.0
	for l, s := range scores {
		if abs(l-best) > guard && s > rival {
			rival = s
		}
	}
	if scores[best] < syncMinScore {
		return 0, scores[best], fmt.Errorf("no clear match (score %.2f)", scores[best])
	}
	if scores[best] < rival*syncMinPeakRatio {
		return 0, scores[best], fmt.Errorf("ambiguous match (%.2f against %.2f)", scores[best], rival)
	}
	return best, scores[best], nil
}

// fft is an in-place radix-2 transform; len(x) must be a power of two.
func fft(x []complex128, inverse bool) {
	n := len(x)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			x[i], x[j] = x[j], x[i]
		}
	}
	sign := -2 * math.Pi
	if inverse {
		sign = -sign
	}
	for size := 2; size <= n; size <<= 1 {
		half := size / 2
		tw := make([]complex128, half)
		for k := range tw {
			tw[k] = cmplx.Rect(1, sign*float64(k)/float64(size))
		}
		for i := 0; i < n; i += size {
			for k := 0; k < half; k++ {
				u, v := x[i+k], x[i+k+half]*tw[k]
				x[i+k], x[i+k+half] = u+v, u-v
			}
		}
	}
	if inverse {
		for i := range x {
			x[i] /= complex(float64(n), 0)
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
