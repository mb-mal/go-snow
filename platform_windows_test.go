//go:build windows

package main

import (
	"os"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// Opt-in native regression test: runs a small temporary overlay, never the
// desktop snowfall, saved settings, network workers or global input loop.
type inputStyleProbe struct {
	stage int
	since time.Time
	err   string
	g     game
}

func (p *inputStyleProbe) Layout(int, int) (int, int) { return 420, 120 }
func (p *inputStyleProbe) Draw(s *ebiten.Image)       {}
func (p *inputStyleProbe) Update() error {
	if p.since.IsZero() {
		p.since = time.Now()
	}
	if time.Since(p.since) > 3*time.Second {
		p.err = "native style update timed out"
		return ebiten.Termination
	}
	if p.stage == 0 {
		enumWindows()
		if myHWND == 0 {
			return nil
		}
		setupOverlay(rect{0, 0, 420, 120}, true, true)
		p.g.setPlaying(true)
		p.stage = 1
		p.since = time.Now()
		return nil
	}
	if time.Since(p.since) < 250*time.Millisecond {
		return nil
	}
	idx := -20
	style, _, _ := pGetLongPtr.Call(myHWND, uintptr(idx))
	if style&0x20 == 0 {
		p.err = "overlay blocks mouse clicks (WS_EX_TRANSPARENT missing)"
		return ebiten.Termination
	}
	if className(myHWND) != "GLFW30" {
		p.err = "overlay handle belongs to another window"
		return ebiten.Termination
	}
	if p.stage == 1 {
		if style&0x08000000 != 0 {
			return nil
		}
		p.g.setPlaying(false)
		p.stage = 2
		p.since = time.Now()
		return nil
	}
	if style&0x08000000 == 0 {
		return nil
	}
	return ebiten.Termination
}

func TestWindowsOverlayKeepsMousePassthrough(t *testing.T) {
	if os.Getenv("SNOW_NATIVE_TEST") != "1" {
		t.Skip("set SNOW_NATIVE_TEST=1 for the isolated WinAPI regression check")
	}
	myHWND = 0
	ebiten.SetWindowTitle("Snow input style test")
	ebiten.SetWindowSize(420, 120)
	ebiten.SetRunnableOnUnfocused(true)
	p := &inputStyleProbe{}
	if err := ebiten.RunGameWithOptions(p, &ebiten.RunGameOptions{ScreenTransparent: true}); err != nil {
		t.Fatal(err)
	}
	if p.err != "" {
		t.Fatal(p.err)
	}
}
