package main

// Пасхалка: чиби-Klavdia с базукой.
// Если снеговик простоял 15 секунд, рядом на парашюте спускается Klavdia.
// Щелчок по нему (или пункт «Klavdia с базукой» в меню) — игровой режим:
//
//	← →        ходить (в воздухе — чуть подруливать; на тросе — раскачиваться)
//	↑ ↓        прицел (на тросе — укоротить / удлинить трос)
//	Enter      прыжок вперёд / спрыгнуть с парашюта
//	Backspace  сальто назад, выше обычного прыжка
//	1 / 2 / 3  дробовик / базука / кошка с тросом
//	пробел     дробовик — выстрел; базука — держать для силы (до 1,5 с), отпустить;
//	           кошка — бросить, на тросе — отцепиться
//	Esc        выйти
//
// Патроны бесконечны. Промах — снеговик перебегает на другое место.

import (
	"math"
	"math/rand"
	"runtime"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	wormWait  = 15 // сколько секунд должен простоять снеговик
	wormLeave = 30 // через сколько секунд без снеговиков Klavdia улетает
	vox       = 2  // размер вокселя, px

	wShotgun = 1
	wBazooka = 2
	wRope    = 3

	walkV       = 1.4
	jumpVX      = 3.2 // прыжок вперёд: ~70 px вверх
	jumpVY      = -6.5
	flipVX      = -1.6 // сальто назад: ~95 px вверх
	flipVY      = -7.5
	airControl  = 0.06
	maxAirVX    = 3.5
	stepUp      = 6   // на сколько px можно шагнуть вверх
	maxCharge   = 1.5 // базука: секунды зарядки
	missileV    = 20  // базука: макс. скорость ракеты, px/тик
	missileGrav = 0.25
	blastR      = 24
	pellets     = 7 // дробовик
	spread      = 0.09
	shotRange   = 320
	shotCool    = 0.7 // перезарядка, с
	hookV       = 24  // кошка: скорость, px/тик
	hookGrav    = 0.15
	ropeMax     = 380
	ropeMin     = 15
	ropeReel    = 2.5 // скорость намотки, px/тик
	swingF      = 0.13
)

type worm struct {
	avatar                               *characterModel
	classic                              bool    // original voxel worm instead of Klavdia
	x, y, vx, vy                         float32 // y — ноги; на тросе x,y — рука
	face, aim                            float32 // aim — от горизонта, рад, + вверх
	charge                               float32
	charging                             bool
	ground                               bool
	chute                                bool
	walkPh                               float32
	walking                              bool
	walkDir                              float32
	rot, spin                            float32 // поворот спрайта: сальто и трос
	cool                                 float32
	weapon                               int
	rope                                 bool
	ax, ay                               float32 // точка зацепа
	ropeL                                float32
	hk                                   *hook
	idle                                 float32
	unfocused                            float32
	focusTarget                          uintptr
	landing, runGrace                    int
	speechClock, nextSpeech, speechUntil float32
	speech                               string
	lastSpeech                           int
	idleControlTicks, adultTicks         int
	adultProgress                        float32
}

type hook struct{ x, y, vx, vy, dist float32 }
type missile struct{ x, y, vx, vy float32 }

var (
	cBazooka = rgba{0.3, 0.38, 0.2, 1}
	cSteel   = rgba{0.35, 0.37, 0.4, 1}
	cStock   = rgba{0.45, 0.28, 0.12, 1}
	cChute   = rgba{0.9, 0.25, 0.25, 1}
	cRope    = rgba{0.85, 0.8, 0.65, 1}
	cPanel   = rgba{0, 0, 0, 0.55}
)

// ---------- мир для червяка ----------

// Ближайшая поверхность снега/кромки под точкой (x, y) — не выше y.
func (g *game) surfaceBelow(x, y float32) (float32, bool) {
	best, ok := float32(0), false
	for _, w := range g.order {
		if x < w.l || x >= w.l+w.w {
			continue
		}
		j := int((x - w.l) / col)
		if j >= len(w.vis) || !w.vis[j] {
			continue
		}
		if s := w.t - w.snow[j]; s >= y && (!ok || s < best) {
			best, ok = s, true
		}
	}
	return best, ok
}

