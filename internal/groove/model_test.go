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
