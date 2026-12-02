package main

import (
	_ "embed"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

const klavdiaRelease, klavdiaCatch = .34, .68

// Each cue gives the hand offset and the lean at a visible beat in the toss.
var klavdiaHammerCues = [...]struct{ time, x, y, lean float64 }{
	{0, 0, 0, 0}, {.18, -13, 11, -.045},
	{klavdiaRelease, 13, -20, .04}, {.48, 19, -25, .055},
	{klavdiaCatch, 12, -9, .038}, {.76, 8, 13, -.045}, {1, 0, 0, 0},
}

func klavdiaHammerPose(t float64) (dx, dy, lean float64) {
	for i := 1; i < len(klavdiaHammerCues); i++ {
		a, z := klavdiaHammerCues[i-1], klavdiaHammerCues[i]
		if t <= z.time {
			f := (t - a.time) / (z.time - a.time)
			f = f * f * (3 - 2*f)
			return a.x + (z.x-a.x)*f, a.y + (z.y-a.y)*f, a.lean + (z.lean-a.lean)*f
		}
	}
	return 0, 0, 0
}

//go:embed assets/characters/klavdia/klavdia-adult.png
var adultKlavdiaPNG []byte
var adultKlavdiaTexture *ebiten.Image

//go:embed assets/characters/klavdia/klavdia-ban-hammer.png
var banHammerPNG []byte
var banHammerTexture *ebiten.Image

func (g *game) drawAdultKlavdia(wm *worm, x, feet float32) {
	if adultKlavdiaTexture == nil {
		adultKlavdiaTexture = ebiten.NewImageFromImage(splitCharacterSheet(adultKlavdiaPNG, 1, 1)[0])
	}
	b := &g.b
	b.flush()
	p := wm.adultBlend()
	cycle := float64(wm.adultTicks) / (4 * tps)
	side := 1.0
	if x > g.w-wm.model().adultEdgeInset {
		side = -1
	}
	h := float64(wm.visualHeight())
	size := adultKlavdiaTexture.Bounds()
	scale := h / float64(size.Dy())
	transform := func(t float64) (m ebiten.GeoM) {
		_, _, lean := klavdiaHammerPose(t)
		m.Translate(-float64(size.Dx())/2, -float64(size.Dy()))
		m.Scale(scale*side, scale)
		m.Rotate(side * lean)
		m.Translate(float64(x), float64(feet))
		return m
	}
	grip := func(t float64) (float64, float64) {
		dx, dy, _ := klavdiaHammerPose(t)
		m := transform(t)
		gx, gy := m.Apply(float64(size.Dx())*.91, float64(size.Dy())*.28)
		return gx + dx*side, gy + dy
	}
	m := transform(cycle)
	dx, dy, _ := klavdiaHammerPose(cycle)
	drawWarpedCharacter(b.dst, adultKlavdiaTexture, p, func(u, v float64) (float32, float32) {
		px, py := m.Apply(u*float64(size.Dx()), v*float64(size.Dy()))
		// Pin the shoulder and feet. The movement grows toward the palm.
		arm := min(1, max(0, (u-.69)/.22)) * max(0, 1-math.Abs(v-.28)/.14)
		hair := max(0, 1-u/.53) * max(0, 1-math.Abs(v-.41)/.39)
		px += side * (arm*dx + hair*4*math.Sin(cycle*2*math.Pi-v*5))
		py += arm * dy
		return float32(px), float32(py)
	})

	// Grip follows the body transform. The flight begins and ends at this
	// point, with an eased full revolution and a small follow-through.
	hx, hy := grip(cycle)
	heldAngle := func(t float64) float64 { return side * (.28 + .15*math.Sin(t*2*math.Pi)) }
	angle := heldAngle(cycle)
	if cycle >= klavdiaRelease && cycle < klavdiaCatch {
		f := (cycle - klavdiaRelease) / (klavdiaCatch - klavdiaRelease)
		// In the air the head follows a single arc and the handle rotates
		// around it. At either end the handle meets the palm exactly.
		const balance = 68
		x0, y0 := grip(klavdiaRelease)
		x1, y1 := grip(klavdiaCatch)
		a0, a1 := heldAngle(klavdiaRelease), heldAngle(klavdiaCatch)
		cx := (x0+balance*math.Sin(a0))*(1-f) + (x1+balance*math.Sin(a1))*f
		cy := (y0-balance*math.Cos(a0))*(1-f) + (y1-balance*math.Cos(a1))*f
		cy -= 61 * 4 * f * (1 - f)
		cx += side * 54 * math.Sin(math.Pi*f)
		angle = a0 + (a1-a0+side*2*math.Pi)*f*f*(3-2*f)
		hx, hy = cx-balance*math.Sin(angle), cy+balance*math.Cos(angle)
	}
	g.drawBanHammer(float32(hx), float32(hy), angle, p)

	if p < 1 {
		// Rising amber ribbon on transformation, descending on return.
		sweep := feet - wm.visualHeight()*wm.adultProgress
		glow := float32(math.Sin(float64(wm.adultProgress) * math.Pi))
		b.sprite(x, sweep, 96, 0, cellDot, cKlavdiaGold.mul(glow*.6))
		for i := 0; i < 15; i++ {
			a := float64(i)*2.39996 + float64(g.t)*.17
			dx := float32(math.Cos(a)) * (21 + glow*48)
			dy := float32(math.Sin(a)) * 17
			b.sprite(x+dx, sweep+dy, 7+5*glow, float32(a), cellFlake+i%4, cKlavdiaGold.mul(glow))
		}
	}
}

func (g *game) drawBanHammer(x, y float32, angle float64, opacity float32) {
	if banHammerTexture == nil {
		banHammerTexture = ebiten.NewImageFromImage(splitCharacterSheet(banHammerPNG, 1, 1)[0])
	}
	g.b.flush()
	size := banHammerTexture.Bounds()
	const height = 133
	scale := height / float64(size.Dy())
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	// The swing and toss use the wrapped grip as the sprite's origin.
	op.GeoM.Translate(-float64(size.Dx())*.5, -float64(size.Dy())*.83)
	op.GeoM.Scale(scale, scale)
	op.GeoM.Rotate(angle)
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleAlpha(opacity)
	g.b.dst.DrawImage(banHammerTexture, op)
}
