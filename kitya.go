package main

import (
	_ "embed"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

var kityaModel = characterModel{
	name: "Китя", height: 160, speed: 3.2, margin: 80, stride: 58,
	gripHeight: 68, gripX: 25, actionGripX: 36, weaponScale: 2.8,
	adultHeight: 226, adultEdgeInset: 171,
	lines: kityaLines, idleLines: kityaIdleLines,
	fireLine:  "Погружение начинается. Держитесь за сугроб.",
	blastLine: "Нашла дно. Оно было прямо под снегом.",
	flightGrip: func(wm *worm) float32 {
		if wm.landing > 0 {
			return 53
		}
		return 84
	},
}

func init() {
	kityaModel.draw = (*game).drawKitya
	kityaModel.adultDraw = (*game).drawAdultKitya
}

var kityaLines = []string{
	"Ищу глубже. Под снегом ещё снег.",
	"Китёнок, ты съел весь рис? Это был наш запас.",
	"Глубокая мысль: в сугробе холодно.",
	"Пузыри готовы. Теперь можно думать.",
	"Мы на глубине одного рабочего стола.",
	"План был идеален. Потом пришёл прилив.",
	"Снеговик, переведи дыхание. Я тоже.",
	"Эхолот засёк крупный объект. Это миска с рисом.",
	"Здесь тихо, как на дне. Только китёнок булькает.",
	"Проверила температуру воды. Кажется, это опять снег.",
	"На карте дна отмечено окно. Кто его сюда уронил?",
	"Ищу закономерность. Хвост считает, что пора махать.",
	"Воздуха хватит. Мы с китёнком взяли пузырей с запасом.",
	"Разобралась с течением. Оно зовётся сквозняком.",
	"Снеговик ждёт ответа. Пусть пока подержит мой пузырь.",
	"Взяла пробу снега. На вкус обычная вода с амбициями.",
	"Хотела занырнуть поглубже. На панели задач мель.",
	"Прогноз: небольшое волнение. Это я перед прыжком.",
	"Пузырь лопнул. Данные ушли в атмосферу.",
	"Нашла сокровище. Рис не надо откапывать, если его не закапывать.",
	"Если запасной план намок, высушим его на мониторе.",
	"Поплыла по течению. Оно почему-то идёт вверх по окну.",
	"Китёнок спросил, где море. Покажу ему обои.",
	"Погружаюсь в задачу. На поверхности оставила записку и тапочки.",
}

var kityaIdleLines = []string{
	"Китёнок проводит исследование. Пока только пузыри.",
	"Это не фонтан. Это отчёт о проделанной работе.",
	"Нырнула за ответом. Вынырнула с рисом.",
	"Китёнок, оставь хоть один пузырь для анализа.",
	"Нашла тихое место. Осталось уговорить фонтан.",
	"Один пузырь на вдох, второй на размышление.",
	"Учила китёнка считать пузыри. До трёх он их лопает.",
	"Китёнок наелся риса. Теперь плывёт чуть глубже.",
	"Попросила фонтан потише. Он выпустил пузырь без комментариев.",
	"У китёнка короткий доклад. Сначала бульк, потом ещё бульк.",
}

//go:embed assets/characters/kitya/chibi.png
var kityaChibiPNG []byte
var kityaFrames [6]*ebiten.Image

//go:embed assets/characters/kitya/adult.png
var kityaAdultPNG []byte
var kityaAdultTexture *ebiten.Image

//go:embed assets/characters/kitya/whale.png
var kityaWhalePNG []byte
var kityaWhaleTexture *ebiten.Image

func (g *game) drawKitya(wm *worm, to func(float32, float32) (float32, float32)) {
	if wm.isRunning() {
		for i := 0; i < 4; i++ {
			phase := float32(math.Mod(float64(g.t)/17+float64(i)/4, 1))
			x, y := to(-40-36*phase, 12+34*phase)
			g.drawDeepBubble(x, y, 3+5*phase, (1-phase)*.82)
		}
	}
	g.drawSixPoseChibi(wm, kityaChibiPNG, &kityaFrames, 1.04, to)
}

func (g *game) drawAdultKitya(wm *worm, x, feet float32) {
	if kityaAdultTexture == nil {
		kityaAdultTexture = ebiten.NewImageFromImage(splitCharacterSheet(kityaAdultPNG, 1, 1)[0])
	}
	b := &g.b
	b.flush()
	a := wm.adultBlend()
	cycle := float64(wm.adultTicks) / float64(4*tps)
	phase := cycle * 2 * math.Pi
	side := float32(1)
	if x > g.w-wm.model().adultEdgeInset {
		side = -1
	}
	size := kityaAdultTexture.Bounds()
	scale := float64(wm.visualHeight()) / float64(size.Dy())
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-float64(size.Dx())/2, -float64(size.Dy()))
	op.GeoM.Scale(scale*float64(side), scale)
	op.GeoM.Rotate(math.Sin(phase) * .018 * float64(side))
	op.GeoM.Translate(float64(x), float64(feet))
	op.ColorScale.ScaleAlpha(a)
	b.dst.DrawImage(kityaAdultTexture, op)
	handX, handY := op.GeoM.Apply(float64(size.Dx())*.88, float64(size.Dy())*.22)
	wx := float32(handX) + side*(27+11*float32(math.Sin(phase)))
	wy := feet - 49 - 15*float32(math.Sin(phase+.6))
	g.drawBubbleWhale(wx, wy, side, phase, a)
	for i := 0; i < 6; i++ {
		f := float32(math.Mod(cycle+float64(i)/6, 1))
		bx := wx + side*(-12+17*f) + 5*float32(math.Sin(float64(f)*8))
		by := wy - 18 - 70*f
		g.drawDeepBubble(bx, by, 3+6*f, a*(1-f))
	}
	g.drawDeepBubble(float32(handX), float32(handY)-12, 8+3*float32(math.Sin(phase)), a*.85)
	if a < 1 {
		for i := 0; i < 5; i++ {
			p := float64(i)*2*math.Pi/5 + phase
			g.drawDeepBubble(x+46*float32(math.Cos(p)), feet-wm.visualHeight()*wm.adultProgress+13*float32(math.Sin(p)), 8, float32(math.Sin(float64(a)*math.Pi)))
		}
	}
}

