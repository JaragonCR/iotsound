package main

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"math/cmplx"
	"os/exec"
	"strconv"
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
		delay, score, err := measureDelay(ctx, filename, songStart, pitch)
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

func measureDelay(ctx context.Context, filename string, songStart time.Time, pitch float64) (int, float64, error) {
	sink := micMonitorSink()
	if sink == "balena-sound.input" {
		return 0, 0, errors.New("no hardware sink to listen to")
	}
	rec, recStart, err := captureMonitor(ctx, sink)
	if err != nil {
		return 0, 0, err
	}
	// Where the song clock was when the recording began. The speakers are at or behind it.
	clock := recStart.Sub(songStart).Seconds()
	refStart := math.Max(0, clock-syncMaxDelaySec)
	ref, err := decodeSection(ctx, filename, refStart, clock-refStart+syncCaptureSec+0.5)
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
func captureMonitor(ctx context.Context, sink string) ([]float64, time.Time, error) {
	ctx, cancel := context.WithTimeout(ctx, (syncCaptureSec+5)*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "parec", "--device="+sink+".monitor", "--format=s16le",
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

	want := syncCaptureSec * syncRate * 2
	buf := make([]byte, 0, want)
	chunk := make([]byte, 4096)
	var start time.Time
	for len(buf) < want {
		n, err := out.Read(chunk)
		if n > 0 {
			buf = append(buf, chunk[:n]...)
			// Chunks only ever arrive late, so the earliest estimate is the best one.
			est := time.Now().Add(-time.Duration(len(buf)/2) * time.Second / syncRate)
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
		"-vn", "-ac", "1", "-ar", strconv.Itoa(syncRate), "-f", "s16le", "-")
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

func samples(b []byte) []float64 {
	s := make([]float64, len(b)/2)
	for i := range s {
		s[i] = float64(int16(binary.LittleEndian.Uint16(b[2*i:])))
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