// Пересекает ли отрезок видимый край окна или поверхность снега. Возвращает точку.
func (g *game) edgeHit(px, py, x, y float32) (float32, float32, bool) {
	steps := int(hypot(x-px, y-py)/3) + 1
	in := func(i int, x, y float32) bool {
		a := g.above[i]
		return x >= a[0] && x < a[2] && y >= a[1] && y < a[3]
	}
	for k := 1; k <= steps; k++ {
		f := float32(k) / float32(steps)
		ax, ay := px+(x-px)*(f-1/float32(steps)), py+(y-py)*(f-1/float32(steps))
		bx, by := px+(x-px)*f, py+(y-py)*f
		for i := range g.above {
			if in(i, ax, ay) == in(i, bx, by) {
				continue
			}
			hidden := false // край закрыт окном выше
			for j := 0; j < i && !hidden; j++ {
				hidden = in(j, bx, by)
			}
			if !hidden {
				return bx, by, true
			}
		}
		if s, ok := g.surfaceBelow(bx, ay); ok && by >= s && s >= ay {
			return bx, s, true
		}
	}
	return 0, 0, false
}

// ---------- появление и режим игры ----------

func (g *game) spawnWorm(nearX float32) {
	side := float32(1)
	if rand.Intn(2) == 0 {
		side = -1
	}
	d := 80 + rand.Float32()*80
	avatar := g.selectedAvatar
	if avatar == nil { // ещё не выбирали в этой сессии — берём из settings.json
		avatar = avatarByName(cfg.Load().Avatar)
	}
	if avatar == nil {
		avatar = &klavdiaModel
	}
	margin := min(g.w/2, max(20, avatar.margin))
	x := min(max(nearX+side*d, margin), g.w-margin)
	if absf(x-nearX) < 60 { // у края экрана — на другую сторону
		x = min(max(nearX-side*d, margin), g.w-margin)
	}
	face := float32(1)
	if nearX < x {
		face = -1 // смотрит на снеговика
	}
	g.wm = &worm{x: x, y: -30, face: face, aim: 0.5, chute: true, weapon: wBazooka, classic: avatar == &classicModel, avatar: avatar}
}

func (g *game) setPlaying(on bool) {
	if g.playing == on && !on {
		return
	}
	g.playing = on
	// The game uses keyboard controls. Mouse clicks must always reach the tray
	// and other applications, even while the overlay owns keyboard focus.
	ebiten.SetWindowMousePassthrough(true)
	focusOverlay(on)
	if wm := g.wm; wm != nil {
		wm.charging, wm.charge, wm.unfocused = false, 0, 0
		wm.focusTarget = foreground()
		if on {
			wm.idleControlTicks = 0
		}
	}
}

func (g *game) hand(wm *worm) (float32, float32) {
	if wm.rope {
		return wm.x, wm.y
	}
	return wm.x + wm.face*wm.handOffset(), wm.y - wm.handHeight()
}

func (g *game) aimDir(wm *worm, a float32) (float32, float32) {
	return float32(math.Cos(float64(a))) * wm.face, -float32(math.Sin(float64(a)))
}

