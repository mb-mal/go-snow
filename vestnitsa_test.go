package main

import (
	"strings"
	"testing"
)

func TestVestnitsaCharacterAssetsAndDialogue(t *testing.T) {
	frames := splitCharacterSheet(vestnitsaChibiPNG, 3, 2)
	if len(frames) != len(vestnitsaChibiFrames) {
		t.Fatal("Vestnitsa animation sheet does not match the pose table")
	}
	for i, frame := range frames {
		clear, solid := 0, 0
		for y := 0; y < frame.Bounds().Dy(); y += 8 {
			for x := 0; x < frame.Bounds().Dx(); x += 8 {
				_, _, _, a := frame.At(x, y).RGBA()
				if a < 0x100 {
					clear++
				}
				if a > 0xf000 {
					solid++
				}
			}
		}
		if clear == 0 || solid == 0 {
			t.Fatalf("Vestnitsa frame %d is missing a sprite or transparent background", i)
		}
	}
	for _, lines := range [][]string{vestnitsaModel.lines, vestnitsaModel.idleLines, {vestnitsaModel.fireLine, vestnitsaModel.blastLine}} {
		for _, line := range lines {
			for _, r := range strings.ToUpper(line) {
				if _, ok := speechGlyphs[r]; !ok {
					t.Fatalf("Vestnitsa dialogue has an unsupported glyph %q", r)
				}
			}
		}
	}
	wm := &worm{avatar: &vestnitsaModel, ground: true, idleControlTicks: adultWaitTicks}
	for range tps {
		wm.updateIdleForm()
	}
	if wm.visualHeight() != vestnitsaModel.adultHeight {
		t.Fatal("Vestnitsa idle scene should use her own adult height")
	}
}
