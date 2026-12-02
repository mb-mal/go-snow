package main

import (
	_ "embed"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

var vestnitsaModel = characterModel{
	name: "Вестница", height: 160, speed: 3.2, margin: 80, stride: 58,
	gripHeight: 73, gripX: 26, actionGripX: 40, weaponScale: 2.8,
	adultHeight: 195, adultEdgeInset: 185,
	lines: vestnitsaLines, idleLines: vestnitsaCatLines,
	fireLine:  "Задача запущена. В прямом смысле.",
	blastLine: "В отчёте будет небольшая воронка.",
	flightGrip: func(wm *worm) float32 {
		if wm.landing > 0 {
			return 59
		}
		return 94
	},
}

func init() {
	vestnitsaModel.draw = (*game).drawVestnitsa
	vestnitsaModel.adultDraw = (*game).drawAdultVestnitsa
}

var vestnitsaLines = []string{
	"Задача принята. Вернусь с результатом и снегом.",
	"Автоматизировала уборку. Снег автоматизировал возврат.",
	"План из трёх шагов. Четвёртый уже выполняется.",
	"Нашла короткий путь. Он через окно.",
	"Перезапустила задачу. Снеговик перезапустился первым.",
	"Курьерская доставка. Хрупкое завернула в сугроб.",
	"Время отчёта. Пункт первый: всё ещё снежно.",
	"Делегировала ветру. Он принял слишком буквально.",
	"Готово. Осталось убедить снеговика.",
	"В графике доставки появился сугроб. У него приоритет.",
	"Подписала снежинки. Теперь метель знает, кому мы должны.",
	"Посылка прибыла. Окно расписалось инеем.",
	"Техническое задание: убрать снег. Погода возражает.",
	"Маршрут перестроен. Лифт сегодня называется парашют.",
	"Там было два пути. Третий я проложила тросом.",
	"Снеговик принял посылку. Подпись морковкой считается?",
	"Сверила список. Осталось найти, куда ветер унёс сам список.",
	"Поставила задачу на паузу. Метель продолжает без меня.",
	"У окна дедлайн. Сосулька висит на волоске.",
	"Снег доставлен до двери. Дверь на другом мониторе.",
	"Выполнила всё по списку. Особенно пункт про перерыв.",
	"Курьер у двери. В документах указано: третий сугроб слева.",
	"Кота в график не ставлю. Он сам себе расписание.",
	"По плану нужен чистый стол. Рабочий стол возражает.",
}

var vestnitsaCatLines = []string{
	"Задача коту: поймать перо. Отчёт в виде мурчания.",
	"Кот назначил меня оператором удочки.",
	"Поймал. Теперь требует премию в пакетиках.",
	"Проверяю реакцию кота. Кот проверяет моё терпение.",
	"Три прыжка. Четыре лапы. Ни одного отчёта.",
	"Договорились: я качаю пером, ты не ловишь мой шарф.",
	"Кот поймал перо и закрыл задачу вместе с удочкой.",
	"Перевела игрушку на ручной режим. Кот просит лапной.",
	"План был простой: помахать пером. Оно теперь под диваном.",
	"Кот отпустил перо. Сказал, что это второй этап охоты.",
}

//go:embed assets/characters/vestnitsa/chibi.png
var vestnitsaChibiPNG []byte
var vestnitsaChibiFrames [6]*ebiten.Image

//go:embed assets/characters/vestnitsa/adult.png
var vestnitsaAdultPNG []byte
var vestnitsaAdultTexture *ebiten.Image

func (g *game) drawVestnitsa(wm *worm, to func(float32, float32) (float32, float32)) {
	g.drawSixPoseChibi(wm, vestnitsaChibiPNG, &vestnitsaChibiFrames, 1.06, to)
}

func (g *game) drawAdultVestnitsa(wm *worm, x, feet float32) {
	if vestnitsaAdultTexture == nil {
		vestnitsaAdultTexture = ebiten.NewImageFromImage(splitCharacterSheet(vestnitsaAdultPNG, 1, 1)[0])
	}
	b := &g.b
	b.flush()
	opacity := wm.adultBlend()
	phase := float64(wm.adultTicks) * 2 * math.Pi / (4 * tps)
	side := float32(1)
	if x > g.w-wm.model().adultEdgeInset {
		side = -1
	}
	size := vestnitsaAdultTexture.Bounds()
	scale := float64(wm.visualHeight()) / float64(size.Dy())
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-float64(size.Dx())/2, -float64(size.Dy()))
	op.GeoM.Scale(scale*float64(side), scale)
	op.GeoM.Rotate(math.Sin(phase) * .025 * float64(side))
	op.GeoM.Translate(float64(x), float64(feet))
	op.ColorScale.ScaleAlpha(opacity)
	b.dst.DrawImage(vestnitsaAdultTexture, op)

	// The prop and the cat share a cycle: watch, pounce and land.
	palmX, palmY := op.GeoM.Apply(float64(size.Dx())*.96, float64(size.Dy())*.50)
	handX, handY := float32(palmX), float32(palmY)
	wave := float32(math.Sin(phase))
	wandX, wandY := handX+side*(26+4*wave), handY-5-7*wave
	toyX := wandX + side*(9+6*wave)
	toyY := feet - 35 - 14*wave
	b.line(handX, handY, wandX, wandY, 2.6, rgba{.75, .48, .21, 1}.mul(opacity))
	b.line(wandX, wandY, toyX, toyY, .9, cRope.mul(opacity))
	for i := 0; i < 3; i++ {
		tip := toyX + side*float32(i-1)*3
		b.line(toyX, toyY, tip, toyY+7+float32(i%2)*2, 2.4, rgba{.72, .60, .98, 1}.mul(opacity))
	}

	pounce := max(float32(0), float32(math.Sin(phase-math.Pi/2)))
	kitten := cat{state: catSit, x: toyX + side*(23-12*pounce), y: feet - 19*pounce, face: -side, tail: float32(phase)}
	if pounce > .1 {
		kitten.state = catAir
		kitten.tilt = .27 * pounce
	}
	g.drawCatActor(&kitten, opacity)
	if opacity < 1 {
		sweep := feet - wm.visualHeight()*wm.adultProgress
		glow := float32(math.Sin(float64(wm.adultProgress) * math.Pi))
		for i := 0; i < 10; i++ {
			a := float64(i)*2*math.Pi/10 + float64(g.t)*.1
			b.sprite(x+float32(math.Cos(a))*55, sweep+float32(math.Sin(a))*13, 10, float32(a), cellFlake+i%4, rgba{.59, .66, 1, 1}.mul(glow))
		}
	}
}
