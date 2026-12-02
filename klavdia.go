package main

import (
	_ "embed"
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

const klavdiaHeight = 160

var klavdiaModel = characterModel{
	name: "Клавдия", height: klavdiaHeight, speed: 3.2, margin: 80, stride: 58,
	gripHeight: 68, gripX: 8, actionGripX: 32, weaponScale: 2.8,
	lines:       klavdiaLines,
	adultHeight: 235, adultEdgeInset: 190,
	idleLines: adultKlavdiaLines,
	fireLine:  "Аргумент весомый. Реактивный.", blastLine: "Глубокий разбор. До самого асфальта.",
	flightGrip: func(wm *worm) float32 {
		switch {
		case wm.landing > 0:
			return 45
		case wm.vy < -4 || wm.vy > 5:
			return 68
		default:
			return 54
		}
	},
}

func init() {
	klavdiaModel.draw = (*game).drawKlavdia
	klavdiaModel.adultDraw = (*game).drawAdultKlavdia
}

//go:embed assets/characters/klavdia/klavdia-run-inbetweens.png
var klavdiaRunBetweenPNG []byte

//go:embed assets/characters/klavdia/klavdia-jump.png
var klavdiaJumpPNG []byte
var klavdiaJumpFrames [3]*ebiten.Image

//go:embed assets/characters/klavdia/klavdia-walk.png
var klavdiaPNG []byte
var klavdiaFrames [4]*ebiten.Image

//go:embed assets/characters/klavdia/klavdia-run.png
var klavdiaRunPNG []byte
var klavdiaRunFrames [6]*ebiten.Image

// All four tiles use one common crop and scale. Cropping each silhouette on its
// own would make the head and body change size between steps.
func klavdiaFrameImages() []image.Image { return splitCharacterSheet(klavdiaPNG, 2, 2) }

var (
	cKlavdiaInk  = rgba{0.23, 0.12, 0.09, 1}
	cKlavdiaGold = rgba{1, 0.72, 0.29, 1}
)

func (g *game) drawKlavdia(wm *worm, to func(float32, float32) (float32, float32)) {
	if klavdiaFrames[0] == nil {
		for i, frame := range klavdiaFrameImages() {
			klavdiaFrames[i] = ebiten.NewImageFromImage(frame)
		}
	}
	texture := klavdiaFrames[0]
	opacity := 1 - wm.adultBlend()
	offsetY := float32(0)
	if wm.isRunning() {
		if klavdiaRunFrames[0] == nil {
			for i, frame := range splitCharacterSheet(klavdiaRunPNG, 3, 1) {
				klavdiaRunFrames[i*2] = ebiten.NewImageFromImage(frame)
			}
			for i, frame := range splitCharacterSheet(klavdiaRunBetweenPNG, 3, 1) {
				klavdiaRunFrames[i*2+1] = ebiten.NewImageFromImage(frame)
			}
		}
		frame := int(float64(wm.walkPh)*float64(len(klavdiaRunFrames))/(2*math.Pi)) % len(klavdiaRunFrames)
		texture = klavdiaRunFrames[frame]
	} else if !wm.chute && !wm.rope && (!wm.ground || wm.landing > 0) {
		if klavdiaJumpFrames[0] == nil {
			for i, frame := range splitCharacterSheet(klavdiaJumpPNG, 3, 1) {
				klavdiaJumpFrames[i] = ebiten.NewImageFromImage(frame)
			}
		}
		frame := 1
		switch {
		case wm.landing > 0:
			frame = 2
		case wm.vy < -4 || wm.vy > 5:
			frame = 0
		}
		texture = klavdiaJumpFrames[frame]
		if frame == 1 {
			offsetY = -18
		}
	}
	// Flush the atlas before drawing another texture to preserve layer ordering.
	g.b.flush()
	bounds := texture.Bounds()
	k := float32(klavdiaHeight) / float32(bounds.Dy())
	width := float32(bounds.Dx()) * k
	// A subtle breathing motion keeps the painted sprite alive with feet planted.
	breath := float32(1 + math.Sin(float64(g.t)/tps*2.5)*0.003)
	if wm.walking {
		breath = 1 // the drawn walk poses already include body movement
	}
	if wm.isRunning() {
		// Smooth secondary motion between the painted key poses. Only trailing hair
		// and skirt edges flex; the face and planted boots keep their shape.
		const columns, rows = 14, 18
		vertices := make([]ebiten.Vertex, 0, (columns+1)*(rows+1))
		indices := make([]uint16, 0, columns*rows*6)
		phase := float64(wm.walkPh)
		for y := 0; y <= rows; y++ {
			for x := 0; x <= columns; x++ {
				u, v := float32(x)/columns, float32(y)/rows
				lx, ly := (u-.5)*width, (1-v)*klavdiaHeight
				hair := min(float32(1), max(float32(0), (-lx-5)/45)) * min(float32(1), max(float32(0), (ly-25)/55))
				lx += float32(math.Sin(phase*2+float64(v)*3)) * 2.2 * hair
				ly += float32(math.Sin(phase*2+float64(u)*2)) * 1.5 * hair
				px, py := to(lx, ly)
				vertices = append(vertices, ebiten.Vertex{DstX: px, DstY: py, SrcX: u * float32(bounds.Dx()), SrcY: v * float32(bounds.Dy()), ColorR: 1, ColorG: 1, ColorB: 1, ColorA: opacity})
			}
		}
		for y := 0; y < rows; y++ {
			for x := 0; x < columns; x++ {
				a := uint16(y*(columns+1) + x)
				z := a + columns + 1
				indices = append(indices, a, a+1, z, a+1, z+1, z)
			}
		}
		g.b.dst.DrawTriangles(vertices, indices, texture, &ebiten.DrawTrianglesOptions{Filter: ebiten.FilterLinear})
		return
	}
	g.drawCharacterImage(texture, klavdiaHeight, breath, offsetY, opacity, to)
}
