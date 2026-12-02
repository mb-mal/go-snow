package main

// Отрисовка: одна текстура-атлас, всё рисуется пачками треугольников.

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

type rgba [4]float32 // premultiplied

func (c rgba) mul(k float32) rgba { return rgba{c[0] * k, c[1] * k, c[2] * k, c[3] * k} }

var (
	cWhite  = rgba{1, 1, 1, 1}
	cSnow   = rgba{0.96, 0.98, 1, 1}
	cIce    = rgba{0.55 * 0.8, 0.8 * 0.8, 1 * 0.8, 0.8}
	cDrop   = rgba{0.5 * 0.7, 0.75 * 0.7, 1 * 0.7, 0.7}
	cCoal   = rgba{0.08, 0.08, 0.1, 1}
	cCarrot = rgba{1, 0.5, 0.1, 1}
	cTwig   = rgba{0.35, 0.22, 0.12, 1}
	palette = []rgba{{1, 0.3, 0.3, 1}, {0.3, 1, 0.5, 1}, {0.4, 0.6, 1, 1}, {1, 0.85, 0.3, 1}, {1, 0.4, 1, 1}, {0.6, 1, 1, 1}}
)

// ---------- атлас ----------

const (
	cell      = 16
	cellSolid = 0 // сплошной белый — для сугробов, сосулек, снеговиков
	cellDot   = 1 // мягкая точка — дальний снег, искры
	cellFlake = 2 // 2..5 — чёткие снежинки
	cellBlur  = 6 // 6..9 — размытые (ближний план)
	nCells    = 10
	solidUV   = cell / 2
)

type seg struct{ ax, ay, bx, by float64 }

func segDist(px, py float64, s seg) float64 {
	vx, vy := s.bx-s.ax, s.by-s.ay
	t := math.Max(0, math.Min(1, ((px-s.ax)*vx+(py-s.ay)*vy)/(vx*vx+vy*vy)))
	return math.Hypot(px-s.ax-vx*t, py-s.ay-vy*t)
}

// Шестилучевая снежинка, 4 варианта узора.
func flakeSegs(v int, cx, cy, L float64) []seg {
	var s []seg
	for k := 0; k < 6; k++ {
		a := float64(k)*math.Pi/3 - math.Pi/2
		dx, dy := math.Cos(a), math.Sin(a)
		s = append(s, seg{cx, cy, cx + dx*L, cy + dy*L})
		var br [][2]float64 // позиция веточки вдоль луча и её длина, доли L
		switch v % 4 {
		case 0:
			br = [][2]float64{{0.6, 0.35}}
		case 1:
			br = [][2]float64{{0.4, 0.3}, {0.72, 0.22}}
		case 2:
			br = [][2]float64{{0.55, 0.3}}
		default:
			br = [][2]float64{{0.35, 0.4}, {0.75, 0.18}}
		}
		for _, b := range br {
			for _, sg := range []float64{-1, 1} {
				ang := a + sg*math.Pi/4
				x, y := cx+dx*L*b[0], cy+dy*L*b[0]
				s = append(s, seg{x, y, x + math.Cos(ang)*L*b[1], y + math.Sin(ang)*L*b[1]})
			}
		}
		if v%4 == 2 { // шестиугольная пластинка в центре
			a2 := a + math.Pi/3
			s = append(s, seg{cx + dx*L*0.3, cy + dy*L*0.3, cx + math.Cos(a2)*L*0.3, cy + math.Sin(a2)*L*0.3})
		}
	}
	return s
}

func makeAtlas() *ebiten.Image {
	img := image.NewNRGBA(image.Rect(0, 0, cell*nCells, cell))
	set := func(c, x, y int, a float64) {
		if a > 0 {
			img.SetNRGBA(c*cell+x, y, color.NRGBA{255, 255, 255, uint8(math.Min(1, a) * 255)})
		}
	}
	const mid = cell / 2.0
	for y := 0; y < cell; y++ {
		for x := 0; x < cell; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			set(cellSolid, x, y, 1)
			d := math.Hypot(px-mid, py-mid)
			set(cellDot, x, y, math.Pow(math.Max(0, 1-d/7.5), 1.5))
			for v := 0; v < 4; v++ {
				dm := 99.0
				for _, s := range flakeSegs(v, mid, mid, 6.8) {
					dm = math.Min(dm, segDist(px, py, s))
				}
				set(cellFlake+v, x, y, 1-(dm-0.5)/0.8)
				set(cellBlur+v, x, y, (1-(dm-0.6)/2.2)*0.8)
			}
		}
	}
	return ebiten.NewImageFromImage(img)
}

// ---------- пачка треугольников ----------

type batch struct {
	vs  []ebiten.Vertex
	is  []uint16
	src *ebiten.Image
	dst *ebiten.Image
	op  ebiten.DrawTrianglesOptions
}

func (b *batch) v(x, y, u, w float32, c rgba) {
	b.vs = append(b.vs, ebiten.Vertex{DstX: x, DstY: y, SrcX: u, SrcY: w,
		ColorR: c[0], ColorG: c[1], ColorB: c[2], ColorA: c[3]})
}

