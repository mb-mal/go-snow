// Snow — снегопад поверх рабочего стола: Windows, macOS, Linux (X11).
// Автор: Михаил Малышев, @tsingular
//
// Файлы: main.go — цикл и запуск; snow.go — физика и мир; render.go — отрисовка;
// platform*.go — системное; tray.go — меню; settings.go — настройки; weather.go — погода;
// sound.go — звуки; worm.go — червяк; cat.go — кот; log.go — журнал и watchdog.
package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"sync/atomic"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	maxFlakes = 900
	col       = 4  // ширина колонки сугроба, px
	maxSnow   = 16 // макс. высота сугроба на окне
	bigSnow   = 28 // на панели задач и внизу экрана
	maxIce    = 30 // макс. длина сосульки
	maxBits   = 6000
	tps       = 30
	scanEach  = 3 // пересканировать окна каждые N тиков (~10 раз/с)

	// физика
	airDrag = 0.05 // как быстро снежинка возвращается к своей скорости падения
	gravity = 0.3  // для комьев и осколков, px/тик²
	curR    = 11   // радиус «тела» курсора
	curOX   = 5    // центр тела относительно кончика стрелки
	curOY   = 9
	bounce  = 0.3 // упругость удара (снег почти неупругий)
	wakeR   = 3.5 // во сколько радиусов курсор увлекает воздух
	maxCurV = 60  // ограничение скорости курсора, px/тик
	knockV  = 6   // быстрее — сбивает снег, медленнее — проминает след
)

// Слои параллакса: дальний, средний, ближний.
var layers = [3]struct {
	sMin, sMax, vMin, vMax, alpha, wind, sway float32
}{
	{2, 4, 0.35, 0.7, 0.45, 0.5, 0.5},
	{3.5, 6, 0.8, 1.5, 0.8, 0.8, 1},
	{7, 11, 1.6, 2.6, 0.9, 1, 1.2},
}

func layerOf(i int) uint8 {
	switch r := (i * 7919) % 100; {
	case r < 45:
		return 0
	case r < 85:
		return 1
	}
	return 2
}

// Сердцебиение игрового цикла: время последнего Update.
// Живой цикл тикает всегда — даже в паузе (TPS 5), поэтому остановка
// heartbeat на минуты означает мёртвый рендер, а не паузу.
var heartbeat atomic.Int64

// Диагностика кадров: ticks растут в Update, frames — в Draw, frameStamp —
// время последнего нарисованного кадра. Update может продолжаться, пока
// кадры не доходят до экрана, поэтому счётчики ведём раздельно.
var (
	ticks        atomic.Int64
	frames       atomic.Int64
	frameStamp   atomic.Int64
	overlayShown atomic.Bool
)

type game struct {
	w, h, scale float32
	ox, oy      float32 // физические координаты левого верхнего угла нашего окна
	tick        int
	t           float32

	fl      [maxFlakes]flake
	bits    []bit
	rockets []rocket
	snowmen []*snowman
	wins    map[uintptr]*ledge
	order   []*ledge // кромки по z-порядку сверху вниз, затем «земля»
	above   [][4]float32
	grounds []*ledge
	mons    []rect
	fg      uintptr

	placed, tbHidden, allMon, shown, paused, busy bool
	idle, load                                    float32
	lastCheck                                     time.Time
	secs                                          int

	wind, windDir, gust, gustT, gustDur float32

	fwUntil time.Time
	fwNext  float32
	nyDone  bool

	cx, cy, vcx, vcy, px0, py0, curIdle, frost float32

	wm                *worm // пасхалка: червяк
	missiles          []missile
	playing, prevDown bool
	cat               *cat

	b batch
}

