package main

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

func (g *game) drawParachute(x, y, height, vx float32) {
	b := &g.b
	r := max(float32(17), height*.37)
	center := x - vx*6 + float32(math.Sin(float64(g.t)/9))*r*.05
	bottom := y - height - 19
	shoulder := y - height*.65
	ink := rgba{.23, .12, .12, 1}
	panels := [...]rgba{{.92, .26, .18, 1}, {1, .76, .35, 1}, {.98, .43, .22, 1}, {1, .87, .61, 1}, {.92, .26, .18, 1}}
	const segments = 40
	point := func(i int) (float32, float32, float32) {
		u := float32(i) / segments
		edge := bottom + (u-.5)*vx*3
		arch := float32(math.Sin(float64(u) * math.Pi))
		wave := float32(math.Sin(float64(g.t)/8+float64(u)*5)) * 2 * arch
		scallop := float32(math.Abs(math.Sin(float64(u)*math.Pi*5))) * r * .085
		return center + (u*2-1)*r, edge - r*.78*arch + wave, edge - scallop
	}
	for i := 0; i <= 5; i++ {
		// Attach inboard and start below the painted hem. An outline at the
		// tapered corners would otherwise stick out past the fabric.
		at := min(segments-2, max(2, i*segments/5))
		px, _, py := point(at)
		anchor := x + (float32(i)/5-.5)*height*.33
		b.line(px, py+.8, anchor, shoulder, 1.65, ink)
		b.line(px, py+.8, anchor, shoulder, .8, cRope)
	}
	for i := 0; i < segments; i++ {
		ax, at, ab := point(i)
		bx, bt, bb := point(i + 1)
		c := panels[i/(segments/5)]
		b.quad(ax, at, bx, bt, bx, bb, ax, ab, c)
		b.line(ax, at, bx, bt, 1.35, ink)
		b.line(ax, ab, bx, bb, 1.65, ink)
	}
	for i := 1; i < 5; i++ {
		px, top, lower := point(i * segments / 5)
		b.line(px, top, px, lower, 1, rgba{.34, .14, .08, .56})
	}
}

func aimScreenDistance(x, y, dx, dy, w, h float32) float32 {
	const inset = 19
	limit := float32(math.Inf(1))
	if dx > .001 {
		limit = min(limit, (w-inset-x)/dx)
	}
	if dx < -.001 {
		limit = min(limit, (inset-x)/dx)
	}
	if dy > .001 {
		limit = min(limit, (h-inset-y)/dy)
	}
	if dy < -.001 {
		limit = min(limit, (inset-y)/dy)
	}
	return max(0, limit)
}

func (g *game) drawCharge(x, y, charge float32) {
	b := &g.b
	x = min(max(x-68, 4), max(4, g.w-140))
	y = min(max(y+12, 44), max(44, g.h-40))
	rect := func(l, t, r, bot float32, c rgba) { b.quad(l, t, r, t, r, bot, l, bot, c) }
	rect(x, y, x+136, y+32, rgba{.10, .055, .035, .94})
	rect(x+1, y+1, x+135, y+3, cKlavdiaGold)
	for i := 0; i < 12; i++ {
		left := x + 8 + float32(i)*10
		fill := min(1, max(0, charge*12-float32(i)))
		rect(left, y+19, left+8, y+27, rgba{.28, .19, .15, 1})
		if fill > 0 {
			rect(left, y+19, left+8*fill, y+27, rgba{1, .37 + .54*charge, .11, 1})
		}
	}
	b.flush()
	label := fmt.Sprintf("POWER %3.0f%%", charge*100)
	if charge >= 1 {
		label = "MAX - RELEASE"
	}
	ebitenutil.DebugPrintAt(b.dst, label, int(x+8), int(y+4))
}
