package main

// Мир и физика: кромки окон со снегом, снежинки, курсор, ветер,
// лавины, снеговики, таяние, капель, салют.

import (
	"math"
	"math/rand"
	"time"
)

// ---------- типы ----------

type ledge struct { // верхняя кромка окна (или низ экрана) со снегом и сосульками
	l, t, w float32
	r       rect
	max     float32
	snow    []float32
	ice     []float32
	vis     []bool
	seen    bool
	big     bool // панель задач или низ экрана: высокие сугробы, снеговики
	dead    bool
}

type flake struct {
	x, y, vx, vy, vt, dx, s, ph, rot, vr float32
	psw, so, jit                         float32 // своя скорость качания, сдвиг фазы, дрожь воздуха
	layer, kind                          uint8
	off                                  bool
}

const (
	kSnow  uint8 = iota // ком снега: падает, снова копится
	kIce                // осколок льда, уголёк, морковка
	kDrop               // капля
	kSpark              // искра салюта
)

type bit struct {
	x, y, vx, vy, s, life, nl float32 // nl — сколько тиков не приземляться
	kind                      uint8
	c                         rgba
}

type rocket struct {
	x, y, vx, vy float32
	c            rgba
}

type snowman struct {
	w       *ledge
	fx, tx  float32 // где стоит и куда перебегает
	running bool
	hop     float32 // фаза подскока при перебежке
	grow    float32
	age     float32 // сколько секунд стоит готовым
	hp      int     // дробинок до развала; ракета и курсор разбивают сразу
	dead    bool
}

// ---------- мелочи ----------

func rnd(a float32) float32 { return (rand.Float32()*2 - 1) * a }
func absf(a float32) float32 {
	if a < 0 {
		return -a
	}
	return a
}
func hypot(x, y float32) float32 { return float32(math.Hypot(float64(x), float64(y))) }

func (g *game) spawn(b bit) {
	if len(g.bits) < maxBits {
		g.bits = append(g.bits, b)
	}
}

func newLedge(l, t, w, mx float32) *ledge {
	n := max(1, int(math.Ceil(float64(w/col))))
	return &ledge{l: l, t: t, w: w, max: mx,
		snow: make([]float32, n), ice: make([]float32, n), vis: make([]bool, n)}
}

func (w *ledge) colX(i int) float32 { return w.l + float32(i)*col + col/2 }

func (w *ledge) add(i int, a float32) {
	w.snow[i] += a
	for _, j := range [2]int{i - 1, i + 1} { // осыпание к соседям
		if j < 0 || j >= len(w.snow) {
			if w.snow[i] > 3 { // с краёв снег сползает
				w.snow[i] -= a
			}
			continue
		}
		if d := w.snow[i] - w.snow[j]; d > 2 {
			w.snow[i] -= d / 3
			w.snow[j] += d / 3
		}
	}
	w.snow[i] = min(w.snow[i], w.max)
}

// Пересекла ли точка поверхность сугроба между py и y; если да — снег прибавляется.
func (g *game) land(x, py, y, amount float32) bool {
	for _, w := range g.order {
		if x < w.l || x >= w.l+w.w {
			continue
		}
		j := int((x - w.l) / col)
		if j >= len(w.vis) || !w.vis[j] {
			continue
		}
		if surf := w.t - w.snow[j]; py <= surf && y >= surf {
			w.add(j, amount)
			return true
		}
	}
	return false
}

func iceLen(i int) float32 { // у каждой колонки своя макс. длина сосульки
	if i%3 != 1 {
		return 0
	}
	h := math.Sin(float64(i)*12.9898) * 43758.5453
	h -= math.Floor(h)
	if h < 0.35 {
		return 0
	}
	return maxIce * float32(h)
}

// ---------- окна и мониторы ----------

func (g *game) drop(w *ledge) { // окно сдвинули/закрыли — снег падает
	w.dead = true
	for i, d := range w.snow {
		if !w.vis[i] {
			continue
		}
		x := w.l + float32(i)*col
		for k := 0; k < int(d/3)+1 && d > 0.5; k++ {
			g.spawn(bit{x: x + rand.Float32()*col, y: w.t - rand.Float32()*d, vx: rnd(0.5), vy: -rand.Float32(),
				s: 2 + rand.Float32()*2, kind: kSnow, c: cSnow, nl: 3})
		}
		if w.ice[i] > 2 {
			g.spawn(bit{x: x, y: w.t + w.ice[i]/2, s: 2, kind: kIce, c: cIce})
		}
	}
}

