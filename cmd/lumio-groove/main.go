// Command lumio-groove is a small desktop toy that dances to whatever audio
// your PC is playing. Pick a look and a palette, or switch to record mode for
// clean portrait clips.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/lumiocraft/lumio-groove/internal/groove"
)

var version = "dev"

func main() {
	var (
		showVersion = flag.Bool("version", false, "print the version and exit")
		look        = flag.String("look", "", "aura, bars, halo, void or bean")
		palette     = flag.String("palette", "", "ember, moss, crimson, sand, gold, mono or sakura")
		record      = flag.Bool("record", false, "record mode: portrait 9:16 window, no tray icon or clutter")
		bg          = flag.String("bg", "", "background: dark, green, transparent or light")
		caption     = flag.String("caption", "", "optional caption drawn at the top")
		selftest    = flag.Bool("selftest", false, "run a short self-test and exit")
		makeAssets  = flag.Bool("gif", false, "render the demo GIF and look sheet into assets/ and exit")
	)
	flag.Parse()
	if *palette != "" {
		known := false
		for _, p := range groove.Palettes {
			if p.Key == *palette {
				known = true
			}
		}
		if !known {
			fmt.Fprintf(os.Stderr, "lumio-groove: unknown palette %q, using ember (ember, moss, crimson, sand, gold, mono, sakura)\n", *palette)
			*palette = "ember"
		}
	}
	if *showVersion {
		fmt.Println("lumio-groove", version)
		return
	}
	if *makeAssets {
		_ = os.MkdirAll("assets", 0o755)
		if err := groove.WriteDemoGIF(filepath.Join("assets", "demo.gif")); err != nil {
			fmt.Fprintln(os.Stderr, "gif:", err)
			os.Exit(1)
		}
		if err := groove.WriteSheet(filepath.Join("assets", "looks.png")); err != nil {
			fmt.Fprintln(os.Stderr, "sheet:", err)
			os.Exit(1)
		}
		fmt.Println("wrote assets/demo.gif and assets/looks.png")
		return
	}
	if *selftest {
		if err := selftestAll(); err != nil {
			fmt.Fprintln(os.Stderr, "selftest failed:", err)
			os.Exit(1)
		}
		fmt.Println("selftest ok: analyzer, model, every look and palette")
		return
	}
	if err := runOverlay(version, options{Look: *look, Palette: *palette, Record: *record, Bg: *bg, Caption: *caption}); err != nil {
		fmt.Fprintln(os.Stderr, "lumio-groove:", err)
		os.Exit(1)
	}
}

type options struct {
	Look, Palette, Bg, Caption string
	Record                     bool
}

func selftestAll() error {
	for l := 0; l < int(groove.NumLooks); l++ {
		for p := range groove.Palettes {
			m := groove.NewModel(1)
			for i := 0; i < 30; i++ {
				f := groove.Synth(float64(i) / 20)
				f.Beat = i%10 == 0
				m.Update(1.0/20, f)
			}
			img := groove.FrameImage(m, groove.Style{Look: groove.Look(l), Palette: p, Counter: true, Reaction: true}, 120, 200, 1)
			n := 0
			for q := 3; q < len(img.Pix); q += 4 {
				if img.Pix[q] > 0 {
					n++
				}
			}
			if n < 500 {
				return fmt.Errorf("look %d palette %d drew almost nothing", l, p)
			}
		}
	}
	return selftestOverlay()
}
