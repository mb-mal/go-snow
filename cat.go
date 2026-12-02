package main

// Воксельный рыжий кот. Сам приходит с края экрана, гуляет по верхним кромкам
// окон и смахивает лапой снег, иногда садится умываться, перепрыгивает
// с окна на окно по баллистической дуге, а снизу забирается на окна
// по их боковой стороне. Если в него стреляют, задевают курсором
// или червяком — подпрыгивает, мяукает и убегает за край экрана на 5 минут,
// потом приходит с другой стороны.

import (
	"math"
	"math/rand"
)

type catState int

const (
	catAway catState = iota
	catWalk
	catSit
	catAir
	catClimb
)

const (
	catWalkV   = 0.9 // px/тик
	catRunV    = 3.4
	catGrav    = 0.45 // кошки прыгают «легче», чем падает снег
	catStep    = 8    // перешагивает сугробы и ступеньки до 8 px
	catJumpMax = 210  // по горизонтали
	catJumpUp  = 180  // вверх
	catAwayFor = 300  // секунд после испуга
	catClimbV  = 1.5
)

type cat struct {
	state          catState
	x, y, vx, vy   float32 // y — уровень лап
	face           float32
	ph             float32 // фаза шага
	tail           float32 // фаза хвоста
	t              float32 // таймер состояния
	away           float32
	fromLeft       bool // откуда придёт
	entering       bool
	fleeing        bool
	tilt, squash   float32
	meow, blink    float32
	lick, sweepAnm float32

	climbX, climbIn float32 // по какой стороне окна лезет и куда потом спрыгнуть
	climbW          *ledge
	pending         bool // летит к стене, чтобы лезть
}

func newCat() *cat {
	return &cat{state: catAway, away: 25 + rand.Float32()*40, fromLeft: rand.Intn(2) == 0, face: 1}
}

func (c *cat) present() bool { return c != nil && c.state != catAway }

func (g *game) catHit(x, y, r float32) bool {
	c := g.cat
	return c.present() && absf(x-c.x) < 16+r && y > c.y-26-r && y < c.y+2+r
}

func (g *game) updateCat() {
	c := g.cat
	if c == nil {
		return
	}
	const dt = 1.0 / tps
	c.tail += dt * 2.2
	c.squash = max(0, c.squash-dt*4)
	c.meow = max(0, c.meow-dt)
	c.lick = max(0, c.lick-dt)
	c.sweepAnm = max(0, c.sweepAnm-dt*3)
	if c.blink > 0 {
		c.blink -= dt
	} else if rand.Float32() < 0.006 {
		c.blink = 0.15
	}

	switch c.state {
	case catAway:
		if c.away -= dt; c.away <= 0 {
			g.catEnter(c)
		}
		return
	case catSit:
		if c.lick <= 0 && rand.Float32() < 0.01 {
			c.lick = 1.5 // умывается
		}
		if c.t -= dt; c.t <= 0 {
			c.state = catWalk
			if rand.Intn(3) == 0 {
				c.face = -c.face
			}
		}
		g.catStick(c)
	case catWalk:
		g.catWalk(c)
	case catAir:
		g.catAir(c)
	case catClimb:
		g.catClimb(c)
	}

	// помехи курсором: задел на ходу
	if c.present() && !c.fleeing && hypot(g.vcx, g.vcy) > 2 {
		if _, _, d := nearest(c.x, c.y-10, g.px0-g.vcx, g.py0-g.vcy, g.px0, g.py0); d < 16 {
			g.disturbCat(g.px0)
		}
	}
}

func (g *game) catEnter(c *cat) {
	edge := float32(6)
	c.face, c.x = 1, -24
	if !c.fromLeft {
		edge, c.face, c.x = g.w-6, -1, g.w+24
	}
	s, ok := g.surfaceBelow(edge, 0) // верхняя кромка у края экрана
	if !ok {
		s = g.h
	}
	c.y, c.vx, c.vy = s, 0, 0
	c.state, c.entering, c.fleeing = catWalk, true, false
}

func (g *game) catGone(c *cat) {
	c.state, c.away = catAway, catAwayFor
	c.fromLeft = c.x > g.w/2 // вернётся с другой стороны
	c.fleeing = false
}