// Ставит наше окно на основной монитор или на все сразу.
func (g *game) place() {
	all := cfg.Load().AllMon && multiMonitor
	g.mons = append(g.mons[:0], monitors()...)
	var t rect
	for i, m := range g.mons {
		if all {
			if i == 0 {
				t = m
			} else {
				t = rect{min(t.L, m.L), min(t.T, m.T), max(t.R, m.R), max(t.B, m.B)}
			}
		} else if m.L == 0 && m.T == 0 {
			t = m
		}
	}
	ok := t.R > t.L && t.B > t.T
	if ok {
		g.allMon = all
		g.ox, g.oy = float32(t.L), float32(t.T)
	}
	for _, w := range g.wins {
		w.dead = true
	}
	g.wins = map[uintptr]*ledge{}
	g.grounds = nil
	setupOverlay(t, !g.tbHidden, ok)
	g.tbHidden = true
}

func (g *game) setShown(on bool) {
	if g.shown == on || !g.tbHidden {
		return
	}
	g.shown = on
	showOverlay(on)
}

// «Земля» — низ каждого монитора.
func (g *game) buildGrounds() {
	for _, w := range g.grounds {
		w.dead = true
	}
	g.grounds = nil
	for _, m := range g.mons {
		if !g.allMon && (m.L != 0 || m.T != 0) {
			continue
		}
		g.grounds = append(g.grounds, g.newGround((float32(m.L)-g.ox)/g.scale,
			min((float32(m.B)-g.oy)/g.scale, g.h), float32(m.R-m.L)/g.scale))
	}
	if len(g.grounds) == 0 {
		g.grounds = append(g.grounds, g.newGround(0, g.h, g.w))
	}
}

func (g *game) newGround(l, t, w float32) *ledge {
	gr := newLedge(l, t, w, bigSnow)
	gr.big = true
	for i := range gr.vis {
		x := gr.colX(i)
		gr.vis[i] = x >= 0 && x < g.w
	}
	return gr
}

func (g *game) scan() {
	scanned := enumWindows()
	if !g.placed && overlayFound() {
		g.placed = true
		g.place()
	}
	g.fg = foreground()
	for _, w := range g.wins {
		w.seen = false
	}
	g.order, g.above = g.order[:0], g.above[:0]
	s := g.scale
	for _, sw := range scanned {
		lw := g.wins[sw.h]
		if lw != nil && lw.r != sw.r {
			g.drop(lw)
			lw = nil
		}
		if lw == nil {
			mx := float32(maxSnow)
			if sw.tray {
				mx = bigSnow
			}
			lw = newLedge((float32(sw.r.L)-g.ox)/s, (float32(sw.r.T)-g.oy)/s, float32(sw.r.R-sw.r.L)/s, mx)
			lw.r, lw.big = sw.r, sw.tray
			g.wins[sw.h] = lw
		}
		lw.seen = true
		for i := range lw.vis { // кромка видна, если её не закрывает окно выше
			x, y := lw.colX(i), lw.t+1
			v := lw.t > 2 && x >= 0 && x < g.w
			for _, a := range g.above {
				if v && x >= a[0] && x < a[2] && y >= a[1] && y < a[3] {
					v = false
				}
			}
			lw.vis[i] = v
		}
		g.order = append(g.order, lw)
		g.above = append(g.above, [4]float32{lw.l, lw.t, lw.l + lw.w, (float32(sw.r.B) - g.oy) / s})
	}
	for h, w := range g.wins {
		if !w.seen {
			g.drop(w)
			delete(g.wins, h)
		}
	}
	g.order = append(g.order, g.grounds...)
}

// ---------- снежинки и ветер ----------

