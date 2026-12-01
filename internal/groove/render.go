package groove

import (
	"math"
)

// Palette is one color theme. Looks and palettes combine freely.
type Palette struct {
	Key, Name string
	A, B, Hi  Color // main color, second color, highlight
	Core      Color // dark core fill
}

// Palettes lists every color theme, in menu order.
var Palettes = []Palette{
	{"ember", "Ember", RGB(0xE8743B), RGB(0xF2B544), RGB(0xF4EFE6), RGB(0x1C1B19)},
	{"moss", "Moss", RGB(0x8DB255), RGB(0xC7B454), RGB(0xF4EFE6), RGB(0x161A14)},
	{"crimson", "Crimson", RGB(0xD62839), RGB(0xE8743B), RGB(0xF4EFE6), RGB(0x1C1213)},
	{"sand", "Sand", RGB(0xD9C9A8), RGB(0xB89B6A), RGB(0xF4EFE6), RGB(0x1C1B19)},
	{"gold", "Gold", RGB(0xE6A532), RGB(0xFFD166), RGB(0xF4EFE6), RGB(0x1C1B19)},
	{"mono", "Mono", RGB(0xD8D4CC), RGB(0x8A857C), RGB(0xFFFFFF), RGB(0x121212)},
	{"sakura", "Sakura", RGB(0xE5788F), RGB(0xF2B0BE), RGB(0xF4EFE6), RGB(0x1F1A1B)},
}

// Look is one way of drawing the music.
type Look int

// Looks.
const (
	LookAura Look = iota
	LookBars
	LookHalo
	LookVoid
	LookBean
	NumLooks
)

// LookNames are the menu names, in Look order.
var LookNames = [NumLooks]string{"Aura", "Bars", "Halo", "Void", "Bean"}

// LookKeys are the command-line keys, in Look order.
var LookKeys = [NumLooks]string{"aura", "bars", "halo", "void", "bean"}

// Background is what sits behind the toy.
type Background int

// Backgrounds.
const (
	BgDark Background = iota
	BgGreen
	BgNone
	BgLight
)

// Style is everything about how a frame is drawn.
type Style struct {
	Look     Look
	Palette  int
	Bg       Background
	Counter  bool
	Caption  string
	Reaction bool
}

func bandAt(b [NBands]float64, t float64) float64 {
	t = math.Mod(math.Abs(t), 1) * float64(NBands-1)
	i := int(t)
	f := t - float64(i)
	if i >= NBands-1 {
		return b[NBands-1]
	}
	return b[i]*(1-f) + b[i+1]*f
}

// Draw paints one frame onto c. The stage is c.W by c.H; portrait works best.
func Draw(c *Canvas, st Style, p Pose) {
	pal := Palettes[st.Palette%len(Palettes)]
	w, h := float64(c.W), float64(c.H)
	switch st.Bg {
	case BgDark:
		c.Fill(0, 0, w, h, RGB(0x1C1B19), func(x, y float64) bool { return true })
	case BgGreen:
		c.Fill(0, 0, w, h, RGB(0x00B140), func(x, y float64) bool { return true })
	case BgLight:
		c.Fill(0, 0, w, h, RGB(0xF4EFE6), func(x, y float64) bool { return true })
	}
	cx, cy := w/2, h*0.44
	r := w * 0.26
	cy -= p.Bounce * r * 0.35
	scale := 1 + p.Pulse*0.12
	switch st.Look {
	case LookBars:
		drawBars(c, pal, p, cx, cy, w, r)
	case LookHalo:
		drawHalo(c, pal, p, cx, cy, r*scale)
	case LookVoid:
		drawVoid(c, pal, p, cx, cy, r*scale)
	case LookBean:
		drawBean(c, pal, p, cx, cy, r)
	default:
		drawAura(c, pal, p, cx, cy, r*scale)
	}
	if st.Reaction {
		drawParticles(c, pal, p, cx, cy, r)
	}
	if st.Counter {
		drawCounter(c, pal, p, w, h)
	}
	if st.Caption != "" {
		drawCaption(c, pal, st.Caption, w, h)
	}
}

func drawAura(c *Canvas, pal Palette, p Pose, cx, cy, r float64) {
	n := 48
	for i := 0; i < n; i++ {
		a := float64(i)/float64(n)*math.Pi*2 + p.T*0.25
		lv := bandAt(p.Bands, math.Abs(math.Sin(float64(i)/float64(n)*math.Pi)))
		l := r * (0.12 + 0.75*lv + 0.25*p.Pulse)
		x0, y0 := cx+math.Cos(a)*r*1.05, cy+math.Sin(a)*r*1.05
		x1, y1 := cx+math.Cos(a)*(r*1.05+l), cy+math.Sin(a)*(r*1.05+l)
		c.Stroke(x0, y0, x1, y1, r*0.05, Mix(pal.A, pal.B, lv))
	}
	c.Circle(cx, cy, r*1.04, pal.A)
	c.Circle(cx, cy, r*0.97, pal.Core)
	c.Ring(cx, cy, r*0.8, r*0.8, r*0.03, pal.B)
	c.Ring(cx, cy, r*0.55, r*0.55, r*0.02, Mix(pal.A, pal.Core, 0.3))
	c.Circle(cx, cy, r*(0.12+0.3*p.Level+0.15*p.Pulse), Mix(pal.A, pal.Hi, p.Level))
}