func (g *game) Update() error {
	if quit.Load() {
		return ebiten.Termination
	}
	now := time.Now()
	heartbeat.Store(now.UnixNano())
	ticks.Add(1)
	s := cfg.Load()
	if g.tick++; g.tick == 1 {
		platformFirstUpdate()
		logLine("start (diag build)")
	}

	if fwReq.Swap(false) {
		g.fwUntil = now.Add(20 * time.Second)
	}
	if now.Sub(g.lastCheck) >= time.Second { // редкие проверки — раз в секунду
		g.lastCheck = now
		g.secs++
		g.busy = s.AutoPause && fullscreenBusy()
		g.idle = idleSeconds()
		g.load += (cpuLoad() - g.load) * 0.3
		if g.placed && g.secs%2 == 0 && ((s.AllMon && multiMonitor) != g.allMon || !sameRects(monitors(), g.mons)) {
			g.place()
		}
		g.newYear(now)
	}

	fw := now.Before(g.fwUntil)
	g.paused = (s.Paused || g.busy) && !fw
	if g.paused { // окно прячется, чтобы не нагружать видеокарту
		g.setPlaying(false)
		if !g.placed && g.tick%scanEach == 1 {
			g.scan()
		}
		g.setShown(false)
		if ebiten.TPS() != 5 {
			ebiten.SetTPS(5)
		}
		return nil
	}
	if ebiten.TPS() != tps {
		ebiten.SetTPS(tps)
	}
	g.setShown(true)

	if ww, wh := ebiten.WindowSize(); ww > 0 && wh > 0 &&
		(float32(ww) != g.w || float32(wh) != g.h || g.grounds == nil) {
		g.w, g.h = float32(ww), float32(wh)
		g.buildGrounds()
	}
	if g.tick%scanEach == 1 {
		g.scan()
	}
	g.t++
	g.updateWind(s)
	x0, y0, x1, y1 := g.updateCursor()
	g.updateFlakes(s, x0, y0, x1, y1)
	g.updateLedges()
	g.updateSnowmen(x0, y0, x1, y1)
	g.updateWorm()
	g.updateCat()
	g.updateFireworks(fw)
	g.updateBits(x0, y0, x1, y1)
	return nil
}

func (g *game) Layout(ow, oh int) (int, int) { return ow, oh }

// Watchdog: на Windows/GL рендер может навсегда залипнуть в DwmFlush
// (синхронизация с DWM внутри Ebiten при пробуждении дисплея) — тогда Update
// не вызывается, но процесс жив и трей отвечает. Никто, кроме самого
// процесса, этого не заметит, поэтому перезапускаемся самостоятельно.
//
// Отдельно ловим случай «Update идёт, а кадры не рисуются»: heartbeat свежий,
// frames стоят. Это не лечится рестартом цикла, поэтому сначала пересоздаём
// окно, а стек сохраняем — иначе рестарт уничтожает улики.
func watchdog() {
	const (
		stale       = 30 * time.Second // нет Update дольше — считаем зависанием
		tickGap     = 25 * time.Second // пропуск тика больше этого = сон/заморозка
		noFrame     = 45 * time.Second // нет кадров дольше — пересоздаём окно
		framePeriod = 30 * time.Second // как часто проверять кадры
	)
	heartbeat.Store(time.Now().UnixNano()) // пока драйвер и окно стартуют, не считаем это зависанием
	frameStamp.Store(time.Now().UnixNano())
	lastWall := time.Now()
	lastFrameCheck := time.Now()
	staleSince := time.Now()
	var lastHash uint64
	staleKicks := 0
	wasStale := false
	for range time.Tick(10 * time.Second) {
		wall := time.Now()
		if gap := wall.Sub(lastWall); gap > tickGap {
			// Системный сон или заморозка процесса: окно не виновато, а heartbeat
			// за это время «состарился» на часы — иначе получаем ложный рестарт.
			logLine("resume after gap " + gap.Round(time.Second).String() + " — skipping stall check")
			heartbeat.Store(wall.UnixNano())
			frameStamp.Store(wall.UnixNano())
			wasStale = false
			lastWall = wall
			continue
		}
		lastWall = wall

		age := time.Since(time.Unix(0, heartbeat.Load()))
		if age < stale {
			wasStale = false
		} else if wasStale {
			if recentRestarts(15*time.Minute) >= 5 { // сломано непоправимо — не молотим рестарты
				logLine("frame stall " + age.Round(time.Second).String() + " — too many restarts, giving up")
				os.Exit(1)
			}
			logLine("frame stall " + age.Round(time.Second).String() + " — restarting")
			logStacks()
			restart()
		} else {
			wasStale = true
			continue
		}

		if wall.Sub(lastFrameCheck) < framePeriod {
			continue
		}
		lastFrameCheck = wall

		// «Draw идёт, а экран не меняется» — самая частая форма зависания: окно
		// держит последнюю картинку, композитор при этом жив. Смотрим пиксели
		// самого окна, а не счётчик Draw: он тикает и в этом состоянии.
		if h := windowHash(); h != 0 {
			if !overlayShown.Load() { // окно спрятано паузой — сравнивать нечего
				staleSince = wall
				lastHash = h
				continue
			}
			if h != lastHash {
				lastHash = h
				staleSince = wall
				staleKicks = 0
				continue
			}
			if wall.Sub(staleSince) < noFrame {
				continue
			}
			staleKicks++
			logLine("screen unchanged for " + wall.Sub(staleSince).Round(time.Second).String() +
				fmt.Sprintf(" while Draw runs (ticks=%d frames=%d, kick %d) — recreating overlay",
					ticks.Load(), frames.Load(), staleKicks))
			logStacks()
			kickOverlay()
			staleSince = wall
			if staleKicks >= 3 {
				logLine("screen still frozen after overlay re-creation — restarting")
				restart()
			}
			continue
		}

		// Платформа без снимка окна: остаётся проверка по счётчику Draw.
		if f := time.Since(time.Unix(0, frameStamp.Load())); f >= noFrame {
			logLine("no frames for " + f.Round(time.Second).String() + " while Update runs")
			logStacks()
		}
	}
}