func (g *game) updateWorm() {
	if request := characterReq.Swap(nil); request != nil {
		g.selectedAvatar = request
		if g.wm == nil {
			g.spawnWorm(g.cx)
		} else if g.wm.model() != request {
			// Convert rope coordinates before changing the body dimensions.
			g.releaseRope(g.wm)
			g.wm.classic, g.wm.avatar = request == &classicModel, request
			g.wm.speech, g.wm.nextSpeech, g.wm.lastSpeech = "", 0, -1
			g.wm.walkPh, g.wm.runGrace, g.wm.landing = 0, 0, 0
			g.wm.idleControlTicks, g.wm.adultTicks, g.wm.adultProgress = 0, 0, 0
			g.wm.hk = nil
			g.wm.charging, g.wm.charge = false, 0
		}
		g.setPlaying(true)
	}
	if g.wm == nil {
		for _, m := range g.snowmen {
			if m.age > wormWait {
				g.spawnWorm(m.fx)
				break
			}
		}
		return
	}
	wm := g.wm

	if wm.model().adultDraw == nil && len(g.snowmen) == 0 && !g.playing {
		if wm.idle += 1.0 / tps; wm.idle > wormLeave {
			g.wm = nil
			return
		}
	} else {
		wm.idle = 0
	}

	down := mouseDown() // щелчок по Klavdia — начать игру
	if down && !g.prevDown && (!g.playing || !ebiten.IsFocused() || wm.adultProgress > 0) &&
		absf(g.cx-wm.x) < wm.visualHeight()*.38+7 && g.cy > wm.y-wm.visualHeight() && g.cy < wm.y+4 {
		g.setPlaying(true)
	}
	g.prevDown = down

	startX := wm.x
	wm.walking = false
	wm.landing = max(0, wm.landing-1)
	wm.runGrace = max(0, wm.runGrace-1)
	wm.cool = max(0, wm.cool-1.0/tps)
	wm.idleControlTicks++
	if g.playing {
		if ebiten.IsFocused() {
			wm.unfocused = 0
			wm.focusTarget = 0
			g.wormInput(wm)
		} else {
			wm.charging, wm.charge = false, 0
			wm.unfocused += 1.0 / tps
			// Retry a delayed initial activation only while the same window owns focus.
			if wm.focusTarget != 0 && foreground() == wm.focusTarget && wm.unfocused < 1.5 && g.tick%9 == 0 {
				focusOverlay(true)
			}
		}
	}
	g.wormPhysics(wm)
	g.updateHook(wm)
	distance := wm.x - startX
	if !wm.classic && !wm.rope && wm.spin == 0 && absf(distance) > .08 {
		wm.face = 1
		if distance < 0 {
			wm.face = -1
		}
	}
	if wm.walking && wm.classic {
		wm.walkPh += .5
	}
	if wm.isRunning() && absf(distance) > .01 {
		wm.walkPh = float32(math.Mod(float64(wm.walkPh)+float64(absf(distance))/float64(wm.model().stride)*2*math.Pi, 2*math.Pi))
	}
	g.updateCharacterSpeech(wm)
	wm.updateIdleForm()
	g.updateMissiles()

	if c := g.cat; c.present() && absf(c.x-wm.x) < 18 && absf(c.y-wm.y) < 20 && (wm.walking || !wm.ground) {
		g.disturbCat(wm.x) // червяк налетел на кота
	}
}

// ---------- управление ----------

func (g *game) wormInput(wm *worm) {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.setPlaying(false)
		return
	}
	for _, key := range [...]ebiten.Key{ebiten.KeyArrowLeft, ebiten.KeyArrowRight, ebiten.KeyArrowUp, ebiten.KeyArrowDown, ebiten.KeyEnter, ebiten.KeyBackspace, ebiten.KeySpace, ebiten.KeyDigit1, ebiten.KeyDigit2, ebiten.KeyDigit3} {
		if ebiten.IsKeyPressed(key) {
			wm.idleControlTicks = 0
			break
		}
	}
	for k, w := range map[ebiten.Key]int{ebiten.KeyDigit1: wShotgun, ebiten.KeyDigit2: wBazooka, ebiten.KeyDigit3: wRope} {
		if inpututil.IsKeyJustPressed(k) && wm.weapon != w {
			wm.weapon, wm.charging, wm.charge = w, false, 0
			wm.hk = nil
			play(sndTinkle, 0.2)
		}
	}
	dir := float32(0)
	if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
		dir--
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		dir++
	}
	up, down := ebiten.IsKeyPressed(ebiten.KeyArrowUp), ebiten.IsKeyPressed(ebiten.KeyArrowDown)
	space := inpututil.IsKeyJustPressed(ebiten.KeySpace)

	if wm.rope {
		if up {
			wm.ropeL = max(wm.ropeL-ropeReel, ropeMin)
		}
		if down {
			wm.ropeL = min(wm.ropeL+ropeReel, ropeMax)
		}
		if dir != 0 { // раскачка: толчок по касательной к дуге
			wm.face = dir
			rx, ry := wm.x-wm.ax, wm.y-wm.ay
			if d := hypot(rx, ry); d > 1 {
				tx, ty := -ry/d, rx/d
				if tx*dir < 0 {
					tx, ty = -tx, -ty
				}
				wm.vx += tx * swingF
				wm.vy += ty * swingF
			}
		}
		if space {
			g.releaseRope(wm)
		}
		return
	}

	if dir != 0 {
		wm.face = dir
	}
	if wm.chute {
		wm.vx += (dir*3.4 - wm.vx) * .22
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			wm.chute, wm.vy, wm.runGrace = false, 2.8, 0
			wm.vx += wm.face * 1.6
		}
	} else if wm.ground {
		if dir != 0 && !wm.charging {
			previousX := wm.x
			margin := min(g.w/2, wm.horizontalMargin())
			wm.x = min(max(wm.x+dir*wm.moveSpeed(), margin), g.w-margin)
			wm.walking, wm.walkDir = wm.x != previousX, dir
			if wm.walking {
				wm.runGrace = 4
			}
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			wm.vx, wm.vy, wm.ground = wm.face*jumpVX, jumpVY, false
			wm.walking, wm.runGrace = false, 0
			play(sndSweep, 0.25)
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
			wm.vx, wm.vy, wm.ground = wm.face*flipVX, flipVY, false
			wm.walking, wm.runGrace = false, 0
			// полный оборот назад за время полёта
			wm.spin = -wm.face * 2 * math.Pi / (2 * -flipVY / gravity)
			play(sndSweep, 0.3)
		}
	} else if !wm.chute && dir != 0 {
		wm.vx = min(max(wm.vx+dir*airControl, -maxAirVX), maxAirVX)
	}
	if up {
		wm.aim = min(wm.aim+0.035, 1.45)
	}
	if down {
		wm.aim = max(wm.aim-0.035, -0.9)
	}

	switch wm.weapon {
	case wShotgun:
		if space && wm.cool <= 0 {
			g.fireShotgun(wm)
		}
	case wBazooka:
		if ebiten.IsKeyPressed(ebiten.KeySpace) && len(g.missiles) < 3 {
			wm.charging = true
			wm.charge = min(wm.charge+1.0/tps, maxCharge)
		}
		if wm.charging && !ebiten.IsKeyPressed(ebiten.KeySpace) {
			dx, dy := g.aimDir(wm, wm.aim)
			sp := 4 + (missileV-4)*wm.charge/maxCharge
			hx, hy := g.hand(wm)
			g.missiles = append(g.missiles, missile{hx + dx*wm.muzzleLength(), hy + dy*wm.muzzleLength(), dx*sp + wm.vx, dy*sp + wm.vy})
			wm.say(wm.model().fireLine)
			wm.charging, wm.charge = false, 0
			play(sndSweep, 0.5)
		}
	case wRope:
		if space && wm.hk == nil {
			dx, dy := g.aimDir(wm, wm.aim)
			hx, hy := g.hand(wm)
			wm.hk = &hook{hx, hy, dx * hookV, dy * hookV, 0}
			play(sndSweep, 0.3)
		}
	}
}