func drawBars(c *Canvas, pal Palette, p Pose, cx, cy, w, r float64) {
	n := 16
	bw := w * 0.04
	gap := w * 0.016
	total := float64(n)*(bw+gap) - gap
	x := cx - total/2
	for i := 0; i < n; i++ {
		k := i
		if i >= n/2 {
			k = n - 1 - i
		}
		lv := p.Bands[k%NBands]*0.7 + p.Level*0.3
		hh := r*0.18 + r*1.5*lv + r*0.4*p.Pulse
		col := Mix(pal.B, pal.A, float64(k)/float64(n/2))
		c.RoundRect(x, cy-hh, x+bw, cy+hh, bw/2, col)
		c.RoundRect(x+bw*0.3, cy-hh*0.9, x+bw*0.7, cy+hh*0.9, bw*0.2, Mix(col, pal.Hi, 0.5))
		x += bw + gap
	}
}

func drawHalo(c *Canvas, pal Palette, p Pose, cx, cy, r float64) {
	n := 72
	for i := 0; i < n; i++ {
		a := float64(i)/float64(n)*math.Pi*2 - math.Pi/2
		lv := bandAt(p.Bands, float64(i)/float64(n))
		l := r * (0.08 + 0.6*lv)
		col := Mix(pal.A, pal.B, float64(i)/float64(n))
		c.Stroke(cx+math.Cos(a)*r, cy+math.Sin(a)*r, cx+math.Cos(a)*(r+l), cy+math.Sin(a)*(r+l), r*0.04, col)
		c.Stroke(cx+math.Cos(a)*r, cy+math.Sin(a)*r, cx+math.Cos(a)*(r-l*0.4), cy+math.Sin(a)*(r-l*0.4), r*0.03, Mix(col, pal.Core, 0.45))
	}
	c.Ring(cx, cy, r*0.88, r*0.88, r*0.025, pal.Hi)
	c.Circle(cx, cy, r*(0.35+0.25*p.Pulse+0.15*p.Level), pal.A)
	c.Circle(cx, cy, r*(0.18+0.1*p.Level), pal.Hi)
}

func drawVoid(c *Canvas, pal Palette, p Pose, cx, cy, r float64) {
	rot := p.T*0.4 + p.Pulse*0.5
	shape := func(rr float64, off float64, col Color) {
		pts := make([]Point, 0, 8)
		for i := 0; i < 4; i++ {
			a := rot + float64(i)*math.Pi/2
			pts = append(pts, Point{cx + off + math.Cos(a)*rr, cy + math.Sin(a)*rr})
			a2 := a + math.Pi/4
			pts = append(pts, Point{cx + off + math.Cos(a2)*rr*0.42, cy + math.Sin(a2)*rr*0.42})
		}
		c.Poly(pts, col)
	}
	split := r * (0.03 + 0.14*p.Pulse)
	shape(r*1.15, -split, pal.A)
	shape(r*1.15, split, pal.B)
	shape(r*1.05, 0, pal.Core)
	for i := 0; i < NBands; i++ {
		a := float64(i)/float64(NBands)*math.Pi*2 + rot
		l := r * (0.1 + 0.55*p.Bands[i])
		c.Stroke(cx+math.Cos(a)*r*0.2, cy+math.Sin(a)*r*0.2, cx+math.Cos(a)*(r*0.2+l), cy+math.Sin(a)*(r*0.2+l), r*0.05, pal.Hi)
	}
	c.Circle(cx, cy, r*(0.1+0.1*p.Level), pal.Hi)
}