func (g *game) activeFlakes(s *Settings) int {
	var n float32
	switch s.Intensity {
	case modeLight:
		n = 250
	case modeBlizzard:
		n = blizzardN
	case modeExtreme:
		n = blizzardN * 10 // «Больше! Больше снега! 🤪»
	case modeWeather:
		n = 120
		if w := wx.Load(); w != nil {
			n += min(w.Snow, 1) * 780 // 1 см/ч — уже сильный снегопад
		}
	default:
		n = 550
	}
	n *= 0.75 + 0.5*g.load // нагруженный компьютер — снега больше
	return min(int(n), maxFlakes)
}

func (g *game) resetFlake(p *flake, top bool) {
	L := &layers[p.layer]
	p.x, p.y = rand.Float32()*g.w, rand.Float32()*g.h
	if top {
		p.y = -10 - rand.Float32()*20
		if a := absf(g.wind); a > 0.8 && rand.Float32() < min(a/3, 0.7) { // при ветре — с наветренного края
			p.y = rand.Float32() * g.h
			if g.wind > 0 {
				p.x = -10
			} else {
				p.x = g.w + 10
			}
		}
	}
	p.vt = L.vMin + rand.Float32()*(L.vMax-L.vMin)
	p.dx = rnd(0.2)
	p.vx, p.vy = p.dx+g.wind*L.wind, p.vt
	p.s = L.sMin + rand.Float32()*(L.sMax-L.sMin)
	p.ph = rand.Float32() * 6.28
	p.psw = 0.015 + rand.Float32()*0.05 // у каждой снежинки свой ритм качания
	p.so = rand.Float32() * 6.28        // и свой сдвиг фазы
	p.jit = 0.02 + rand.Float32()*0.025 // сила собственного ветерка
	p.rot, p.vr = rand.Float32()*6.28, rnd(0.03)
	p.kind = uint8(rand.Intn(4))
}

func (g *game) respawn(p *flake, i, active int) {
	if i >= active {
		p.off = true
		return
	}
	g.resetFlake(p, true)
}

// Сила и частота порывов по настройке: 0 — обычные (как раньше), 4 — ураганные.
func gustScale(level int) (amp, rate float32) {
	switch min(max(level, 0), 4) {
	case 1:
		return 0.55, 0.7
	case 2:
		return 1.3, 1.5
	case 3:
		return 2.2, 2.6
	case 4:
		return 3.6, 4.5
	}
	return 1, 1
}

func (g *game) updateWind(s *Settings) {
	amp, base, rate := float32(0.5), float32(0), float32(1.0/(tps*40))
	switch s.Intensity {
	case modeLight:
		amp = 0.25
	case modeBlizzard, modeExtreme: // extreme — та же метель, но снега вдесятеро
		amp, base, rate = 1.2, 2.2*g.windDir, 1.0/(tps*8)
	case modeWeather:
		if w := wx.Load(); w != nil {
			base, amp = w.Wind*0.3, 0.3+absf(w.Wind)*0.08
		}
	}
	gAmp, gRate := gustScale(s.Gusts)
	rate *= gRate // порывы чаще
	t := float64(g.t)
	n := float32(math.Sin(t*0.011) + 0.6*math.Sin(t*0.037+1) + 0.3*math.Sin(t*0.093+2))
	if g.gustDur <= 0 && rand.Float32() < rate { // порыв
		g.gustDur, g.gustT = (3+rand.Float32()*5)*tps, 0
		g.gust = (2 + rand.Float32()*3) * gAmp // и сильнее
		if base < 0 || (base == 0 && rand.Intn(2) == 0) {
			g.gust = -g.gust
		}
	}
	gv := float32(0)
	if g.gustDur > 0 {
		g.gustT++
		p := g.gustT / g.gustDur
		gv = g.gust * float32(math.Sin(math.Pi*float64(p)))
		if p >= 1 {
			g.gustDur = 0
		}
	}
	target := base + amp*n + gv
	if lim := 8 + 3.2*float32(min(max(s.Gusts, 0), 4)); target > lim { // даже ураган не сдувает всё за кадр
		target = lim
	} else if target < -lim {
		target = -lim
	}
	g.wind += (target - g.wind) * 0.05
}

