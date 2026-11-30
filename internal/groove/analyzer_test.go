package groove

import (
	"math"
	"math/rand"
	"testing"
)

func TestFFTImpulseIsFlat(t *testing.T) {
	re := make([]float64, 64)
	im := make([]float64, 64)
	re[0] = 1
	FFT(re, im)
	for i := range re {
		if math.Abs(math.Hypot(re[i], im[i])-1) > 1e-9 {
			t.Fatalf("bin %d not flat: %v %v", i, re[i], im[i])
		}
	}
}

func TestFFTSinePeak(t *testing.T) {
	n := 256
	re := make([]float64, n)
	im := make([]float64, n)
	for i := range re {
		re[i] = math.Sin(2 * math.Pi * 10 * float64(i) / float64(n))
	}
	FFT(re, im)
	best, bi := 0.0, 0
	for k := 1; k < n/2; k++ {
		if m := math.Hypot(re[k], im[k]); m > best {
			best, bi = m, k
		}
	}
	if bi != 10 {
		t.Fatalf("peak at bin %d, want 10", bi)
	}
}

func feed(a *Analyzer, secs float64, gen func(t float64) float64) []Frame {
	const sr = 48000.0
	var out []Frame
	step := 1.0 / 30
	for t := 0.0; t < secs; t += step {
		n := int(step * sr)
		buf := make([]float32, n)
		for i := range buf {
			buf[i] = float32(gen(t + float64(i)/sr))
		}
		a.Push(buf, sr)
		out = append(out, a.Frame(step))
	}
	return out
}

func TestMidToneLightsMidBand(t *testing.T) {
	a := NewAnalyzer()
	fr := feed(a, 1, func(t float64) float64 { return 0.5 * math.Sin(2*math.Pi*1500*t) })
	last := fr[len(fr)-1]
	best := 0
	for b := range last.Bands {
		if last.Bands[b] > last.Bands[best] {
			best = b
		}
	}
	if best != 4 {
		t.Fatalf("1.5 kHz lit band %d, want 4 (%v)", best, last.Bands)
	}
}

func TestKickDrumGivesBeats(t *testing.T) {
	a := NewAnalyzer()
	kick := func(t float64) float64 {
		ph := math.Mod(t, 0.5)
		return 0.8 * math.Sin(2*math.Pi*60*ph) * math.Exp(-ph*18)
	}
	beats := 0
	for _, f := range feed(a, 10, kick) {
		if f.Beat {
			beats++
		}
	}
	if beats < 14 || beats > 26 {
		t.Fatalf("120 bpm over 10 s gave %d beats, want about 20", beats)
	}
}

func TestSilenceMakesNoBeats(t *testing.T) {
	a := NewAnalyzer()
	fr := feed(a, 3, func(t float64) float64 { return 0 })
	for _, f := range fr {
		if f.Beat || f.Drop {
			t.Fatal("beat in silence")
		}
	}
	if !fr[len(fr)-1].Silent {
		t.Fatal("silence not reported")
	}
}

func TestDropAfterQuietPart(t *testing.T) {
	a := NewAnalyzer()
	rnd := rand.New(rand.NewSource(1))
	gen := func(t float64) float64 {
		if t < 5 {
			return 0.03 * math.Sin(2*math.Pi*220*t)
		}
		return 0.7 * (rnd.Float64()*2 - 1)
	}
	drops := 0
	for _, f := range feed(a, 7, gen) {
		if f.Drop {
			drops++
		}
	}
	if drops < 1 {
		t.Fatal("no drop detected after the loud part started")
	}
}

func TestNoAudioFallsSilent(t *testing.T) {
	a := NewAnalyzer()
	var last Frame
	for i := 0; i < 60; i++ {
		last = a.Frame(1.0 / 30)
	}
	if !last.Silent {
		t.Fatal("analyzer with no input should be silent")
	}
}
