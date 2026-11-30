package groove

import (
	"math"
	"math/rand"
)

// Particle is a short-lived spark, heart or star. Positions are in units of
// the mascot radius, relative to the centre of the stage.
type Particle struct {
	X, Y, VX, VY float64
	Age, Life    float64
	Kind         int
	Hue          int
}

// Pose is everything the renderer needs for one frame.
type Pose struct {
	T         float64
	Bounce    float64
	StretchX  float64
	StretchY  float64
	Mouth     float64
	ArmL      float64
	ArmR      float64
	Eyes      int
	Blink     bool
	Pulse     float64
	Level     float64
	Bands     [NBands]float64
	Streak    int
	Fill      float64
	Milestone float64
	Flash     float64
	Particles []Particle
}

// Eye states.
const (
	EyesOpen = iota
	EyesHappy
	EyesSparkle
	EyesSleepy
)

// Model turns analyzer Frames into motion, reactions and the combo counter.
// No Windows code lives here.
type Model struct {
	Skin      int
	Streak    int
	Best      int
	t         float64
	bounceY   float64
	bounceV   float64
	pulse     float64
	mouth     float64
	armPhase  float64
	armSide   float64
	sinceBeat float64
	happy     float64
	sparkle   float64
	milestone float64
	flash     float64
	fill      float64
	silentT   float64
	blinkT    float64
	blink     float64
	level     float64
	bands     [NBands]float64
	beatCount int
	parts     []Particle
	rnd       *rand.Rand
}

// NewModel starts a quiet stage.
func NewModel(seed int64) *Model {
	return &Model{rnd: rand.New(rand.NewSource(seed)), armSide: 1, sinceBeat: 9, blinkT: 2}
}

func (m *Model) spawn(kind, n int, spread, speed float64) {
	for i := 0; i < n; i++ {
		a := m.rnd.Float64() * math.Pi * 2
		m.parts = append(m.parts, Particle{
			X: math.Cos(a) * 0.6, Y: -0.2 + math.Sin(a)*0.5,
			VX:   math.Cos(a) * speed * (0.5 + m.rnd.Float64()),
			VY:   math.Sin(a)*speed*(0.5+m.rnd.Float64()) - spread,
			Life: 0.8 + m.rnd.Float64()*0.7, Kind: kind, Hue: m.rnd.Intn(3),
		})
	}
	if len(m.parts) > 120 {
		m.parts = m.parts[len(m.parts)-120:]
	}
}

// Boop is a click on the mascot: a hop and a few hearts.
func (m *Model) Boop() {
	m.bounceV = 4
	m.happy = 0.8
	m.spawn(0, 4, 1.5, 1.2)
}

// Update advances the model by dt seconds using one analyzer Frame.
func (m *Model) Update(dt float64, f Frame) {
	if dt <= 0 {
		return
	}
	if dt > 0.1 {
		dt = 0.1
	}
	m.t += dt
	m.sinceBeat += dt

	acc := -90*m.bounceY - 9*m.bounceV
	m.bounceV += acc * dt
	m.bounceY += m.bounceV * dt
	if m.bounceY < -0.15 {
		m.bounceY = -0.15
		if m.bounceV < 0 {
			m.bounceV = 0
		}
	}
	m.pulse *= math.Exp(-6 * dt)
	m.happy = math.Max(0, m.happy-dt)
	m.sparkle = math.Max(0, m.sparkle-dt)
	m.milestone = math.Max(0, m.milestone-dt)
	m.flash *= math.Exp(-5 * dt)

	if f.Silent {
		m.silentT += dt
	} else {
		m.silentT = 0
	}
	m.level += (f.Level - m.level) * math.Min(1, dt*12)
	m.mouth += (f.Level - m.mouth) * math.Min(1, dt*14)
	for i := range m.bands {
		m.bands[i] = f.Bands[i]
	}
	m.armPhase += dt * (2 + f.Level*9)

	if f.Beat {
		m.beatCount++
		m.bounceV = 3.5 + 2.5*f.Bass
		m.pulse = 1
		m.flash = 0.5 + 0.5*f.Bass
		m.happy = 0.25
		m.armSide = -m.armSide
		if m.sinceBeat < 1.0 {
			m.Streak++
		} else {
			m.Streak = 1
		}
		m.sinceBeat = 0
		if m.Streak > m.Best {
			m.Best = m.Streak
		}
		if m.beatCount%2 == 0 {
			m.spawn(1, 2, 1.2, 0.8)
		}
		if m.Streak > 0 && m.Streak%16 == 0 {
			m.milestone = 1.2
			m.spawn(2, 16, 0.6, 2.2)
		}
	}
	if f.Drop {
		m.bounceV = 8
		m.sparkle = 1.6
		m.happy = 1.6
		m.flash = 1
		m.spawn(2, 18, 0.8, 3)
	}
	if m.sinceBeat > 2.5 {
		m.Streak = 0
	}

	target := float64(m.Streak%16) / 16
	if m.Streak > 0 && m.Streak%16 == 0 {
		target = 1
	}
	if target < m.fill {
		m.fill += (target - m.fill) * math.Min(1, dt*10)
	} else {
		m.fill += (target - m.fill) * math.Min(1, dt*7)
	}

	m.blinkT -= dt
	if m.blinkT <= 0 {
		m.blinkT = 2 + m.rnd.Float64()*3
		m.blink = 0.12
	}
	m.blink = math.Max(0, m.blink-dt)

	keep := m.parts[:0]
	for _, p := range m.parts {
		p.Age += dt
		if p.Age >= p.Life {
			continue
		}
		p.VY += 1.4 * dt
		p.X += p.VX * dt
		p.Y += p.VY * dt
		keep = append(keep, p)
	}
	m.parts = keep
}

// Pose builds the frame to draw.
func (m *Model) Pose() Pose {
	p := Pose{
		T: m.t, Bounce: m.bounceY, Mouth: m.mouth, Pulse: m.pulse,
		Level: m.level, Bands: m.bands, Streak: m.Streak, Fill: m.fill,
		Milestone: m.milestone, Flash: m.flash, Particles: m.parts,
		Blink: m.blink > 0,
	}
	v := math.Min(0.25, math.Abs(m.bounceV)*0.04)
	p.StretchY = 1 + v - math.Max(0, -m.bounceY)*0.9
	p.StretchX = 1/(1+v) + math.Max(0, -m.bounceY)*0.9
	swing := math.Sin(m.armPhase) * 0.6 * m.level
	p.ArmL = swing + m.armSide*0.5*m.pulse
	p.ArmR = -swing - m.armSide*0.5*m.pulse
	switch {
	case m.sparkle > 0:
		p.Eyes = EyesSparkle
	case m.happy > 0:
		p.Eyes = EyesHappy
	case m.silentT > 8:
		p.Eyes = EyesSleepy
	}
	return p
}