func (b *batch) reserve(n int) uint16 {
	if len(b.vs)+n > 65000 {
		b.flush()
	}
	return uint16(len(b.vs))
}

func (b *batch) quad(x0, y0, x1, y1, x2, y2, x3, y3 float32, c rgba) {
	n := b.reserve(4)
	b.v(x0, y0, solidUV, solidUV, c)
	b.v(x1, y1, solidUV, solidUV, c)
	b.v(x2, y2, solidUV, solidUV, c)
	b.v(x3, y3, solidUV, solidUV, c)
	b.is = append(b.is, n, n+1, n+2, n, n+2, n+3)
}

func (b *batch) tri(x0, y0, x1, y1, x2, y2 float32, c rgba) {
	n := b.reserve(3)
	b.v(x0, y0, solidUV, solidUV, c)
	b.v(x1, y1, solidUV, solidUV, c)
	b.v(x2, y2, solidUV, solidUV, c)
	b.is = append(b.is, n, n+1, n+2)
}

func (b *batch) square(x, y, s float32, c rgba) {
	b.quad(x, y, x+s, y, x+s, y+s, x, y+s, c)
}

func (b *batch) line(x0, y0, x1, y1, wd float32, c rgba) {
	dx, dy := x1-x0, y1-y0
	l := float32(math.Hypot(float64(dx), float64(dy)))
	if l == 0 {
		return
	}
	nx, ny := -dy/l*wd/2, dx/l*wd/2
	b.quad(x0+nx, y0+ny, x1+nx, y1+ny, x1-nx, y1-ny, x0-nx, y0-ny, c)
}

func (b *batch) circle(cx, cy, r float32, c rgba) {
	const seg = 14
	n := b.reserve(seg + 1)
	b.v(cx, cy, solidUV, solidUV, c)
	for k := 0; k < seg; k++ {
		a := float64(k) * 2 * math.Pi / seg
		b.v(cx+r*float32(math.Cos(a)), cy+r*float32(math.Sin(a)), solidUV, solidUV, c)
	}
	for k := uint16(0); k < seg; k++ {
		b.is = append(b.is, n, n+1+k, n+1+(k+1)%seg)
	}
}

// Сектор круга от угла a0 до a1 (π..2π — верхняя половина).
func (b *batch) arc(cx, cy, r float32, a0, a1 float64, c rgba) {
	const seg = 10
	n := b.reserve(seg + 2)
	b.v(cx, cy, solidUV, solidUV, c)
	for k := 0; k <= seg; k++ {
		a := a0 + (a1-a0)*float64(k)/seg
		b.v(cx+r*float32(math.Cos(a)), cy+r*float32(math.Sin(a)), solidUV, solidUV, c)
	}
	for k := uint16(0); k < seg; k++ {
		b.is = append(b.is, n, n+1+k, n+2+k)
	}
}

// Повёрнутый спрайт из атласа с центром (cx,cy).
func (b *batch) sprite(cx, cy, size, rot float32, idx int, c rgba) {
	n := b.reserve(4)
	h := size / 2
	cs, sn := float32(math.Cos(float64(rot)))*h, float32(math.Sin(float64(rot)))*h
	u0, u1 := float32(idx*cell), float32(idx*cell+cell)
	for k, d := range [4][2]float32{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		u, w := u0, float32(0)
		if k == 1 || k == 2 {
			u = u1
		}
		if k >= 2 {
			w = cell
		}
		b.v(cx+d[0]*cs-d[1]*sn, cy+d[0]*sn+d[1]*cs, u, w, c)
	}
	b.is = append(b.is, n, n+1, n+2, n, n+2, n+3)
}

func (b *batch) flush() {
	if len(b.is) > 0 {
		b.dst.DrawTriangles(b.vs, b.is, b.src, &b.op)
	}
	b.vs, b.is = b.vs[:0], b.is[:0]
}

// ---------- кадр ----------

// контур стрелки курсора относительно кончика
var arrow = [][2]float32{{0, 0}, {0, 16}, {4, 12}, {7, 18}, {9, 17}, {6, 11}, {11, 11}}

func (g *game) Draw(s *ebiten.Image) {
	if g.paused {
		return
	}
	b := &g.b
	b.dst = s
	b.op.Blend = ebiten.BlendSourceOver

	g.drawFlakes(0) // дальний план — за сугробами
	g.drawLedges()
	g.drawSnowmen()
	g.drawCat()
	g.drawRocketSmoke()
	g.drawWorm()
	g.drawFlakes(1)
	for _, p := range g.bits {
		if p.kind != kSpark {
			b.square(p.x-p.s/2, p.y-p.s/2, p.s, p.c)
		}
	}
	g.drawFlakes(2) // ближний план — поверх всего
	g.drawFrost()
	g.drawBlasts()
	b.flush()

	// искры салюта — со сложением цветов
	b.op.Blend = ebiten.BlendLighter
	for _, p := range g.bits {
		if p.kind == kSpark {
			b.sprite(p.x, p.y, p.s*3, 0, cellDot, p.c.mul(min(p.life, 1)))
		}
	}
	for _, r := range g.rockets {
		b.sprite(r.x, r.y, 6, 0, cellDot, rgba{1, 0.9, 0.6, 1})
	}
	g.drawMissileFlames()
	b.flush()
	g.drawWormText(s)
	b.op.Blend = ebiten.BlendSourceOver
	g.drawCharacterSpeech()
}

