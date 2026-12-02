package main

import (
	_ "embed"
	"strings"
)

//go:embed assets/characters/worm/idle.txt
var wormSprite string

var wormVox = strings.Fields(wormSprite)

func (g *game) drawClassicWorm(wm *worm, to func(float32, float32) (float32, float32)) {
	b := &g.b
	for r, row := range wormVox {
		for c, ch := range row {
			if ch == '.' {
				continue
			}
			x, y := to((float32(c)-2.5)*vox, float32(len(wormVox)-r)*vox-vox/2)
			b.rsquare(x+0.6, y+0.6, vox, wm.rot, rgba{0.65, 0.32, 0.42, 1})
			clr := rgba{1, 0.6, 0.7, 1}
			if ch == 'o' {
				clr = cWhite
			}
			b.rsquare(x, y, vox-0.4, wm.rot, clr)
		}
	}
	for _, c := range []float32{2, 3} {
		x, y := to((c-2.5)*vox+0.6, float32(len(wormVox)-2)*vox-vox/2)
		b.rsquare(x, y, 1, wm.rot, cCoal)
	}
}

type characterModel struct {
	name                                        string
	height, speed, margin, stride               float32
	gripHeight, gripX, actionGripX, weaponScale float32
	draw                                        func(*game, *worm, func(float32, float32) (float32, float32))
	lines                                       []string
	fireLine, blastLine                         string
	flightGrip                                  func(*worm) float32
	adultDraw                                   func(*game, *worm, float32, float32)
	adultHeight, adultEdgeInset                 float32
	idleLines                                   []string
}

var classicModel = characterModel{
	name: "Worm", height: 18, speed: walkV, margin: 6,
	gripHeight: 11, gripX: 2, weaponScale: 1, draw: (*game).drawClassicWorm,
}

// Каталог аватаров: id попадает в settings.json, label — в меню трея.
var characterCatalog = []struct {
	ID    string
	Label string
	Model *characterModel
}{
	{"classic", "Червяк", &classicModel},
	{"klavdia", "Клавдия", &klavdiaModel},
	{"vestnitsa", "Вестница", &vestnitsaModel},
	{"kitya", "Китя", &kityaModel},
}

// avatarByName возвращает аватар по id из настроек; nil — если id неизвестен.
func avatarByName(id string) *characterModel {
	for _, c := range characterCatalog {
		if c.ID == id {
			return c.Model
		}
	}
	return nil
}

func (wm *worm) model() *characterModel {
	if wm.avatar != nil {
		return wm.avatar
	}
	if wm.classic {
		return &classicModel
	}
	return &klavdiaModel
}

func (wm *worm) height() float32           { return wm.model().height }
func (wm *worm) moveSpeed() float32        { return wm.model().speed }
func (wm *worm) horizontalMargin() float32 { return wm.model().margin }
func (wm *worm) handHeight() float32 {
	m := wm.model()
	if m.flightGrip != nil && !wm.chute && !wm.rope && !wm.isRunning() && (!wm.ground || wm.landing > 0) {
		return m.flightGrip(wm)
	}
	return m.gripHeight
}
func (wm *worm) weaponScale() float32 { return wm.model().weaponScale }
func (wm *worm) isRunning() bool {
	return wm.model().stride > 0 && !wm.chute && !wm.rope && wm.spin == 0 &&
		(wm.walking || (!wm.ground && wm.runGrace > 0)) && (wm.ground || wm.vy >= 0)
}
func (wm *worm) handOffset() float32 {
	m := wm.model()
	if m.actionGripX > 0 && (wm.isRunning() || (!wm.chute && !wm.rope && (!wm.ground || wm.landing > 0))) {
		return m.actionGripX
	}
	return m.gripX
}

func (g *game) drawCharacterWeapon(wm *worm, hx, hy, dx, dy float32) {
	b := &g.b
	s := wm.weaponScale()
	line := func(a, z, width float32, c rgba) {
		b.line(hx+dx*a*s, hy+dy*a*s, hx+dx*z*s, hy+dy*z*s, width*s, c)
	}
	switch wm.weapon {
	case wBazooka:
		if wm.classic {
			line(-5, 11, 3.2, cBazooka)
			return
		}
		line(-9, 18, 4.7, cKlavdiaInk)
		line(-8, 17, 3.6, cBazooka)
		b.line(hx-dx*8*s-dy*s, hy-dy*8*s+dx*s, hx+dx*16*s-dy*s, hy+dy*16*s+dx*s, 0.65*s, rgba{0.52, 0.59, 0.32, 1})
		for _, d := range []float32{-8, 12, 17} {
			x, y := hx+dx*d*s, hy+dy*d*s
			b.line(x-dy*2.5*s, y+dx*2.5*s, x+dy*2.5*s, y-dx*2.5*s, s, cKlavdiaGold)
		}
	case wShotgun:
		line(-4, 1, 3, cStock)
		line(1, 12, 1.8, cSteel)
	case wRope:
		if !wm.rope && wm.hk == nil {
			line(0, 6, 1, cRope)
			b.rsquare(hx+dx*7*s, hy+dy*7*s, 3*s, 0.8, cSteel)
		}
	}
}

func (wm *worm) muzzleLength() float32 {
	if wm.classic {
		return 12
	}
	return 19 * wm.weaponScale()
}