func (g *game) updateFlakes(s *Settings, x0, y0, x1, y1 float32) {
	active := g.activeFlakes(s)
	for i := range g.fl {
		p := &g.fl[i]
		if p.off {
			if i < active && rand.Float32() < 0.02 {
				p.off = false
				g.resetFlake(p, true)
			}
			continue
		}
		L := &layers[p.layer]
		oy := p.y
		p.ph += p.psw // у каждой снежинки свой ритм качания, а не общий на всех
		// турбулентность: чем сильнее поток, тем заметнее вихри — полёт перестаёт быть прямой
		turb := 0.35*L.sway + absf(g.wind)*0.16*L.wind
		sway := float32(math.Sin(float64(p.ph))+0.45*math.Sin(float64(p.ph)*2.7+float64(p.so))) * turb
		p.vx += (g.wind*L.wind + p.dx + sway - p.vx) * airDrag
		p.vx += rnd(p.jit * p.vt) // свой случайный ветерок: путь не идеально прямой
		p.vy += (p.vt - p.vy) * airDrag
		p.vy += rnd(p.jit*p.vt*0.35) + float32(math.Sin(float64(p.ph)*1.7+float64(p.so)))*0.12*L.sway
		p.rot += p.vr
		if p.layer > 0 { // дальний план курсор не задевает
			g.push(&p.x, &p.y, &p.vx, &p.vy, x0, y0, x1, y1)
		}
		p.x += p.vx
		p.y += p.vy
		if p.layer > 0 && p.vy > 0 && g.land(p.x, oy, p.y, p.s*0.15) {
			g.respawn(p, i, active)
			continue
		}
		if p.y > g.h+10 || p.y < -100 || p.x < -40 || p.x > g.w+40 {
			g.respawn(p, i, active)
		}
	}
}

// ---------- курсор ----------

// Ближайшая к (px,py) точка отрезка (ax,ay)-(bx,by) и расстояние до неё.
func nearest(px, py, ax, ay, bx, by float32) (qx, qy, d float32) {
	vx, vy := bx-ax, by-ay
	t := float32(0)
	if l2 := vx*vx + vy*vy; l2 > 0 {
		t = min(max(((px-ax)*vx+(py-ay)*vy)/l2, 0), 1)
	}
	qx, qy = ax+vx*t, ay+vy*t
	return qx, qy, hypot(px-qx, py-qy)
}

// Курсор — массивное тело: увлекает воздух вокруг и отбрасывает частицы при ударе.
// Отрезок (x0,y0)-(x1,y1) — путь центра курсора за тик, чтобы быстрые движения не «проскакивали».
func (g *game) push(x, y, vx, vy *float32, x0, y0, x1, y1 float32) {
	qx, qy, d := nearest(*x, *y, x0, y0, x1, y1)
	if d > curR*wakeR {
		return
	}
	if g.vcx != 0 || g.vcy != 0 { // воздушный след
		k := 0.18 * (1 - d/(curR*wakeR))
		*vx += (g.vcx - *vx) * k
		*vy += (g.vcy - *vy) * k
	}
	if d >= curR {
		return
	}
	nx, ny := float32(0), float32(-1)
	if d > 0.01 {
		nx, ny = (*x-qx)/d, (*y-qy)/d
	}
	// удар о движущуюся стенку: нормальная составляющая отражается с потерями,
	// касательная частично гасится трением
	rx, ry := *vx-g.vcx, *vy-g.vcy
	if vn := rx*nx + ry*ny; vn < 0 {
		rx -= (1 + bounce) * vn * nx
		ry -= (1 + bounce) * vn * ny
		tn := rx*nx + ry*ny
		rx = (rx-tn*nx)*0.85 + tn*nx
		ry = (ry-tn*ny)*0.85 + tn*ny
		*vx, *vy = rx+g.vcx, ry+g.vcy
	}
	if hypot(*x-x1, *y-y1) < curR { // вытолкнуть из тела курсора
		*x, *y = x1+nx*curR, y1+ny*curR
	}
}