func (g *game) drawFlakes(layer uint8) {
	L := &layers[layer]
	c := cWhite.mul(L.alpha)
	for i := range g.fl {
		p := &g.fl[i]
		if p.off || p.layer != layer {
			continue
		}
		idx := cellFlake + int(p.kind)
		if layer == 2 {
			idx = cellBlur + int(p.kind)
		} else if p.s < 3 {
			idx = cellDot
		}
		g.b.sprite(p.x, p.y, p.s, p.rot, idx, c)
	}
}

func (g *game) drawLedges() {
	b := &g.b
	for k := len(g.order) - 1; k >= 0; k-- {
		w := g.order[k]
		h := func(i int) float32 {
			if i < 0 || i >= len(w.snow) || !w.vis[i] {
				return 0
			}
			return w.snow[i]
		}
		for i := range w.snow {
			if !w.vis[i] {
				continue
			}
			x0 := w.l + float32(i)*col
			x1 := min(x0+col, w.l+w.w)
			if hl, hr := (h(i-1)+h(i))/2, (h(i)+h(i+1))/2; hl+hr > 0.3 {
				b.quad(x0, w.t-hl, x1, w.t-hr, x1, w.t, x0, w.t, cSnow)
			}
			if l := w.ice[i]; l > 0.5 {
				x, bw := x0+col/2, 1.5+l*0.08
				b.tri(x-bw, w.t, x+bw, w.t, x, w.t+l, cIce)
				// блик, иногда вспыхивающий
				gl := float32(math.Pow(math.Max(0, math.Sin(float64(g.t)*0.045+float64(i)*1.7)), 16))
				b.tri(x-bw*0.7, w.t, x-bw*0.2, w.t, x-bw*0.05, w.t+l*0.8, cWhite.mul(0.25+0.6*gl))
				if gl > 0.5 {
					b.sprite(x, w.t+l*0.55, 7*gl, 0, cellDot, cWhite.mul(gl))
				}
			}
		}
	}
}

func (g *game) drawSnowmen() {
	b := &g.b
	for _, m := range g.snowmen {
		x, ys, rs := m.parts()
		for k := 0; k < 3; k++ {
			b.circle(x, ys[k], rs[k], cSnow)
		}
		r, r1 := rs[2], rs[1]
		dot := max(0.8, r*0.13)
		b.circle(x-r*0.35, ys[2]-r*0.15, dot, cCoal) // глаза
		b.circle(x+r*0.35, ys[2]-r*0.15, dot, cCoal)
		b.tri(x, ys[2]+r*0.05, x, ys[2]+r*0.35, x+r*1.3, ys[2]+r*0.2, cCarrot) // нос
		b.circle(x, ys[1]-r1*0.25, max(0.8, r1*0.1), cCoal)                    // пуговицы
		b.circle(x, ys[1]+r1*0.25, max(0.8, r1*0.1), cCoal)
		b.line(x-r1*0.9, ys[1], x-r1*2, ys[1]-r1*0.9, 1.2, cTwig) // руки
		b.line(x+r1*0.9, ys[1], x+r1*2, ys[1]-r1*0.9, 1.2, cTwig)
		b.quad(x-r*0.7, ys[2]-r*0.75, x+r*0.7, ys[2]-r*0.75, x+r*0.55, ys[2]-r*1.6, x-r*0.55, ys[2]-r*1.6, cCoal) // шапка-ведро
	}
}

func (g *game) drawFrost() {
	f := g.frost
	if f <= 0 {
		return
	}
	b := &g.b
	cx, cy := g.cx, g.cy
	c := cIce.mul(f)
	t := 1 + f*1.5
	for i := range arrow { // ледяная корка по контуру
		a, z := arrow[i], arrow[(i+1)%len(arrow)]
		dx, dy := z[0]-a[0], z[1]-a[1]
		ln := float32(math.Hypot(float64(dx), float64(dy)))
		nx, ny := -dy/ln*t, dx/ln*t
		b.quad(cx+a[0], cy+a[1], cx+z[0], cy+z[1], cx+z[0]+nx, cy+z[1]+ny, cx+a[0]+nx, cy+a[1]+ny, c)
	}
	th := f * 5 // снежная шапка на правом скате
	b.quad(cx, cy-t, cx+11+t, cy+11-t, cx+11+t, cy+11-t-th, cx, cy-t-th*0.3, cSnow)
	b.tri(cx-1, cy+16, cx+2, cy+16, cx, cy+16+f*10, cIce) // сосульки снизу
	b.tri(cx+7, cy+18, cx+9, cy+17, cx+8, cy+18+f*7, cIce)
}
