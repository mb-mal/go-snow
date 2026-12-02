package main

import (
	"bytes"
	"image"
	"image/png"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

const spriteMeshCols, spriteMeshRows = 20, 24

var spriteMeshIndices = func() []uint16 {
	indices := make([]uint16, 0, spriteMeshCols*spriteMeshRows*6)
	for row := 0; row < spriteMeshRows; row++ {
		for col := 0; col < spriteMeshCols; col++ {
			a := uint16(row*(spriteMeshCols+1) + col)
			d := a + spriteMeshCols + 1
			indices = append(indices, a, a+1, d, a+1, d+1, d)
		}
	}
	return indices
}()

func drawWarpedCharacter(dst, texture *ebiten.Image, opacity float32, to func(float64, float64) (float32, float32)) {
	var vertices [(spriteMeshCols + 1) * (spriteMeshRows + 1)]ebiten.Vertex
	size := texture.Bounds()
	for row := 0; row <= spriteMeshRows; row++ {
		for col := 0; col <= spriteMeshCols; col++ {
			u, v := float64(col)/spriteMeshCols, float64(row)/spriteMeshRows
			x, y := to(u, v)
			vertices[row*(spriteMeshCols+1)+col] = ebiten.Vertex{
				DstX: x, DstY: y, SrcX: float32(u * float64(size.Dx())), SrcY: float32(v * float64(size.Dy())),
				ColorR: 1, ColorG: 1, ColorB: 1, ColorA: opacity,
			}
		}
	}
	dst.DrawTriangles(vertices[:], spriteMeshIndices, texture, &ebiten.DrawTrianglesOptions{Filter: ebiten.FilterLinear})
}

func splitCharacterSheet(data []byte, columns, rows int) []image.Image {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	size := image.Pt(img.Bounds().Dx()/columns, img.Bounds().Dy()/rows)
	tiles := make([]image.Image, columns*rows)
	crop := image.Rectangle{}
	for i := range tiles {
		origin := image.Pt(i%columns*size.X, i/columns*size.Y)
		for y := 0; y < size.Y; y++ {
			for x := 0; x < size.X; x++ {
				_, _, _, a := img.At(origin.X+x, origin.Y+y).RGBA()
				if a > 0x2000 {
					crop = crop.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
	}
	for i := range tiles {
		origin := image.Pt(i%columns*size.X, i/columns*size.Y)
		// Rebase to zero: GPU texture coordinates must not retain atlas offsets.
		tile := image.NewNRGBA(image.Rect(0, 0, crop.Dx(), crop.Dy()))
		for y := 0; y < crop.Dy(); y++ {
			for x := 0; x < crop.Dx(); x++ {
				tile.Set(x, y, img.At(origin.X+crop.Min.X+x, origin.Y+crop.Min.Y+y))
			}
		}
		tiles[i] = tile
	}
	return tiles
}

func (g *game) drawCharacterImage(texture *ebiten.Image, height, breath, offsetY, opacity float32, to func(float32, float32) (float32, float32)) {
	bounds := texture.Bounds()
	k := height / float32(bounds.Dy())
	width := float32(bounds.Dx()) * k
	x0, y0 := to(-width/2, height*breath+offsetY)
	x1, y1 := to(-width/2+k, height*breath+offsetY)
	x2, y2 := to(-width/2, height*breath-k*breath+offsetY)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.ColorScale.ScaleAlpha(opacity)
	op.GeoM.SetElement(0, 0, float64(x1-x0))
	op.GeoM.SetElement(1, 0, float64(y1-y0))
	op.GeoM.SetElement(0, 1, float64(x2-x0))
	op.GeoM.SetElement(1, 1, float64(y2-y0))
	op.GeoM.SetElement(0, 2, float64(x0))
	op.GeoM.SetElement(1, 2, float64(y0))
	g.b.dst.DrawImage(texture, op)
}

func (g *game) drawSixPoseChibi(wm *worm, png []byte, frames *[6]*ebiten.Image, scale float32, to func(float32, float32) (float32, float32)) {
	if frames[0] == nil {
		for i, frame := range splitCharacterSheet(png, 3, 2) {
			frames[i] = ebiten.NewImageFromImage(frame)
		}
	}
	frame := 0
	switch {
	case wm.isRunning():
		frame = 1 + int(float64(wm.walkPh)*3/(2*math.Pi))%3
	case wm.landing > 0 && !wm.rope:
		frame = 5
	case !wm.ground && !wm.rope && !wm.chute:
		frame = 4
	}
	breath := float32(1)
	offsetY := float32(0)
	if frame == 0 {
		breath += float32(math.Sin(float64(g.t)/tps*2.5)) * .004
	}
	if frame <= 2 {
		offsetY = -7 // align the standing and supported stride poses with the landing baseline
	}
	g.b.flush()
	g.drawCharacterImage(frames[frame], wm.height()*scale, breath, offsetY, 1-wm.adultBlend(), to)
}