func (g *game) updateCursor() (x0, y0, x1, y1 float32) {
	px, py := cursorPos()
	x := (float32(px) - g.ox) / g.scale
	y := (float32(py) - g.oy) / g.scale
	x1, y1 = x+curOX, y+curOY
	x0, y0 = g.px0, g.py0
	if g.t <= 1 || hypot(x1-x0, y1-y0) > 300 { // первый кадр или прыжок после паузы
		x0, y0 = x1, y1
	}
	g.vcx, g.vcy = x1-x0, y1-y0
	if v := hypot(g.vcx, g.vcy); v > maxCurV {
		g.vcx, g.vcy = g.vcx/v*maxCurV, g.vcy/v*maxCurV
	}
	g.px0, g.py0 = x1, y1

	if x != g.cx || y != g.cy {
		if g.frost > 0.05 { // лёд на курсоре трескается и осыпается
			for k := 0; k < int(g.frost*50); k++ {
				g.spawn(bit{x: g.cx + rand.Float32()*12, y: g.cy + rand.Float32()*18, vx: g.vcx*0.3 + rnd(2),
					vy: -rand.Float32() * 3, s: 1 + rand.Float32()*2, kind: kIce, c: cIce})
			}
			play(sndTinkle, 0.4*float64(g.frost))
		}
		g.cx, g.cy, g.curIdle, g.frost = x, y, 0, 0
	} else {
		g.curIdle += 1.0 / tps
		g.frost = min(max((g.curIdle-1.5)/15, 0), 1) // за ~15 с полностью обледенеет
	}

	if hypot(g.vcx, g.vcy) >= knockV {
		g.knock(x0, y0, x1, y1)
	} else {
		g.dent(x1, y1)
	}
	return
}

// Быстрый курсор сбивает снег и сосульки.
func (g *game) knock(x0, y0, x1, y1 float32) {
	lo, hi := min(x0, x1)-curR, max(x0, x1)+curR
	var snow float32
	ice := false
	for _, w := range g.order {
		if hi < w.l || lo > w.l+w.w || max(y0, y1)+curR < w.t-w.max || min(y0, y1)-curR > w.t+maxIce {
			continue
		}
		a := max(0, int((lo-w.l)/col))
		b := min(len(w.snow)-1, int((hi-w.l)/col))
		for i := a; i <= b; i++ {
			if !w.vis[i] {
				continue
			}
			xc := w.colX(i)
			if d := w.snow[i]; d > 0.3 {
				_, _, d1 := nearest(xc, w.t-d, x0, y0, x1, y1)
				_, _, d2 := nearest(xc, w.t-d/2, x0, y0, x1, y1)
				if min(d1, d2) < curR {
					w.snow[i] = 0
					snow += d
					for k := 0; k < int(d/2)+1; k++ {
						g.spawn(bit{x: xc + rnd(col/2), y: w.t - 1 - rand.Float32()*2,
							vx: g.vcx*0.6 + rnd(1.5), vy: min(g.vcy*0.6, 0) - 1 - rand.Float32()*2,
							s: 1.5 + rand.Float32()*2, kind: kSnow, c: cSnow, nl: 4})
					}
				}
			}
			if l := w.ice[i]; l > 1 {
				_, _, d1 := nearest(xc, w.t+l/2, x0, y0, x1, y1)
				_, _, d2 := nearest(xc, w.t+l, x0, y0, x1, y1)
				if min(d1, d2) < curR {
					w.ice[i] = 0
					ice = true
					for k := 0; k < int(l/5)+1; k++ {
						g.spawn(bit{x: xc, y: w.t + rand.Float32()*l, vx: g.vcx*0.5 + rnd(1), vy: g.vcy*0.3 + rnd(1),
							s: 1.5 + rand.Float32()*1.5, kind: kIce, c: cIce})
					}
				}
			}
		}
	}
	play(sndSweep, float64(min(snow/12, 1))*0.7)
	if ice {
		play(sndTinkle, 0.5)
	}
}