// ---------- физика ----------

func (g *game) wormPhysics(wm *worm) {
	switch {
	case wm.rope:
		g.ropePhysics(wm)
		return
	case wm.ground:
		if s, ok := g.surfaceBelow(wm.x, wm.y-stepUp); ok && s <= wm.y+2.5 {
			wm.y, wm.vx, wm.vy = s, 0, 0
			return
		}
		wm.ground = false // сошёл с края
		if wm.walking {
			wm.vx = wm.walkDir * wm.moveSpeed()
		}
	}
	py := wm.y
	if wm.chute {
		wm.vx *= .96
		wm.vy += (2.65 - wm.vy) * .18
	} else {
		wm.vy = min(wm.vy+gravity, 14)
		wm.vx *= 0.995
	}
	wm.x += wm.vx
	wm.y += wm.vy
	margin := min(g.w/2, wm.horizontalMargin())
	if wm.x < margin || wm.x > g.w-margin {
		wm.x, wm.vx = min(max(wm.x, margin), g.w-margin), 0
	}
	if wm.spin != 0 {
		wm.rot += wm.spin
	} else {
		wm.rot *= 0.85 // после троса выпрямляется
	}
	if wm.vy > 0 {
		if s, ok := g.surfaceBelow(wm.x, py-stepUp); ok && wm.y >= s {
			wm.y, wm.vx, wm.vy = s, 0, 0
			wm.ground, wm.chute = true, false
			wm.landing = 5
			wm.rot, wm.spin = 0, 0
		}
	}
	if wm.y > g.h+40 { // выпал за экран — обратно на землю
		wm.y, wm.vx, wm.vy, wm.ground, wm.chute = g.h, 0, 0, true, false
	}
}