func (g *game) drawDeepBubble(x, y, r, opacity float32) {
	b := &g.b
	b.circle(x, y, r, rgba{.22, .62, .94, 1}.mul(opacity*.25))
	const segments = 12
	for i := 0; i < segments; i++ {
		a, z := float64(i)*2*math.Pi/segments, float64(i+1)*2*math.Pi/segments
		b.line(x+r*float32(math.Cos(a)), y+r*float32(math.Sin(a)), x+r*float32(math.Cos(z)), y+r*float32(math.Sin(z)), 1.15, rgba{.49, .82, 1, 1}.mul(opacity))
	}
	b.circle(x-r*.32, y-r*.36, max(1, r*.18), cWhite.mul(opacity))
}

func (g *game) drawBubbleWhale(x, y, side float32, phase float64, opacity float32) {
	if kityaWhaleTexture == nil {
		kityaWhaleTexture = ebiten.NewImageFromImage(splitCharacterSheet(kityaWhalePNG, 1, 1)[0])
	}
	g.b.flush()
	texture := kityaWhaleTexture
	bounds := texture.Bounds()
	const width = 62
	height := width * float64(bounds.Dy()) / float64(bounds.Dx())
	drawWarpedCharacter(g.b.dst, texture, opacity, func(u, v float64) (float32, float32) {
		tail := max(0, (u-.64)/.36)
		flex := tail * tail * math.Sin(phase*3) * 6
		return x + side*float32((u-.5)*width), y + float32((v-.5)*height+flex)
	})
}