// Медленный курсор проминает в сугробе след, снег отодвигается в стороны.
func (g *game) dent(cx, cy float32) {
	for _, w := range g.order {
		if cx+curR < w.l || cx-curR > w.l+w.w || cy > w.t || cy+curR < w.t-w.max {
			continue
		}
		a := max(0, int((cx-curR-w.l)/col))
		b := min(len(w.snow)-1, int((cx+curR-w.l)/col))
		for i := a; i <= b; i++ {
			if !w.vis[i] || w.snow[i] <= 0 {
				continue
			}
			dx := w.colX(i) - cx
			if dx*dx >= curR*curR {
				continue
			}
			bottom := cy + float32(math.Sqrt(float64(curR*curR-dx*dx)))
			nd := max(0, w.t-bottom)
			if ex := w.snow[i] - nd; ex > 0.05 {
				w.snow[i] = nd
				j := b + 1
				if dx < 0 {
					j = a - 1
				}
				if j >= 0 && j < len(w.snow) && w.vis[j] {
					w.snow[j] = min(w.snow[j]+ex, w.max)
				}
			}
		}
	}
}

// ---------- сугробы: сосульки, таяние, капель, лавины, метель ----------

func (g *game) updateLedges() {
	warmW := g.wins[g.fg] // активное окно «тёплое»: снег на нём подтаивает
	idle := g.idle > 60   // компьютер давно не трогали — начинается капель
	sec := g.tick%tps == 0
	for _, w := range g.order {
		warm := w == warmW && !w.big
		for i := range w.snow {
			if !w.vis[i] {
				continue
			}
			if warm {
				w.snow[i] = max(0, w.snow[i]-0.012)
				w.ice[i] = max(0, w.ice[i]-0.02)
			} else if !w.big && w.snow[i] > 5 && w.ice[i] < iceLen(i) {
				w.ice[i] += 0.03
			}
			if l := w.ice[i]; l > 4 && ((warm && rand.Float32() < 0.01) || (idle && rand.Float32() < 0.0015)) {
				g.spawn(bit{x: w.colX(i), y: w.t + l, s: 2, kind: kDrop, c: cDrop})
			}
		}
		if sec {
			g.avalanche(w)
		}
	}
	g.erode()
}

// Переросший у края сугроб съезжает пластом.
func (g *game) avalanche(w *ledge) {
	const k = 10
	n := len(w.snow)
	if n < 3*k {
		return
	}
	for side := 0; side < 2; side++ {
		idx := func(j int) int {
			if side == 1 {
				return n - 1 - j
			}
			return j
		}
		sum, ok := float32(0), true
		for j := 0; j < k; j++ {
			if !w.vis[idx(j)] {
				ok = false
				break
			}
			sum += w.snow[idx(j)]
		}
		if !ok || sum/k < w.max*0.6 || rand.Float32() > 0.3 {
			continue
		}
		dir := float32(-1)
		if side == 1 {
			dir = 1
		}
		var total float32
		for j := 0; j < k+6; j++ {
			i := idx(j)
			if !w.vis[i] {
				continue
			}
			a := w.snow[i] * 0.85 * (1 - float32(j)/(k+6))
			w.snow[i] -= a
			total += a
			for m := 0; m < int(a/2)+1; m++ {
				g.spawn(bit{x: w.colX(i) + rnd(2), y: w.t - w.snow[i] - rand.Float32()*a,
					vx: dir * (1.5 + rand.Float32()*1.5), vy: -rand.Float32() * 0.5,
					s: 2 + rand.Float32()*2, kind: kSnow, c: cSnow, nl: 20})
			}
		}
		play(sndCrunch, float64(min(total/40, 1))*0.4)
	}
}

// Сильный ветер сдувает верхушки сугробов — получается позёмка.
func (g *game) erode() {
	a := absf(g.wind)
	if a < 2.2 || len(g.order) == 0 {
		return
	}
	for k := int((a-2.2)*4) + 1; k > 0; k-- {
		w := g.order[rand.Intn(len(g.order))]
		i := rand.Intn(len(w.snow))
		if !w.vis[i] || w.snow[i] < 1 {
			continue
		}
		w.snow[i] -= 0.6
		g.spawn(bit{x: w.colX(i), y: w.t - w.snow[i] - 1, vx: g.wind * 1.3, vy: -0.5 - rand.Float32(),
			s: 1.5, kind: kSnow, c: cSnow, nl: 8})
	}
}

// ---------- снеговики ----------

func (m *snowman) col() int {
	return min(max(int((m.fx-m.w.l)/col), 0), len(m.w.snow)-1)
}