// Маятник на нерастяжимом тросе: свободный полёт, затем точку возвращают
// на окружность и гасят радиальную скорость (трос не пружинит).
func (g *game) ropePhysics(wm *worm) {
	if g.tick%10 == 0 && !g.anchorValid(wm.ax, wm.ay) { // окно с зацепом закрыли или сдвинули
		g.releaseRope(wm)
		return
	}
	py := wm.y
	wm.vy += gravity
	wm.vx *= 0.998
	wm.vy *= 0.998
	wm.x += wm.vx
	wm.y += wm.vy
	dx, dy := wm.x-wm.ax, wm.y-wm.ay
	if d := hypot(dx, dy); d > wm.ropeL {
		nx, ny := dx/d, dy/d
		wm.x, wm.y = wm.ax+nx*wm.ropeL, wm.ay+ny*wm.ropeL
		if vr := wm.vx*nx + wm.vy*ny; vr > 0 {
			wm.vx -= vr * nx
			wm.vy -= vr * ny
		}
	}
	ux, uy := wm.ax-wm.x, wm.ay-wm.y // «вверх» для червяка — вдоль троса
	if d := hypot(ux, uy); d > 0.1 {
		ux, uy = ux/d, uy/d
		wm.rot = float32(math.Atan2(float64(ux), float64(-uy)))
	}
	if wm.vy > 0 { // ноги коснулись поверхности — встал
		fy := wm.y - uy*wm.handHeight()
		if s, ok := g.surfaceBelow(wm.x-ux*wm.handHeight(), py-uy*wm.handHeight()-stepUp); ok && fy >= s {
			g.releaseRope(wm)
			wm.y, wm.vx, wm.vy, wm.ground, wm.rot = s, 0, 0, true, 0
		}
	}
}

func (g *game) releaseRope(wm *worm) {
	if !wm.rope {
		return
	}
	ux, uy := wm.ax-wm.x, wm.ay-wm.y
	if d := hypot(ux, uy); d > 0.1 {
		ux, uy = ux/d, uy/d
	} else {
		ux, uy = 0, -1
	}
	wm.x, wm.y = wm.x-ux*wm.handHeight(), wm.y-uy*wm.handHeight() // из руки — в ноги
	wm.rope, wm.spin = false, 0
}

func (g *game) anchorValid(x, y float32) bool {
	for _, a := range g.above {
		if x >= a[0]-4 && x <= a[2]+4 && y >= a[1]-4 && y <= a[3]+4 &&
			(absf(x-a[0]) < 4 || absf(x-a[2]) < 4 || absf(y-a[1]) < 4 || absf(y-a[3]) < 4) {
			return true
		}
	}
	s, ok := g.surfaceBelow(x, y-4)
	return ok && s-y < 4
}

func (g *game) updateHook(wm *worm) {
	h := wm.hk
	if h == nil {
		return
	}
	px, py := h.x, h.y
	h.vy += hookGrav
	h.x += h.vx
	h.y += h.vy
	h.dist += hypot(h.vx, h.vy)
	if g.catHit(h.x, h.y, 6) {
		g.disturbCat(h.x)
	}
	if x, y, ok := g.edgeHit(px, py, h.x, h.y); ok {
		wm.hk = nil
		hx, hy := g.hand(wm)
		wm.rope, wm.ground, wm.chute = true, false, false
		wm.ax, wm.ay = x, y
		wm.x, wm.y = hx, hy // дальше x,y — рука
		wm.ropeL = min(max(hypot(hx-x, hy-y), ropeMin), ropeMax)
		play(sndTinkle, 0.35)
		return
	}
	if h.dist > ropeMax || h.x < -20 || h.x > g.w+20 || h.y > g.h+20 {
		wm.hk = nil // не долетела
	}
}

// ---------- оружие ----------

func (g *game) fireShotgun(wm *worm) {
	hx, hy := g.hand(wm)
	hit := false
	for k := 0; k < pellets; k++ {
		dx, dy := g.aimDir(wm, wm.aim+rnd(spread))
		hit = g.pellet(hx+dx*14*wm.weaponScale(), hy+dy*14*wm.weaponScale(), dx, dy) || hit
	}
	dx, dy := g.aimDir(wm, wm.aim)
	for k := 0; k < 12; k++ { // вспышка
		g.spawn(bit{x: hx + dx*15, y: hy + dy*15, vx: dx*(2+rand.Float32()*3) + rnd(1), vy: dy*(2+rand.Float32()*3) + rnd(1),
			s: 2, life: 0.25, kind: kSpark, c: rgba{1, 0.8, 0.3, 1}})
	}
	play(sndShot, 0.7)
	wm.cool = shotCool
	if wm.ground { // отдача
		wm.x = min(max(wm.x-wm.face*2, 6), g.w-6)
	} else {
		wm.vx -= wm.face * 1.2
	}
	if !hit {
		g.missedSnowman(hx, hy)
	}
}

