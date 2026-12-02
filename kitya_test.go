package main

import (
	"strings"
	"testing"
)

func TestKityaArtworkAndDialogue(t *testing.T) {
	for _, sheet := range []struct {
		png        []byte
		cols, rows int
	}{{kityaChibiPNG, 3, 2}, {kityaAdultPNG, 1, 1}, {kityaWhalePNG, 1, 1}} {
		for i, frame := range splitCharacterSheet(sheet.png, sheet.cols, sheet.rows) {
			clear, opaque := false, false
			for y := 0; y < frame.Bounds().Dy(); y += 12 {
				for x := 0; x < frame.Bounds().Dx(); x += 12 {
					_, _, _, a := frame.At(x, y).RGBA()
					clear = clear || a == 0
					opaque = opaque || a > 0xf000
				}
			}
			if !clear || !opaque {
				t.Fatalf("Kitya frame %d must be an isolated cutout", i)
			}
		}
	}
	for _, lines := range [][]string{kityaLines, kityaIdleLines, {kityaModel.fireLine, kityaModel.blastLine}} {
		for _, line := range lines {
			for _, r := range strings.ToUpper(line) {
				if _, ok := speechGlyphs[r]; !ok {
					t.Fatalf("unsupported Kitya dialogue character %q", r)
				}
			}
		}
	}
}