// hbLogger пишет heartbeat раз в 30 с: по нему видно, живёт ли Update и растут
// ли кадры Draw между запусками. Без этого «завис» приходится угадывать снаружи.
func hbLogger() {
	for range time.Tick(30 * time.Second) {
		logLine(fmt.Sprintf("hb ticks=%d frames=%d fps=%.1f tps=%.1f target=%d shown=%t",
			ticks.Load(), frames.Load(), ebiten.ActualFPS(), ebiten.ActualTPS(), ebiten.TPS(), overlayShown.Load()))
	}
}

// screenProbe читает размер монитора до запуска цикла. Ebiten в редких случаях
// отдаёт внутри nil и паникует в Monitor.Size, поэтому пробу закрываем recover:
// лучше стартовать с безопасным размером, чем упасть до первого кадра.
func screenProbe() (int, int, float32) {
	w, h, scale := 1280, 720, float32(1)
	func() {
		defer func() {
			if r := recover(); r != nil {
				logLine(fmt.Sprintf("monitor probe panic: %v", r))
			}
		}()
		m := ebiten.Monitor()
		w, h = m.Size()
		scale = float32(m.DeviceScaleFactor())
	}()
	if w <= 0 || h <= 0 {
		logLine(fmt.Sprintf("monitor probe returned %dx%d — using fallback", w, h))
		w, h = 1280, 720
	}
	if scale <= 0 {
		scale = 1
	}
	return w, h, scale
}

// restart запускает новый экземпляр и завершает зависший.
func restart() {
	if exe, err := os.Executable(); err == nil {
		if err := exec.Command(exe).Start(); err != nil {
			logLine("restart failed: " + err.Error())
		}
	}
	os.Exit(1)
}

func main() {
	defer logPanic()
	loadSettings()
	platformCheck()
	go watchdog()
	go hbLogger()
	w, h, scale := screenProbe() // системные координаты → логические
	if nativeLogical {
		scale = 1
	}

	g := &game{w: float32(w), h: float32(h), scale: scale,
		wins: map[uintptr]*ledge{}, shown: true, windDir: 1}
	if rand.Intn(2) == 0 {
		g.windDir = -1
	}
	g.cat = newCat()
	for i := range g.fl {
		g.fl[i].layer = layerOf(i)
		g.resetFlake(&g.fl[i], false)
	}
	g.b.src = makeAtlas()
	g.b.op.Filter = ebiten.FilterLinear

	runTray()

	ebiten.SetTPS(tps)
	ebiten.SetRunnableOnUnfocused(true)
	ebiten.SetWindowTitle("Snow")
	ebiten.SetWindowDecorated(false)
	ebiten.SetWindowFloating(true)
	ebiten.SetWindowMousePassthrough(true)
	ebiten.SetWindowSize(w, h)
	ebiten.SetWindowPosition(0, 0)

	if err := ebiten.RunGameWithOptions(g, &ebiten.RunGameOptions{ScreenTransparent: true}); err != nil && err != ebiten.Termination {
		panic(err)
	}
}