// Сидит — держится на своей кромке, а если опору убрали, падает.
func (g *game) catStick(c *cat) {
	if s, ok := g.surfaceBelow(c.x, c.y-catStep); ok && s <= c.y+catStep {
		c.y += (s - c.y) * 0.5
		return
	}
	c.state, c.vx, c.vy = catAir, 0, 0
}

func (g *game) catWalk(c *cat) {
	v := float32(catWalkV)
	if c.fleeing {
		v = catRunV
	}
	c.ph += v * 0.22
	nx := c.x + c.face*v

	if nx < 4 || nx > g.w-4 { // край экрана
		if c.entering || c.fleeing {
			c.x = nx
			if c.fleeing && (nx < -30 || nx > g.w+30) {
				g.catGone(c)
			}
			return
		}
		c.face = -c.face
		return
	}
	c.entering = false

	if !c.fleeing && g.catTryClimb(c, nx) {
		return
	}
	if s, ok := g.surfaceBelow(nx, c.y-catStep); ok && s <= c.y+catStep {
		c.x = nx
		c.y += (s - c.y) * 0.6 // мягко по неровностям сугроба
		if !c.fleeing {
			g.catSweep(c)
			if rand.Float32() < 0.003 {
				c.state, c.t = catSit, 2+rand.Float32()*4
			} else if rand.Float32() < 0.001 {
				c.face = -c.face
			}
		}
		return
	}
	// опора кончилась: прыжок, спуск или разворот
	if tx, ty, ok := g.catTarget(c); ok {
		g.catJump(c, tx, ty)
		return
	}
	if c.fleeing || rand.Float32() < 0.3 {
		c.state, c.vx, c.vy = catAir, c.face*v, -2
		return
	}
	c.face = -c.face
}

// Куда прыгнуть: видимая кромка впереди, до 210 px в сторону, до 180 px вверх.
func (g *game) catTarget(c *cat) (float32, float32, bool) {
	best := float32(1e9)
	var bx, by float32
	found := false
	for _, w := range g.order {
		for j := 1; j+1 < len(w.vis); j += 2 {
			if !w.vis[j-1] || !w.vis[j] || !w.vis[j+1] { // нужна опора под всеми лапами
				continue
			}
			x := w.colX(j)
			dx := (x - c.x) * c.face
			if dx < 20 || dx > catJumpMax {
				continue
			}
			y := w.t - w.snow[j]
			dy := y - c.y
			if dy < -catJumpUp || dy > 420 {
				continue
			}
			sc := dx*0.4 + absf(dy)*0.5 + rand.Float32()*40
			if !c.fleeing && dy < -10 {
				sc -= 30 // гуляя, кошки любят забираться повыше
			}
			if sc < best {
				best, bx, by, found = sc, x, y, true
			}
		}
	}
	return bx, by, found
}

// Баллистический прыжок: время полёта растёт с расстоянием,
// начальная скорость подобрана так, чтобы приземлиться точно в цель.
func (g *game) catJump(c *cat, tx, ty float32) {
	dx, dy := tx-c.x, ty-c.y
	T := min(max(12+hypot(dx, dy)*0.07, 12), 40)
	c.vx = dx / T
	c.vy = (dy - 0.5*catGrav*T*T) / T
	c.state = catAir
}

// Проходя под боковой стороной окна, кот может по ней залезть.
func (g *game) catTryClimb(c *cat, nx float32) bool {
	for i, a := range g.above {
		if i >= len(g.order) {
			break
		}
		w := g.order[i]
		for _, side := range [2]float32{a[0], a[2]} {
			if (c.x-side)*(nx-side) > 0 || a[1] > c.y-30 || a[3] < c.y-catJumpUp {
				continue // не под этой стороной, окно не выше кота или низ окна не достать
			}
			in := float32(1)
			if side == a[2] {
				in = -1
			}
			j := int((side + in*12 - w.l) / col)
			if j < 0 || j >= len(w.vis) || !w.vis[j] {
				continue // наверху некуда встать
			}
			my := (a[1] + min(a[3], c.y)) / 2
			hidden := false // сторону закрывает окно выше
			for k := 0; k < i && !hidden; k++ {
				b := g.above[k]
				hidden = side >= b[0] && side < b[2] && my >= b[1] && my < b[3]
			}
			if hidden || rand.Float32() > 0.6 {
				continue
			}
			c.climbX, c.climbIn, c.climbW, c.face = side-in*13, in, w, in
			if startY := min(c.y, a[3]-6); startY < c.y-4 {
				g.catJump(c, c.climbX, startY) // низ окна выше кота — подпрыгнуть к стене
				c.pending = true
			} else {
				c.x, c.state = c.climbX, catClimb
			}
			return true
		}
	}
	return false
}

