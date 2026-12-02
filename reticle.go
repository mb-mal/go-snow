package main

import "math"

// A 32-pixel crosshair with a dark outline stays readable on snow and windows.
func (g *game) drawReticle(x, y float32) {
	b := &g.b
	outline := rgba{0.07, 0.05, 0.04, 1}
	accent := rgba{1, 0.3, 0.1, 1}
	for i := 0; i < 24; i++ {
		a, z := float64(i)*math.Pi/12, float64(i+1)*math.Pi/12
		x0, y0 := x+9*float32(math.Cos(a)), y+9*float32(math.Sin(a))
		x1, y1 := x+9*float32(math.Cos(z)), y+9*float32(math.Sin(z))
		b.line(x0, y0, x1, y1, 3.5, outline)
		b.line(x0, y0, x1, y1, 1.4, cWhite)
	}
	for _, d := range [][2]float32{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		x0, y0 := x+d[0]*6, y+d[1]*6
		x1, y1 := x+d[0]*16, y+d[1]*16
		b.line(x0, y0, x1, y1, 4.5, outline)
		b.line(x0, y0, x1, y1, 2.2, accent)
	}
	b.circle(x, y, 2.8, outline)
	b.circle(x, y, 1.3, cWhite)
}
