package groove

import (
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/png"
	"os"
	"sort"
)

// FrameImage renders the model state as an NRGBA image.
func FrameImage(m *Model, st Style, w, h, ss int) *image.NRGBA {
	c := NewCanvas(w, h, ss)
	Draw(c, st, m.Pose())
	return c.Downsample()
}

// buildPalette picks the 255 most used colors across all frames, so the GIF
// uses only colors the drawing really has and needs no dithering.
func buildPalette(imgs []*image.NRGBA) color.Palette {
	count := map[uint32]int{}
	for _, im := range imgs {
		for i := 0; i+3 < len(im.Pix); i += 4 {
			count[uint32(im.Pix[i])<<16|uint32(im.Pix[i+1])<<8|uint32(im.Pix[i+2])]++
		}
	}
	keys := make([]uint32, 0, len(count))
	for k := range count {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if count[keys[i]] != count[keys[j]] {
			return count[keys[i]] > count[keys[j]]
		}
		return keys[i] < keys[j]
	})
	if len(keys) > 255 {
		keys = keys[:255]
	}
	pal := make(color.Palette, 0, len(keys))
	for _, k := range keys {
		pal = append(pal, color.RGBA{uint8(k >> 16), uint8(k >> 8), uint8(k), 255})
	}
	return pal
}

func quantize(img *image.NRGBA, pal color.Palette) *image.Paletted {
	p := image.NewPaletted(img.Bounds(), pal)
	draw.Draw(p, p.Bounds(), img, image.Point{}, draw.Src)
	return p
}

// WriteDemoGIF renders a few seconds of every look to the README clip. The
// beat and drop come from Synth, not from real audio.
func WriteDemoGIF(path string) error {
	const w, h, fps = 144, 256, 12
	var raw []*image.NRGBA
	cuts := []struct {
		look Look
		pal  int
	}{{LookAura, 0}, {LookBars, 1}, {LookHalo, 2}, {LookVoid, 3}, {LookBean, 6}}
	an := NewAnalyzer()
	_ = an
	for _, cut := range cuts {
		m := NewModel(3)
		st := Style{Look: cut.look, Palette: cut.pal, Counter: true, Reaction: true}
		prevBeat := -1
		for f := 0; f < 4*fps; f++ {
			t := float64(f) / fps
			fr := Synth(t)
			bi := int(t / (60.0 / 124))
			if bi != prevBeat {
				fr.Beat = true
				prevBeat = bi
			}
			fr.Drop = f == 29
			m.Update(1.0/fps, fr)
			raw = append(raw, FrameImage(m, st, w, h, 2))
		}
	}
	pal := buildPalette(raw)
	var frames []*image.Paletted
	for _, r := range raw {
		frames = append(frames, quantize(r, pal))
	}
	fh, err := os.Create(path)
	if err != nil {
		return err
	}
	defer fh.Close()
	delays := make([]int, len(frames))
	for i := range delays {
		delays[i] = 100 / fps
	}
	return gif.EncodeAll(fh, &gif.GIF{Image: frames, Delay: delays})
}

// WriteSheet renders every look in the first palette plus every palette on
// the Aura look, in a grid.
func WriteSheet(path string) error {
	const cw, ch = 150, 200
	cols := len(Palettes)
	W, H := cw*cols, ch*2
	out := image.NewNRGBA(image.Rect(0, 0, W, H))
	place := func(img *image.NRGBA, gx, gy int) {
		draw.Draw(out, image.Rect(gx*cw, gy*ch, gx*cw+cw, gy*ch+ch), img, image.Point{}, draw.Src)
	}
	step := func(st Style) *image.NRGBA {
		m := NewModel(9)
		for i := 0; i < 40; i++ {
			fr := Synth(float64(i) / 20)
			fr.Beat = i%10 == 0
			m.Update(1.0/20, fr)
		}
		return FrameImage(m, st, cw, ch, 2)
	}
	for i := 0; i < int(NumLooks); i++ {
		place(step(Style{Look: Look(i), Palette: (i * 2) % cols, Reaction: true}), i, 0)
	}
	for i := 0; i < cols; i++ {
		place(step(Style{Look: LookAura, Palette: i, Reaction: true}), i, 1)
	}
	fh, err := os.Create(path)
	if err != nil {
		return err
	}
	defer fh.Close()
	return png.Encode(fh, out)
}