// Дробинка летит по прямой. true — попала в снеговика.
func (g *game) pellet(x0, y0, dx, dy float32) bool {
	for d := float32(0); d < shotRange; d += 3 {
		x, y := x0+dx*d, y0+dy*d
		if x < 0 || x >= g.w || y < -50 || y >= g.h {
			return false
		}
		if g.catHit(x, y, 3) {
			g.disturbCat(x0) // кот успевает отскочить
		}
		for _, m := range g.snowmen {
			if m.dead {
				continue
			}
			mx, ys, rs := m.parts()
			for k := 0; k < 3; k++ {
				if hypot(x-mx, y-ys[k]) < rs[k] {
					g.puff(x, y, 5, kSnow)
					if m.hp--; m.hp <= 0 {
						g.breakSnowman(m)
					}
					return true
				}
			}
		}
		for _, w := range g.order {
			if x < w.l || x >= w.l+w.w {
				continue
			}
			j := int((x - w.l) / col)
			if j >= len(w.vis) || !w.vis[j] {
				continue
			}
			if l := w.ice[j]; l > 1 && y >= w.t && y <= w.t+l {
				w.ice[j] = 0
				g.puff(x, y, 4, kIce)
				play(sndTinkle, 0.4)
				return false
			}
			if s := w.t - w.snow[j]; y >= s && y <= w.t+1 && s < w.t {
				for i := max(0, j-1); i <= min(len(w.snow)-1, j+1); i++ {
					w.snow[i] = max(0, w.snow[i]-2)
				}
				g.puff(x, s, 4, kSnow)
				return false
			}
		}
	}
	return false
}

func (g *game) puff(x, y float32, n int, kind uint8) {
	c := cSnow
	if kind == kIce {
		c = cIce
	}
	for k := 0; k < n; k++ {
		g.spawn(bit{x: x, y: y, vx: rnd(2), vy: -1 - rand.Float32()*2.5, s: 1.5 + rand.Float32(), kind: kind, c: c, nl: 6})
	}
}

// Промах: ближайший снеговик перебегает.
func (g *game) missedSnowman(x, y float32) {
	var best *snowman
	bd := float32(1e9)
	for _, m := range g.snowmen {
		if d := absf(m.fx - x); !m.dead && d < bd {
			best, bd = m, d
		}
	}
	if best != nil {
		g.snowmanFlee(best)
	}
}

func (g *game) updateMissiles() {
	n := 0
	for _, m := range g.missiles {
		px, py := m.x, m.y
		m.vy += missileGrav
		m.vx += g.wind * 0.02 // ветер сносит ракету
		m.x += m.vx
		m.y += m.vy
		if v := hypot(m.vx, m.vy); v > 0.01 {
			g.addRocketSmoke(px-m.vx/v*23, py-m.vy/v*23)
		}
		if g.catHit(m.x, m.y, 14) {
			g.disturbCat(px) // кот уворачивается
		}
		if g.missileHit(px, py, m.x, m.y) {
			continue
		}
		if m.x < -50 || m.x > g.w+50 || m.y > g.h+50 {
			g.missedSnowman(m.x, m.y)
			continue
		}
		g.missiles[n] = m
		n++
	}
	g.missiles = g.missiles[:n]
}

// Попадание: снеговик, сосулька или поверхность. true — ракета взорвалась.
func (g *game) missileHit(px, py, x, y float32) bool {
	for _, m := range g.snowmen {
		if m.dead {
			continue
		}
		mx, ys, rs := m.parts()
		for k := 0; k < 3; k++ {
			if _, _, d := nearest(mx, ys[k], px, py, x, y); d < rs[k] {
				g.explodeAt(x, y)
				return true
			}
		}
	}
	for _, w := range g.order {
		if x < w.l || x >= w.l+w.w {
			continue
		}
		j := int((x - w.l) / col)
		if j >= len(w.vis) || !w.vis[j] {
			continue
		}
		if l := w.ice[j]; l > 1 && y >= w.t && y <= w.t+l {
			if !g.explodeAt(x, y) {
				g.missedSnowman(x, y)
			}
			return true
		}
		if s := w.t - w.snow[j]; py <= s && y >= s {
			if !g.explodeAt(x, s) {
				g.missedSnowman(x, s)
			}
			return true
		}
	}
	return false
}

