package main

import (
	"math"
	"math/rand"
	"testing"
)

// song makes a repeating beat under a melody that changes, the hard case for matching.
func song(n int, pitch float64) []float64 {
	r := rand.New(rand.NewSource(1))
	s := make([]float64, n)
	freq, phase := 300.0, 0.0
	for i := range s {
		if i%(syncRate/4) == 0 {
			freq = 200 + 700*r.Float64()
		}
		phase += 2 * math.Pi * freq * pitch / syncRate
		beat := math.Exp(-float64(i%(syncRate/2)) / 200)
		note := math.Exp(-float64(i%(syncRate/4)) / 600)
		s[i] = 4000*beat*math.Sin(2*math.Pi*80*pitch*float64(i)/syncRate) + 3000*note*math.Sin(phase)
	}
	return s
}

// wave is how measureDelay feeds an unpitched song to findOffset.
func wave(s []float64) [][]float64 { return [][]float64{whiten(s)} }

func TestFindOffset(t *testing.T) {
	const at = 17321
	for _, semitones := range []float64{0, 3, -5} {
		pitch := math.Pow(2, semitones/12)
		ref, played := song(14*syncRate, 1), song(14*syncRate, pitch)
		r := rand.New(rand.NewSource(2))
		rec := make([]float64, syncCaptureSec*syncRate)
		for i := range rec { // quieter, with a singer's worth of noise on top
			rec[i] = 0.3*played[at+i] + 200*r.NormFloat64()
		}
		recCh, refCh, hop := wave(rec), wave(ref), 1
		if pitch != 1 {
			recCh, refCh, hop = melody(rec, 1), melody(ref, 1/pitch), melodyHop
		}
		lag, score, err := findOffset(recCh, refCh, syncRate/hop/10)
		if err != nil || abs(lag*hop-at) > 2*melodyHop {
			t.Errorf("%+.0f semitones: found %d, want %d, score %.2f, err %v", semitones, lag*hop, at, score, err)
		}
	}
}

func TestFindOffsetRejectsOtherAudio(t *testing.T) {
	r := rand.New(rand.NewSource(3))
	rec := make([]float64, syncCaptureSec*syncRate)
	silence := make([]float64, len(rec))
	for i := range rec {
		rec[i] = 3000 * r.NormFloat64()
	}
	ref := song(14*syncRate, 1)
	for name, x := range map[string][]float64{"noise": rec, "silence": silence} {
		if lag, score, err := findOffset(wave(x), wave(ref), syncRate/10); err == nil {
			t.Errorf("%s matched at %d (score %.2f)", name, lag, score)
		}
		if lag, score, err := findOffset(melody(x, 1), melody(ref, 1), 20); err == nil {
			t.Errorf("%s matched by melody at %d (score %.2f)", name, lag, score)
		}
	}
}

func TestSinkInUse(t *testing.T) {
	sinks := "52\thw\tPipeWire\ts32le 2ch 48000Hz\tRUNNING\n82\tbalena-sound.input\tPipeWire\tfloat32le 2ch 48000Hz\tIDLE\n"
	for inputs, want := range map[string]bool{
		"":                                  false,
		"90\t52\t12\tPipeWire\tfloat32le\n": false, // snapclient on the hardware sink
		"91\t82\t13\tPipeWire\tfloat32le\n": true,
	} {
		if got := sinkInUse(sinks, inputs, "balena-sound.input"); got != want {
			t.Errorf("inputs %q: got %v", inputs, got)
		}
	}
	if !sinkInUse("", "", "balena-sound.input") {
		t.Error("a missing sink must not count as idle")
	}
}
