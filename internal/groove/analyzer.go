package groove

import (
	"math"
	"sync"
)

// FFTSize is the analysis window in samples.
const FFTSize = 1024

// NBands is how many frequency bands the analyzer reports.
const NBands = 8

// Frame is one analysis result: how loud each band is (0..1, auto-gained),
// the overall level, and whether a beat or a drop just happened.
type Frame struct {
	Bands  [NBands]float64
	Level  float64
	Bass   float64
	Beat   bool
	Drop   bool
	Silent bool
}

var bandEdges = [NBands + 1]float64{40, 100, 250, 500, 1000, 2000, 4000, 8000, 16000}

// Analyzer turns raw mono samples into Frames. It never stores audio beyond
// the last FFTSize samples and never leaves the process.
type Analyzer struct {
	mu        sync.Mutex
	ring      [FFTSize]float64
	pos       int
	sr        float64
	fresh     int
	peaks     [NBands]float64
	smooth    [NBands]float64
	bassAvg   float64
	shortE    float64
	longE     float64
	sinceBeat float64
	sinceDrop float64
	quiet     float64
	win       [FFTSize]float64
	re, im    [FFTSize]float64
}

// NewAnalyzer makes an analyzer that assumes 48 kHz until told otherwise.
func NewAnalyzer() *Analyzer {
	a := &Analyzer{sr: 48000, sinceBeat: 1, sinceDrop: 10}
	for i := range a.win {
		a.win[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(FFTSize-1))
	}
	for i := range a.peaks {
		a.peaks[i] = 0.004
	}
	return a
}

// Push adds mono samples (-1..1) captured at sample rate sr.
func (a *Analyzer) Push(mono []float32, sr float64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if sr > 8000 {
		a.sr = sr
	}
	for _, s := range mono {
		a.ring[a.pos] = float64(s)
		a.pos = (a.pos + 1) % FFTSize
	}
	a.fresh += len(mono)
}

// Frame analyses the latest window. Call it once per animation tick with the
// time since the previous call.
func (a *Analyzer) Frame(dt float64) Frame {
	a.mu.Lock()
	defer a.mu.Unlock()
	if dt <= 0 {
		dt = 1.0 / 30
	}
	if dt > 0.2 {
		dt = 0.2
	}
	if a.fresh == 0 {
		n := int(dt * a.sr)
		if n > FFTSize {
			n = FFTSize
		}
		for i := 0; i < n; i++ {
			a.ring[a.pos] = 0
			a.pos = (a.pos + 1) % FFTSize
		}
	}
	a.fresh = 0
	for i := 0; i < FFTSize; i++ {
		a.re[i] = a.ring[(a.pos+i)%FFTSize] * a.win[i]
		a.im[i] = 0
	}
	FFT(a.re[:], a.im[:])

	binHz := a.sr / FFTSize
	var raw [NBands]float64
	total := 0.0
	for b := 0; b < NBands; b++ {
		lo := int(bandEdges[b] / binHz)
		if lo < 1 {
			lo = 1
		}
		hi := int(bandEdges[b+1] / binHz)
		if hi <= lo {
			hi = lo + 1
		}
		if hi > FFTSize/2 {
			hi = FFTSize / 2
		}
		sum := 0.0
		for k := lo; k < hi; k++ {
			sum += math.Hypot(a.re[k], a.im[k])
		}
		raw[b] = sum / float64(hi-lo) / (FFTSize / 4)
		total += raw[b]
	}

	var f Frame
	f.Silent = total < 0.0015
	if f.Silent {
		a.quiet += dt
	} else {
		a.quiet = 0
	}
	f.Silent = f.Silent && a.quiet > 0.4

	for b := 0; b < NBands; b++ {
		a.peaks[b] = math.Max(raw[b], a.peaks[b]*math.Exp(-dt/6))
		if a.peaks[b] < 0.004 {
			a.peaks[b] = 0.004
		}
		n := math.Min(1, raw[b]/a.peaks[b])
		if total < 0.0015 {
			n = 0
		}
		if n > a.smooth[b] {
			a.smooth[b] += (n - a.smooth[b]) * 0.6
		} else {
			a.smooth[b] += (n - a.smooth[b]) * 0.18
		}
		f.Bands[b] = a.smooth[b]
		f.Level += a.smooth[b] / NBands
	}
	f.Level = math.Min(1, f.Level*1.6)
	f.Bass = math.Max(a.smooth[0], a.smooth[1])

	a.sinceBeat += dt
	a.sinceDrop += dt
	bass := raw[0] + raw[1]
	if !f.Silent && bass > a.bassAvg*1.45+0.004 && a.sinceBeat > 0.22 {
		f.Beat = true
		a.sinceBeat = 0
	}
	a.bassAvg += (bass - a.bassAvg) * math.Min(1, dt/0.8)

	a.shortE += (total - a.shortE) * math.Min(1, dt/0.25)
	a.longE += (total - a.longE) * math.Min(1, dt/5)
	if a.shortE > a.longE*2.3 && a.shortE > 0.02 && a.sinceDrop > 4 {
		f.Drop = true
		f.Beat = true
		a.sinceDrop = 0
		a.sinceBeat = 0
	}
	return f
}

// FFT is an in-place radix-2 transform; len(re) must be a power of two.
func FFT(re, im []float64) {
	n := len(re)
	j := 0
	for i := 1; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			re[i], re[j] = re[j], re[i]
			im[i], im[j] = im[j], im[i]
		}
	}
	for size := 2; size <= n; size <<= 1 {
		ang := -2 * math.Pi / float64(size)
		wr, wi := math.Cos(ang), math.Sin(ang)
		for start := 0; start < n; start += size {
			cr, ci := 1.0, 0.0
			for k := 0; k < size/2; k++ {
				a, b := start+k, start+k+size/2
				tr := re[b]*cr - im[b]*ci
				ti := re[b]*ci + im[b]*cr
				re[b], im[b] = re[a]-tr, im[a]-ti
				re[a] += tr
				im[a] += ti
				cr, ci = cr*wr-ci*wi, cr*wi+ci*wr
			}
		}
	}
}