func drawBean(c *Canvas, pal Palette, p Pose, cx, cy, r float64) {
	body := Mix(pal.A, RGB(0xFFFFFF), 0.35)
	dark := RGB(0x2A211C)
	rx, ry := r*0.95*p.StretchX, r*0.95*p.StretchY
	for _, s := range []float64{-1, 1} {
		arm := p.ArmL
		if s > 0 {
			arm = p.ArmR
		}
		c.Stroke(cx+s*rx*0.85, cy+ry*0.1, cx+s*(rx*1.3), cy+ry*0.1-math.Sin(arm+0.8)*ry*0.7, r*0.16, body)
	}
	c.Ellipse(cx, cy, rx, ry, 0, body)
	c.Ellipse(cx, cy+ry*0.25, rx*0.7, ry*0.6, 0, Mix(body, RGB(0xFFFFFF), 0.5))
	ey := cy - ry*0.15
	for _, s := range []float64{-1, 1} {
		ex := cx + s*rx*0.38
		switch {
		case p.Blink:
			c.Stroke(ex-r*0.1, ey, ex+r*0.1, ey, r*0.05, dark)
		case p.Eyes == EyesHappy:
			c.Curve([]Point{{ex - r*0.12, ey + r*0.04}, {ex, ey - r*0.1}, {ex + r*0.12, ey + r*0.04}}, r*0.05, dark)
		case p.Eyes == EyesSparkle:
			c.Circle(ex, ey, r*0.13, dark)
			c.Circle(ex-r*0.04, ey-r*0.04, r*0.05, RGB(0xFFFFFF))
			c.Circle(ex+r*0.05, ey+r*0.04, r*0.025, RGB(0xFFFFFF))
		case p.Eyes == EyesSleepy:
			c.Stroke(ex-r*0.1, ey, ex+r*0.1, ey, r*0.05, dark)
		default:
			c.Circle(ex, ey, r*0.1, dark)
			c.Circle(ex-r*0.03, ey-r*0.03, r*0.035, RGB(0xFFFFFF))
		}
	}
	m := math.Min(1, p.Mouth*1.6)
	c.Ellipse(cx, cy+ry*0.22, r*(0.1+0.06*m), r*(0.04+0.14*m), 0, dark)
}

func drawParticles(c *Canvas, pal Palette, p Pose, cx, cy, r float64) {
	for _, q := range p.Particles {
		f := 1 - q.Age/q.Life
		col := pal.A
		if q.Hue == 1 {
			col = pal.B
		} else if q.Hue == 2 {
			col = pal.Hi
		}
		x, y := cx+q.X*r, cy+q.Y*r
		s := r * 0.07 * (0.5 + f)
		switch q.Kind {
		case 2:
			c.Poly([]Point{{x, y - s*1.6}, {x + s*0.5, y - s*0.5}, {x + s*1.6, y}, {x + s*0.5, y + s*0.5}, {x, y + s*1.6}, {x - s*0.5, y + s*0.5}, {x - s*1.6, y}, {x - s*0.5, y - s*0.5}}, col)
		case 1:
			c.Circle(x, y, s*0.6, col)
		default:
			c.Circle(x-s*0.4, y, s*0.55, col)
			c.Circle(x+s*0.4, y, s*0.55, col)
			c.Poly([]Point{{x - s*0.9, y + s*0.2}, {x + s*0.9, y + s*0.2}, {x, y + s*1.2}}, col)
		}
	}
}

func drawCounter(c *Canvas, pal Palette, p Pose, w, h float64) {
	bw := w * 0.72
	x0, y0 := (w-bw)/2, h*0.84
	c.RoundRect(x0, y0, x0+bw, y0+h*0.018, h*0.009, RGB(0x3A3733))
	if p.Fill > 0.01 {
		c.RoundRect(x0, y0, x0+bw*p.Fill, y0+h*0.018, h*0.009, Mix(pal.A, pal.B, p.Fill))
	}
	txt := "COMBO"
	if p.Streak > 1 {
		txt = "COMBO X" + itoa(p.Streak)
	}
	k := w * 0.011 * (1 + p.Pulse*0.25)
	if p.Milestone > 0 {
		k *= 1.35
	}
	tw := TextWidth(txt, k)
	col := pal.Hi
	if p.Milestone > 0 {
		col = pal.B
	}
	DrawText(c, txt, (w-tw)/2, y0-h*0.06, k, col)
}

func drawCaption(c *Canvas, pal Palette, s string, w, h float64) {
	k := w * 0.012
	if TextWidth(s, k) > w*0.9 {
		k = w * 0.9 / (float64(len(s)) * 6)
	}
	tw := TextWidth(s, k)
	DrawText(c, s, (w-tw)/2, h*0.1, k, pal.Hi)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}

// Synth makes the fake music for demos and tests: a steady 124 BPM kick with
// a hi-hat, a bass line and one drop. t is seconds.
func Synth(t float64) Frame {
	beat := 60.0 / 124
	ph := math.Mod(t, beat) / beat
	kick := math.Exp(-ph * 6)
	var f Frame
	for i := range f.Bands {
		base := 0.15 + 0.1*math.Sin(t*3+float64(i))
		if i < 2 {
			base += 0.75 * kick
		} else if i > 5 {
			base += 0.3 * math.Exp(-math.Mod(t+beat/2, beat)/beat*9)
		} else {
			base += 0.25 * math.Abs(math.Sin(t*2+float64(i)*1.3))
		}
		if t > 2.4 && t < 3.4 {
			base = math.Min(1, base+0.3)
		}
		f.Bands[i] = math.Max(0, math.Min(1, base))
		f.Level += f.Bands[i] / NBands
	}
	f.Bass = kick
	return f
}
