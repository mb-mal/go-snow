package main

import "math"

type blast struct{ x, y, age float32 }
type rocketSmoke struct{ x, y, age, size float32 }

func (g *game) addRocketSmoke(x, y float32) {
	if len(g.rocketSmoke) < 256 {
		g.rocketSmoke = append(g.rocketSmoke, rocketSmoke{x: x, y: y, size: 5})
	}
}

func (g *game) addBlast(x, y float32) {
	if len(g.blasts) >= 12 {
		g.blasts = g.blasts[1:]
	}
	g.blasts = append(g.blasts, blast{x: x, y: y})
	if g.wm != nil {
		g.wm.say(g.wm.model().blastLine)
	}
}

func (g *game) updateCombatEffects() {
	n := 0
	for _, p := range g.blasts {
		p.age += 1.0 / tps
		if p.age < 1.6 {
			g.blasts[n] = p
			n++
		}
	}
	g.blasts = g.blasts[:n]
	n = 0
	for _, p := range g.rocketSmoke {
		p.age += 1.0 / tps
		p.x += g.wind * .08
		p.y -= .3
		p.size += .7
		if p.age < .9 {
			g.rocketSmoke[n] = p
			n++
		}
	}
	g.rocketSmoke = g.rocketSmoke[:n]
}

func (g *game) drawRocketSmoke() {
	for _, p := range g.rocketSmoke {
		a := (1 - p.age/.9) * .35
		g.b.sprite(p.x, p.y, p.size, 0, cellDot, rgba{.35 * a, .32 * a, .3 * a, a})
	}
}

func (g *game) drawRocket(m missile) {
	v := hypot(m.vx, m.vy)
	if v < .01 {
		return
	}
	dx, dy := m.vx/v, m.vy/v
	point := func(x, y float32) (float32, float32) { return m.x + dx*x - dy*y, m.y + dy*x + dx*y }
	quad := func(x0, y0, x1, y1, x2, y2, x3, y3 float32, c rgba) {
		ax, ay := point(x0, y0)
		bx, by := point(x1, y1)
		cx, cy := point(x2, y2)
		ex, ey := point(x3, y3)
		g.b.quad(ax, ay, bx, by, cx, cy, ex, ey, c)
	}
	// 29 x 13 px rocket: silver body, orange warhead, fins, exhaust.
	quad(-25, -7, -13, -3, -13, 3, -25, 7, cKlavdiaInk)
	quad(-24, -5, -16, -3, -16, 3, -24, 5, cKlavdiaGold)
	quad(-23, -4, -4, -4, 4, 0, -4, 4, cKlavdiaInk)
	quad(-21, -3, -5, -3, 2, 0, -5, 3, rgba{.77, .8, .82, 1})
	quad(-8, -3, -4, -3, 2, 0, -4, 3, cCarrot)
	ax, ay := point(-19, -1.7)
	bx, by := point(-8, -1.7)
	g.b.line(ax, ay, bx, by, 1, cWhite)
	flame := float32(9 + 3*math.Sin(float64(g.tick)*2.1))
	quad(-23, -2, -23-flame, 0, -23, 2, -22, 0, rgba{1, .38, .07, 1})
	quad(-23, -1, -27, 0, -23, 1, -22, 0, rgba{1, .92, .4, 1})
}

func (g *game) drawBlasts() {
	b := &g.b
	for _, p := range g.blasts {
		t := p.age
		// Rising dark smoke, then the short hot fireball on top of it.
		for i := 0; i < 9; i++ {
			a := float64(i) * 2.39996
			d := float32(10) + t*21
			x := p.x + float32(math.Cos(a))*d
			y := p.y + float32(math.Sin(a))*d*.5 - t*31
			opacity := max(float32(0), (1-t/1.6)) * .45
			b.sprite(x, y, 28+t*48, 0, cellDot, rgba{.19 * opacity, .17 * opacity, .16 * opacity, opacity})
		}
		if t < .7 {
			fade := min(float32(1), (0.7-t)/.35)
			for i := 0; i < 11; i++ {
				a := float64(i) * 2.39996
				d := 13 + float32(math.Sin(float64(i)*3))*8 + t*70
				x := p.x + float32(math.Cos(a))*d
				y := p.y + float32(math.Sin(a))*d*.7 - t*18
				b.circle(x, y, 14+12*fade, rgba{fade, .23 * fade, .015 * fade, fade})
				b.circle(x, y-3, 10+9*fade, rgba{fade, .68 * fade, .08 * fade, fade})
				b.sprite(x, y-4, 36, 0, cellDot, rgba{fade, .97 * fade, .54 * fade, fade})
			}
		}
		if t < .7 {
			fade := 1 - t/.7
			r := 12 + 125*float32(math.Sqrt(float64(t/.7)))
			for i := 0; i < 64; i++ {
				a, z := float64(i)*math.Pi/32, float64(i+1)*math.Pi/32
				b.line(p.x+r*float32(math.Cos(a)), p.y+r*float32(math.Sin(a)), p.x+r*float32(math.Cos(z)), p.y+r*float32(math.Sin(z)), 1+3*fade, rgba{fade, .78 * fade, .28 * fade, fade})
			}
		}
		if t < .16 {
			fade := 1 - t/.16
			b.sprite(p.x, p.y, 95, 0, cellDot, rgba{fade, fade, .8 * fade, fade})
		}
	}
}