// Взрыв: воронка в снегу, сломанные сосульки и снеговики, ударная волна, огонь.
// true — задет снеговик.
func (g *game) explodeAt(x, y float32) bool {
	g.addBlast(x, y)
	const R = blastR
	for _, w := range g.order {
		if x+R < w.l || x-R > w.l+w.w {
			continue
		}
		a := max(0, int((x-R-w.l)/col))
		b := min(len(w.snow)-1, int((x+R-w.l)/col))
		for i := a; i <= b; i++ {
			if !w.vis[i] {
				continue
			}
			dx := w.colX(i) - x
			if dx*dx >= R*R {
				continue
			}
			h := float32(math.Sqrt(float64(R*R - dx*dx)))
			if top := w.t - w.snow[i]; y+h > top && y-h < w.t {
				if nd := max(0, w.t-(y+h)); nd < w.snow[i] {
					removed := w.snow[i] - nd
					w.snow[i] = nd
					for k := 0; k < int(removed/3)+1; k++ {
						g.spawn(bit{x: w.colX(i), y: w.t - nd - 1, vx: dx*0.2 + rnd(1.5), vy: -2 - rand.Float32()*4,
							s: 1.5 + rand.Float32()*2, kind: kSnow, c: cSnow, nl: 6})
					}
				}
			}
			if l := w.ice[i]; l > 1 && y-h < w.t+l && y+h > w.t {
				w.ice[i] = 0
				for k := 0; k < int(l/5)+1; k++ {
					g.spawn(bit{x: w.colX(i), y: w.t + rand.Float32()*l, vx: dx*0.15 + rnd(2), vy: -rand.Float32() * 3,
						s: 1.5 + rand.Float32()*1.5, kind: kIce, c: cIce})
				}
			}
		}
	}
	hit := false
	for _, m := range g.snowmen {
		if m.dead {
			continue
		}
		mx, ys, rs := m.parts()
		for k := 0; k < 3; k++ {
			if !m.dead && hypot(mx-x, ys[k]-y) < rs[k]+R*0.6 {
				g.breakSnowman(m)
				hit = true
			}
		}
	}
	if c := g.cat; c.present() && hypot(c.x-x, c.y-12-y) < R*3 {
		g.disturbCat(x)
	}

	wave := func(px, py float32, vx, vy *float32) { // ударная волна
		dx, dy := px-x, py-y
		if d := hypot(dx, dy); d < R*3 && d > 0.1 {
			k := 7 * (1 - d/(R*3))
			*vx += dx / d * k
			*vy += dy / d * k
		}
	}
	for i := range g.fl {
		if p := &g.fl[i]; !p.off && p.layer > 0 {
			wave(p.x, p.y, &p.vx, &p.vy)
		}
	}
	for i := range g.bits {
		if b := &g.bits[i]; b.kind != kSpark {
			wave(b.x, b.y, &b.vx, &b.vy)
		}
	}
	for k := 0; k < 90; k++ {
		a := rand.Float64() * 2 * math.Pi
		sp := 2 + rand.Float64()*7
		g.spawn(bit{x: x, y: y, vx: float32(math.Cos(a) * sp), vy: float32(math.Sin(a) * sp),
			s: 2.8, life: 0.5 + rand.Float32()*0.5, kind: kSpark, c: rgba{1, 0.55 + rand.Float32()*0.4, 0.15, 1}})
	}
	play(sndBoom, 0.6)
	play(sndCrunch, 0.6)
	return hit
}

// ---------- отрисовка ----------

// Квадрат size×size с центром (cx,cy), повёрнутый на rot.
func (b *batch) rsquare(cx, cy, size, rot float32, c rgba) {
	h := size / 2
	cs, sn := float32(math.Cos(float64(rot)))*h, float32(math.Sin(float64(rot)))*h
	b.quad(cx-cs+sn, cy-sn-cs, cx+cs+sn, cy+sn-cs, cx+cs-sn, cy+sn+cs, cx-cs-sn, cy-sn+cs, c)
}

