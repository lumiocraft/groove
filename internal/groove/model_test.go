package groove

import (
	"math"
	"testing"
)

func TestStreakBuildsAndResets(t *testing.T) {
	m := NewModel(1)
	for i := 0; i < 20; i++ {
		m.Update(0.5, Frame{Beat: true, Level: 0.5})
	}
	if m.Streak < 16 {
		t.Fatalf("streak should build on steady beats, got %d", m.Streak)
	}
	for i := 0; i < 40; i++ {
		m.Update(0.1, Frame{Silent: true})
	}
	if m.Streak != 0 {
		t.Fatalf("streak should reset after silence, got %d", m.Streak)
	}
	if m.Best < 16 {
		t.Fatalf("best should be remembered, got %d", m.Best)
	}
}

func TestDropReacts(t *testing.T) {
	m := NewModel(1)
	m.Update(0.02, Frame{Drop: true, Beat: true, Level: 1, Bass: 1})
	p := m.Pose()
	if p.Flash < 0.5 || len(p.Particles) == 0 {
		t.Fatalf("a drop should flash and throw sparks: %+v", p.Flash)
	}
}

func TestPoseStaysFinite(t *testing.T) {
	m := NewModel(2)
	for i := 0; i < 2000; i++ {
		f := Synth(float64(i) / 60)
		f.Beat = i%29 == 0
		f.Drop = i%700 == 0
		m.Update(1.0/60, f)
		p := m.Pose()
		for _, v := range []float64{p.Bounce, p.StretchX, p.StretchY, p.Pulse, p.Fill} {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				t.Fatalf("pose went bad at frame %d: %+v", i, p)
			}
		}
	}
}

func TestDrawEveryLookAndPalette(t *testing.T) {
	m := NewModel(3)
	m.Update(0.05, Synth(1))
	for l := Look(0); l < NumLooks; l++ {
		for p := range Palettes {
			c := NewCanvas(90, 160, 1)
			Draw(c, Style{Look: l, Palette: p, Counter: true, Reaction: true, Caption: "hello"}, m.Pose())
		}
	}
}

func TestNoBannedHues(t *testing.T) {
	m := NewModel(3)
	m.Update(0.05, Synth(1))
	for l := Look(0); l < NumLooks; l++ {
		for p := range Palettes {
			c := NewCanvas(90, 160, 1)
			Draw(c, Style{Look: l, Palette: p, Counter: true, Reaction: true}, m.Pose())
			img := c.Downsample()
			for i := 0; i+3 < len(img.Pix); i += 4 {
				r, g, b := float64(img.Pix[i]), float64(img.Pix[i+1]), float64(img.Pix[i+2])
				mx, mn := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
				if mx == mn || (mx-mn)/mx < 0.12 || mx/255 < 0.08 {
					continue
				}
				var h float64
				switch mx {
				case r:
					h = math.Mod((g-b)/(mx-mn), 6)
				case g:
					h = (b-r)/(mx-mn) + 2
				default:
					h = (r-g)/(mx-mn) + 4
				}
				h *= 60
				if h < 0 {
					h += 360
				}
				if h >= 190 && h <= 330 {
					t.Fatalf("look %d palette %d has hue %.0f", l, p, h)
				}
			}
		}
	}
}
