package main

import (
	"strings"
	"testing"
)

func TestRunSheetHasTransparentAlignedDistinctFrames(t *testing.T) {
	frames := splitCharacterSheet(klavdiaRunPNG, 3, 1)
	for i, frame := range frames {
		if frame.Bounds() != frames[0].Bounds() {
			t.Fatal("frame dimensions change while running")
		}
		clear, painted := 0, 0
		for y := 0; y < frame.Bounds().Dy(); y += 4 {
			for x := 0; x < frame.Bounds().Dx(); x += 4 {
				_, _, _, a := frame.At(x, y).RGBA()
				if a < 0x100 {
					clear++
				}
				if a > 0xf000 {
					painted++
				}
			}
		}
		if clear < painted/4 || painted == 0 {
			t.Fatalf("frame %d has a background or no character", i)
		}
		if i > 0 {
			different := 0
			for y := 0; y < frame.Bounds().Dy(); y += 5 {
				for x := 0; x < frame.Bounds().Dx(); x += 5 {
					if frame.At(x, y) != frames[i-1].At(x, y) {
						different++
					}
				}
			}
			if different < 100 {
				t.Fatal("running frames repeat")
			}
		}
	}
}

func TestSpeechHasCyrillicCoverageAndCooldown(t *testing.T) {
	all := append(append([]string{}, klavdiaLines...), "Аргумент весомый. Реактивный.", "Глубокий разбор. До самого асфальта.")
	all = append(all, adultKlavdiaLines...)
	for _, line := range all {
		for _, r := range strings.ToUpper(line) {
			if _, ok := speechGlyphs[r]; !ok {
				t.Fatalf("missing glyph %q", r)
			}
		}
	}
	wm := &worm{speechClock: 10}
	wm.say("Первая реплика")
	wm.say("Вторая реплика")
	if wm.speech != "Первая реплика" {
		t.Fatal("event interrupted the visible speech")
	}
	wm.speechClock = wm.speechUntil + 3
	wm.say("Вторая реплика")
	if wm.speech != "Вторая реплика" {
		t.Fatal("speech never becomes available again")
	}
	wm.classic = true
	wm.speechClock += 30
	wm.say("Не должна появиться")
	if wm.speech != "Вторая реплика" {
		t.Fatal("classic worm received Klavdia speech")
	}
}

func TestKlavdiaIdleFormWaitsForGroundAndReversesOnInput(t *testing.T) {
	wm := worm{ground: true, idleControlTicks: adultWaitTicks - 1}
	wm.updateIdleForm()
	if wm.adultProgress != 0 {
		t.Fatal("adult form starts before twenty seconds")
	}
	wm.idleControlTicks++
	wm.ground, wm.chute = false, true
	wm.updateIdleForm()
	if wm.adultProgress != 0 {
		t.Fatal("transformation started while descending")
	}
	wm.ground, wm.chute = true, false
	for range tps {
		wm.updateIdleForm()
	}
	if wm.adultProgress != 1 || wm.adultTicks == 0 {
		t.Fatal("adult form did not finish and start juggling")
	}
	wm.idleControlTicks = 0
	for range tps {
		wm.updateIdleForm()
	}
	if wm.adultProgress != 0 || wm.adultTicks != 0 {
		t.Fatal("first input should reverse the form and reset juggling")
	}
	wm.classic, wm.idleControlTicks = true, adultWaitTicks
	wm.updateIdleForm()
	if wm.adultProgress != 0 {
		t.Fatal("classic worm should not change forms")
	}
}

func TestEffectsExpireWithoutCharacter(t *testing.T) {
	g := &game{}
	for i := 0; i < 1000; i++ {
		g.addRocketSmoke(10, 10)
		g.addBlast(10, 10)
	}
	if len(g.blasts) > 12 || len(g.rocketSmoke) > 256 {
		t.Fatal("effects grow without bound")
	}
	for i := 0; i < 60; i++ {
		g.updateCombatEffects()
	}
	if len(g.blasts) != 0 || len(g.rocketSmoke) != 0 {
		t.Fatal("effects remain after their lifetime")
	}
}