func (g *game) catClimb(c *cat) {
	w := c.climbW
	if w == nil || w.dead { // окно исчезло — падает
		c.state, c.vx, c.vy = catAir, 0, 0
		return
	}
	j := min(max(int((c.climbX+c.climbIn*25-w.l)/col), 0), len(w.snow)-1)
	top := w.t - w.snow[j]
	c.x = c.climbX
	c.y -= catClimbV
	c.ph += 0.3
	c.tilt = math.Pi / 2 // вертикально, лапами к стене
	if c.y <= top+4 {    // наверху — запрыгнуть на кромку
		c.tilt, c.face = 0, c.climbIn
		tx := c.climbX + c.climbIn*25
		if s, ok := g.surfaceBelow(tx, top-catStep); ok {
			g.catJump(c, tx, s)
		} else {
			c.state, c.vx, c.vy = catAir, 0, 0
		}
	}
}

func (g *game) catAir(c *cat) {
	if c.pending && absf(c.x-c.climbX) < 4 { // долетел до стены — лезет
		c.pending, c.state = false, catClimb
		c.x, c.vx, c.vy = c.climbX, 0, 0
		return
	}
	py := c.y
	c.vy = min(c.vy+catGrav, 14)
	c.x += c.vx
	c.y += c.vy
	c.tilt = float32(math.Atan2(float64(-c.vy), float64(absf(c.vx)+2))) * 0.5 // нос по траектории
	if c.fleeing && (c.x < -30 || c.x > g.w+30) {
		g.catGone(c)
		return
	}
	if c.vy > 0 {
		if s, ok := g.surfaceBelow(c.x, py-catStep); ok && c.y >= s {
			c.y, c.vx, c.vy, c.tilt = s, 0, 0, 0
			c.state, c.squash, c.pending = catWalk, 1, false
			g.puff(c.x, s, 3, kSnow)
			return
		}
	}
	if c.y > g.h+60 {
		c.y, c.vx, c.vy, c.tilt = g.h, 0, 0, 0
		c.state = catWalk
	}
}

// Смахивает лапой снег перед собой: он падает с кромки вниз, перед окном.
func (g *game) catSweep(c *cat) {
	fx := c.x + c.face*10
	for _, w := range g.order {
		if fx < w.l || fx >= w.l+w.w {
			continue
		}
		j := int((fx - w.l) / col)
		if j >= len(w.vis) || !w.vis[j] || c.y < w.t-w.max-catStep || c.y > w.t+catStep {
			continue
		}
		if w.snow[j] > 0.2 {
			a := min(w.snow[j], 0.9)
			w.snow[j] -= a
			c.sweepAnm = 1
			if rand.Float32() < 0.6 {
				g.spawn(bit{x: fx, y: w.t - w.snow[j] - 2, vx: c.face*(0.6+rand.Float32()*1.2) + rnd(0.5),
					vy: -1.2 - rand.Float32()*1.8, s: 1.5 + rand.Float32(), kind: kSnow, c: cSnow, nl: 40})
			}
			if rand.Float32() < 0.02 {
				play(sndSweep, 0.15)
			}
		}
		return
	}
}

// Испуг: подскок, «мяу» и бегство от опасности за край экрана.
func (g *game) disturbCat(fromX float32) {
	c := g.cat
	if !c.present() || c.fleeing {
		return
	}
	c.fleeing, c.entering = true, false
	c.face = 1
	if fromX > c.x {
		c.face = -1
	}
	c.state, c.vx, c.vy = catAir, c.face*1.2, -7
	c.pending, c.tilt = false, 0
	c.meow = 0.7
	play(sndMeow, 0.9)
}

// ---------- отрисовка ----------