func (g *game) drawWorm() {
	b := &g.b
	for _, m := range g.missiles {
		g.drawRocket(m)
	}
	wm := g.wm
	if wm == nil {
		return
	}
	hx, hy := g.hand(wm)
	if wm.rope { // трос и кошка
		b.line(hx, hy, wm.ax, wm.ay, 1, cRope)
		b.rsquare(wm.ax, wm.ay, 3, 0.8, cSteel)
	}
	if h := wm.hk; h != nil {
		b.line(hx, hy, h.x, h.y, 1, cRope)
		b.rsquare(h.x, h.y, 3, 0.8, cSteel)
	}

	// ноги и поворот спрайта
	fx, fy := wm.x, wm.y
	rot := wm.rot
	if wm.rope {
		cs, sn := float32(math.Cos(float64(rot))), float32(math.Sin(float64(rot)))
		// Keep the drawn grip on the rope anchor as the taller body swings.
		grip := wm.height()/2 - wm.handHeight()
		fx = wm.x - wm.handOffset()*wm.face*cs + grip*sn
		fy = wm.y + wm.height()/2 - wm.handOffset()*wm.face*sn - grip*cs
	}
	bob := float32(0)
	if wm.walking && wm.classic {
		bob = -float32(math.Abs(math.Sin(float64(wm.walkPh)))) * 1.5
	}
	if wm.chute {
		g.drawParachute(fx, fy, wm.height(), wm.vx)
	}
	// точка в системе персонажа (вправо по взгляду, вверх) → экран
	cs, sn := float32(math.Cos(float64(rot))), float32(math.Sin(float64(rot)))
	pivotY := fy - wm.height()/2
	to := func(lx, ly float32) (float32, float32) {
		x, y := lx*wm.face, fy-ly+bob-pivotY
		return fx + x*cs - y*sn, pivotY + x*sn + y*cs
	}
	if wm.adultProgress < 1 {
		wm.model().draw(g, wm, to)
	}
	if wm.adultProgress > 0 {
		wm.model().adultDraw(g, wm, fx, fy)
		if wm.idleControlTicks >= adultWaitTicks {
			return
		}
	}

	// оружие
	dx, dy := g.aimDir(wm, wm.aim)
	if !wm.rope {
		hy += bob
	}
	g.drawCharacterWeapon(wm, hx, hy, dx, dy)
	if g.playing && ebiten.IsFocused() && !wm.rope {
		d := 62 * wm.weaponScale()
		d = min(d, aimScreenDistance(hx, hy, dx, dy, g.w, g.h))
		ax, ay := hx+dx*d, hy+dy*d // прицел
		g.drawReticle(ax, ay)
	}
	if wm.charging {
		g.drawCharge(fx, fy, wm.charge/maxCharge)
	}
}

func (g *game) drawMissileFlames() {
	for _, m := range g.missiles {
		if v := hypot(m.vx, m.vy); v > 0 {
			g.b.sprite(m.x-m.vx/v*22, m.y-m.vy/v*22, 18, 0, cellDot, rgba{1, 0.55, 0.12, 0.9})
		}
	}
}

// Подсказка вверху экрана — встроенным шрифтом Ebitengine (только латиница).
func (g *game) drawWormText(s *ebiten.Image) {
	if !g.playing || g.wm == nil {
		return
	}
	name := g.wm.model().name
	lines := []string{name + " Mode:  <- -> walk   UP/DOWN aim   ENTER jump   BACKSPACE backflip   1 shotgun   2 bazooka   3 rope   ESC exit"}
	switch {
	case !ebiten.IsFocused() && g.wm.unfocused > .25:
		lines = append(lines, "Controls suspended: select the character in the tray or click the character")
	case g.wm.chute:
		lines = append(lines, "Parachute: LEFT / RIGHT steer   ENTER drop")
	case g.wm.rope:
		lines = append(lines, "Rope:  UP/DOWN shorter/longer   <- -> swing   SPACE let go")
	case g.wm.weapon == wShotgun:
		lines = append(lines, "Shotgun:  SPACE fire")
	case g.wm.weapon == wBazooka:
		lines = append(lines, "Bazooka:  hold SPACE to charge (up to 1.5 s), release to fire")
	case g.wm.weapon == wRope:
		lines = append(lines, "Rope:  SPACE throw the hook at a window edge")
	}
	top := 6
	if runtime.GOOS == "darwin" {
		top = 30 // под строкой меню
	}
	wmax := 0
	for _, l := range lines {
		wmax = max(wmax, len(l)*6)
	}
	x0 := max(0, (int(g.w)-wmax)/2)
	b := &g.b
	b.op.Blend = ebiten.BlendSourceOver
	b.quad(float32(x0-8), float32(top-4), float32(x0+wmax+8), float32(top-4),
		float32(x0+wmax+8), float32(top+len(lines)*16+2), float32(x0-8), float32(top+len(lines)*16+2), cPanel)
	b.flush()
	for i, l := range lines {
		ebitenutil.DebugPrintAt(s, l, x0, top+i*16)
	}
}