func (m *snowman) parts() (x float32, ys, rs [3]float32) {
	x = m.fx
	by := m.w.t - m.w.snow[m.col()]*0.6
	if m.running {
		by -= float32(math.Abs(math.Sin(float64(m.hop)))) * 6
	}
	k := min(m.grow, 1)
	rs = [3]float32{9 * k, 6.5 * k, 4.5 * k}
	ys[0] = by - rs[0]
	ys[1] = ys[0] - (rs[0]+rs[1])*0.8
	ys[2] = ys[1] - (rs[1]+rs[2])*0.8
	return
}

func (g *game) updateSnowmen(x0, y0, x1, y1 float32) {
	fast := hypot(g.vcx, g.vcy) > 3
	n := 0
	for _, m := range g.snowmen {
		m.grow += 1.0 / (tps * 1.5)
		if m.grow >= 1 {
			m.age += 1.0 / tps
		}
		if m.running { // перебежка вприпрыжку
			d := m.tx - m.fx
			step := min(absf(d), 2)
			if d < 0 {
				step = -step
			}
			m.fx += step
			m.hop += 0.35
			if absf(m.tx-m.fx) < 0.5 || !m.w.vis[m.col()] {
				m.running, m.hop = false, 0
			}
		}
		hit := m.w.dead
		if m.dead {
			continue
		}
		if !hit && fast {
			x, ys, rs := m.parts()
			for k := 0; k < 3; k++ {
				if _, _, d := nearest(x, ys[k], x0, y0, x1, y1); d < rs[k]+curR*0.5 {
					hit = true
				}
			}
		}
		if hit {
			g.breakSnowman(m)
			continue
		}
		g.snowmen[n] = m
		n++
	}
	g.snowmen = g.snowmen[:n]
	if g.tick%tps == 0 && n < 3 {
		g.buildSnowman()
	}
}

// Где на панели задач или внизу экрана намело много снега — лепится снеговик.
func (g *game) buildSnowman() {
	for _, w := range g.order {
		if !w.big || w.dead {
			continue
		}
		has := false
		for _, m := range g.snowmen {
			has = has || m.w == w
		}
		if has {
			continue
		}
		for c := 5; c+5 < len(w.snow); c += 3 {
			sum, ok := float32(0), true
			for i := c - 5; i <= c+5; i++ {
				if !w.vis[i] {
					ok = false
					break
				}
				sum += w.snow[i]
			}
			if ok && sum/11 >= w.max*0.7 && rand.Float32() < 0.2 {
				for i := c - 5; i <= c+5; i++ {
					w.snow[i] *= 0.5
				}
				g.snowmen = append(g.snowmen, &snowman{w: w, fx: w.colX(c), hp: 5})
				return
			}
		}
	}
}

// Промах — снеговик перебегает на другое место той же кромки.
func (g *game) snowmanFlee(m *snowman) {
	if m.running || m.dead {
		return
	}
	w := m.w
	for try := 0; try < 10; try++ {
		d := 110 + rand.Float32()*190
		if rand.Intn(2) == 0 {
			d = -d
		}
		tx := m.fx + d
		j := int((tx - w.l) / col)
		if j < 3 || j >= len(w.vis)-3 {
			continue
		}
		free := true
		for i := min(j, m.col()); i <= max(j, m.col()); i++ {
			free = free && w.vis[i]
		}
		if free {
			m.tx, m.running = tx, true
			play(sndCrunch, 0.3)
			return
		}
	}
}

func (g *game) breakSnowman(m *snowman) {
	m.dead = true
	x, ys, rs := m.parts()
	for k := 0; k < 3; k++ {
		for j := 0; j < int(rs[k]*2)+2; j++ {
			g.spawn(bit{x: x + rnd(rs[k]), y: ys[k] + rnd(rs[k]), vx: g.vcx*0.6 + rnd(2), vy: g.vcy*0.4 - rand.Float32()*3,
				s: 2 + rand.Float32()*2, kind: kSnow, c: cSnow, nl: 6})
		}
	}
	for j := 0; j < 4; j++ {
		g.spawn(bit{x: x, y: ys[2], vx: g.vcx*0.5 + rnd(2), vy: -rand.Float32() * 3, s: 1.5, kind: kIce, c: cCoal})
	}
	g.spawn(bit{x: x, y: ys[2], vx: g.vcx*0.5 + rnd(2), vy: -2, s: 2.5, kind: kIce, c: cCarrot})
	play(sndCrunch, 0.8)
}