type catVoxel struct {
	x, y  float32 // клетки: x — вперёд, y — вверх от лап
	c     rgba
	layer int8 // 0 дальние лапы, 1 хвост, 2 тело, 3 голова, 4 ближние лапы
}

var (
	cFur    = rgba{0.93, 0.58, 0.24, 1}
	cStripe = rgba{0.72, 0.38, 0.14, 1}
	cCream  = rgba{1, 0.9, 0.75, 1}
	cPink   = rgba{1, 0.6, 0.65, 1}
	cEye    = rgba{0.45, 0.85, 0.35, 1}
	cDark   = rgba{0.15, 0.1, 0.08, 1}
	catBuf  []catVoxel
)

func shade(c rgba, k float32) rgba { return rgba{c[0] * k, c[1] * k, c[2] * k, c[3]} }

func (g *game) drawCat() {
	g.drawCatActor(g.cat, 1)
}

func (g *game) drawCatActor(c *cat, opacity float32) {
	if !c.present() {
		return
	}
	vs := catBuf[:0]
	add := func(x, y float32, col rgba, layer int8) { vs = append(vs, catVoxel{x, y, col, layer}) }

	walking := c.state == catWalk || c.state == catClimb
	sitting := c.state == catSit
	air := c.state == catAir
	run := c.fleeing
	bob := float32(0)
	if walking {
		bob = float32(math.Sin(float64(c.ph*2))) * 0.25
	}

	// тело — эллипсоид; сидя поворачивается вокруг задних лап
	sitA := float32(0)
	if sitting {
		sitA = 0.85
	}
	sa, ca := float32(math.Sin(float64(sitA))), float32(math.Cos(float64(sitA)))
	rotB := func(x, y float32) (float32, float32) {
		x, y = x+5, y-4
		return -5 + x*ca - y*sa, 4 + x*sa + y*ca
	}
	sitDrop := float32(0)
	if sitting {
		sitDrop = -2
	}
	for cx := -7; cx <= 7; cx++ {
		for cy := 3; cy <= 10; cy++ {
			ex, ey := float32(cx)/6.5, (float32(cy)-6.5)/3
			if ex*ex+ey*ey > 1 {
				continue
			}
			clr := cFur
			if cy <= 4 {
				clr = cCream // светлое брюшко
			} else if cy >= 7 && (cx+21)%3 == 0 {
				clr = cStripe // полоски на спине
			}
			x, y := rotB(float32(cx), float32(cy))
			add(x, y+bob+sitDrop, shade(clr, 0.8+0.05*float32(cy-3)), 2) // свет сверху
		}
	}

	if sitting { // поджатые задние лапы — округлый «окорок» сбоку
		for cx := -6; cx <= -1; cx++ {
			for cy := 0; cy <= 5; cy++ {
				if dx, dy := float32(cx)+3.5, float32(cy)-2.6; dx*dx+dy*dy <= 7.5 {
					add(float32(cx), float32(cy), shade(cFur, 0.82+0.04*float32(cy)), 4)
				}
			}
		}
		add(-1, 0, cCream, 4) // задняя лапка
		add(0, 0, cCream, 4)
	}

	// голова
	hx, hy := float32(8.5), float32(10)
	if sitting {
		hx, hy = 3.5, 15
	}
	if c.lick > 0 { // умывается: голова к груди
		hx -= 1.5
		hy -= 2 + float32(math.Abs(math.Sin(float64(c.lick*10))))
	}
	if walking {
		hy += bob * 1.5
	}
	for cx := -3; cx <= 3; cx++ {
		for cy := -3; cy <= 3; cy++ {
			if cx*cx+cy*cy > 10 {
				continue
			}
			clr := cFur
			if cy <= -1 && cx >= 1 {
				clr = cCream // щёки
			} else if cy >= 2 && cx%2 == 0 {
				clr = cStripe
			}
			add(hx+float32(cx), hy+float32(cy), shade(clr, 0.88+0.04*float32(cy)), 3)
		}
	}
	earH := float32(4)
	if run {
		earH = 3 // испугался — уши прижаты
	}
	add(hx-1, hy+3, cFur, 3)
	add(hx-1, hy+earH, shade(cFur, 1.05), 3)
	add(hx+1, hy+3, cPink, 3)
	add(hx+2, hy+3, cFur, 3)
	add(hx+2, hy+earH, shade(cFur, 1.05), 3)
	if c.blink > 0 {
		add(hx+1, hy+0.5, cDark, 3)
	} else {
		add(hx+1, hy+1, cEye, 3)
	}
	add(hx+3, hy, cPink, 3) // нос
	if c.meow > 0 {
		add(hx+2, hy-2, cDark, 3)
		add(hx+3, hy-2, cPink, 3)
	}

	// лапы: шаг — диагональные пары, бег — галоп
	type leg struct {
		hx    float32
		off   float64
		near  bool
		front bool
	}
	legs := []leg{{5, 0, true, true}, {4, math.Pi, false, true}, {-4, math.Pi, true, false}, {-5, 0, false, false}}
	if run {
		legs = []leg{{5, 0, true, true}, {4, 0.4, false, true}, {-4, math.Pi, true, false}, {-5, math.Pi + 0.4, false, false}}
	}
	stride, lift := float32(1.6), float32(1)
	if run {
		stride, lift = 2.6, 1.8
	}
	for _, l := range legs {
		layer, k := int8(0), float32(0.7)
		if l.near {
			layer, k = 4, 1
		}
		hipX, hipY := l.hx, float32(4)+bob
		var fx, fy float32
		switch {
		case sitting && l.front: // прямые передние лапы от груди
			hipX, hipY, fx, fy = 2.5, 10, 2.5, 0
			if !l.near {
				hipX, fx = 1.5, 1.5
			}
		case sitting:
			continue // задние лапы спрятаны под «окороком»
		case air:
			fx, fy = hipX+2, 1
			if !l.front {
				fx = hipX - 2
			}
		default:
			ph := float64(c.ph) + l.off
			fx = hipX + float32(math.Sin(ph))*stride
			fy = max(0, -float32(math.Cos(ph))) * lift
			if l.front && l.near && c.sweepAnm > 0 { // взмах лапой по снегу
				fx += c.sweepAnm * 2
				fy += c.sweepAnm * 1.5
			}
		}
		n := int(max(absf(fx-hipX), absf(fy-hipY))) + 1 // воксели без щелей
		for s := 0; s <= n; s++ {
			f := float32(s) / float32(n)
			clr := cFur
			if s == n {
				clr = cCream // белые «носочки»
			}
			add(hipX+(fx-hipX)*f, hipY+(fy-hipY)*f, shade(clr, k), layer)
		}
	}

	// хвост: цепочка вокселей с волной от основания к кончику
	tx, ty := float32(-6.5), float32(8)+bob
	a0, bend := 115.0, 7.0 // градусы
	switch {
	case run:
		a0, bend = 172, 0 // трубой назад
	case sitting:
		tx, ty, a0, bend = -6, 1.5, 190, 22 // обвит вокруг лап
	}
	for k := 0; k < 9; k++ {
		a := (a0 + float64(k)*bend + math.Sin(float64(c.tail)*2-float64(k)*0.6)*10) * math.Pi / 180
		tx += float32(math.Cos(a))
		ty += float32(math.Sin(a))
		clr := cFur
		if k%2 == 1 {
			clr = cStripe
		}
		add(tx, ty, clr, 1)
		if run { // распушился
			add(tx, ty+1, shade(clr, 1.05), 1)
		}
	}
	catBuf = vs

	// в экранные координаты: зеркало по взгляду, сплющивание при приземлении, наклон в прыжке
	b := &g.b
	sx, sy := 1+0.15*c.squash, 1-0.25*c.squash
	cs, sn := float32(math.Cos(float64(c.tilt))), float32(math.Sin(float64(c.tilt)))
	for layer := int8(0); layer <= 4; layer++ {
		for _, v := range vs {
			if v.layer != layer {
				continue
			}
			lx, ly := v.x*vox*sx, v.y*vox*sy-14
			rx, ry := lx*cs-ly*sn, lx*sn+ly*cs+14
			X, Y := c.x+c.face*rx, c.y-ry
			b.square(X-0.4, Y-0.4, vox, shade(v.c, 0.6).mul(opacity))
			b.square(X-1, Y-1, vox-0.3, v.c.mul(opacity))
		}
	}
}