// ---------- салют ----------

func (g *game) newYear(now time.Time) {
	if now.Month() == time.January && now.Day() == 1 && now.Hour() == 0 && now.Minute() < 3 {
		if !g.nyDone {
			g.nyDone = true
			g.fwUntil = now.Add(3 * time.Minute)
		}
	} else {
		g.nyDone = false
	}
}

func (g *game) updateFireworks(on bool) {
	if on {
		if g.fwNext--; g.fwNext <= 0 {
			g.fwNext = (0.3 + rand.Float32()*0.6) * tps
			hgt := g.h * (0.4 + rand.Float32()*0.35)
			g.rockets = append(g.rockets, rocket{x: g.w * (0.1 + 0.8*rand.Float32()), y: g.h, vx: rnd(0.6),
				vy: -float32(math.Sqrt(float64(2 * 0.15 * hgt))), c: palette[rand.Intn(len(palette))]})
		}
	}
	n := 0
	for _, r := range g.rockets {
		r.vy += 0.15
		r.x += r.vx
		r.y += r.vy
		g.spawn(bit{x: r.x + rnd(1), y: r.y, vx: rnd(0.3), vy: 0.5, s: 1.5, life: 0.35, kind: kSpark, c: rgba{1, 0.75, 0.4, 1}})
		if r.vy >= -0.5 {
			g.explode(r)
			continue
		}
		g.rockets[n] = r
		n++
	}
	g.rockets = g.rockets[:n]
}

// Взрыв: обычный шар или снежинка из шести лучей с веточками.
func (g *game) explode(r rocket) {
	star := rand.Intn(2) == 0
	for k := 0; k < 110; k++ {
		var a, sp float64
		if star {
			a = float64(k%6)*math.Pi/3 - math.Pi/2 + float64(rnd(0.04))
			sp = 0.5 + rand.Float64()*5.5
			if k%4 == 0 {
				a += 0.45 * float64(1-2*(k/4%2))
				sp = 2.5 + rand.Float64()*1.5
			}
		} else {
			a = rand.Float64() * 2 * math.Pi
			sp = 1.5 + rand.Float64()*4
		}
		c := r.c
		if rand.Float32() < 0.25 {
			c = cWhite
		}
		g.spawn(bit{x: r.x, y: r.y, vx: float32(math.Cos(a) * sp), vy: float32(math.Sin(a) * sp),
			s: 2, life: 0.8 + rand.Float32()*0.4, kind: kSpark, c: c})
	}
	play(sndBoom, 0.5)
}

// ---------- комья, осколки, капли, искры ----------

func (g *game) updateBits(x0, y0, x1, y1 float32) {
	n := 0
	for _, b := range g.bits {
		oy := b.y
		if b.kind == kSpark {
			b.vy += 0.05
			b.vx *= 0.97
			b.vy *= 0.97
			if b.life -= 1.0 / (tps * 1.6); b.life <= 0 {
				continue
			}
		} else {
			b.vy += gravity * min(1, b.s/3) // мелкая снежная пыль падает медленнее
			b.vx += (g.wind - b.vx) * 0.015
			b.vy *= 0.99
			g.push(&b.x, &b.y, &b.vx, &b.vy, x0, y0, x1, y1)
		}
		b.x += b.vx
		b.y += b.vy
		if b.nl > 0 {
			b.nl--
		}
		if b.kind != kSpark && b.vy > 0 && b.nl <= 0 {
			amt := float32(0)
			if b.kind == kSnow {
				amt = b.s * 0.5
			}
			if g.land(b.x, oy, b.y, amt) {
				continue
			}
		}
		if b.y > g.h+10 || b.y < -400 || b.x < -30 || b.x > g.w+30 {
			continue
		}
		g.bits[n] = b
		n++
	}
	g.bits = g.bits[:n]
}
