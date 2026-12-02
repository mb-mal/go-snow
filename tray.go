package main

// Значок в трее и меню.

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"runtime"
	"sync/atomic"

	"fyne.io/systray"
)

const tipDefault = "Snow — снегопад на рабочем столе"

var (
	quit         atomic.Bool
	fwReq        atomic.Bool // запрос салюта из меню
	characterReq atomic.Pointer[characterModel]
	menu         struct {
		modes                  [5]*systray.MenuItem
		gusts                  [5]*systray.MenuItem
		avatars                [4]*systray.MenuItem
		pause, auto            *systray.MenuItem
		sound, allMon, autorun *systray.MenuItem
	}
)

func runTray() { platformTray(onTrayReady) }

func onClick(it *systray.MenuItem, f func()) {
	go func() {
		for range it.ClickedCh {
			f()
			syncMenu()
		}
	}()
}

func onTrayReady() {
	icon := snowPNG()
	if runtime.GOOS == "windows" {
		icon = pngToICO(icon)
	}
	systray.SetIcon(icon)
	systray.SetTooltip(tipDefault)

	mi := systray.AddMenuItem("Интенсивность", "")
	for k, md := range []struct{ name, tip string }{
		{"Лёгкий снег", ""},
		{"Снегопад", ""},
		{"Метель", ""},
		{"Как за окном (погода)", ""},
		{"Больше! Больше снега! 🤪", "Снегопад вдесятеро сильнее «Метели»"},
	} {
		k := k
		it := mi.AddSubMenuItemCheckbox(md.name, md.tip, false)
		menu.modes[k] = it
		onClick(it, func() { updateSettings(func(s *Settings) { s.Intensity = k }) })
	}

	gm := systray.AddMenuItem("Порывы ветра", "Сила и частота порывов")
	for k, name := range []string{"Обычные", "Лёгкие", "Средние", "Сильные", "Ураганные"} {
		k := k
		it := gm.AddSubMenuItemCheckbox(name, "", false)
		menu.gusts[k] = it
		onClick(it, func() { updateSettings(func(s *Settings) { s.Gusts = k }) })
	}

	menu.pause = systray.AddMenuItemCheckbox("Пауза", "", false)
	onClick(menu.pause, func() { updateSettings(func(s *Settings) { s.Paused = !s.Paused }) })
	menu.auto = systray.AddMenuItemCheckbox("Пауза в играх и презентациях", "", false)
	onClick(menu.auto, func() { updateSettings(func(s *Settings) { s.AutoPause = !s.AutoPause }) })
	menu.sound = systray.AddMenuItemCheckbox("Звук", "", false)
	onClick(menu.sound, func() { updateSettings(func(s *Settings) { s.Sound = !s.Sound }) })
	if multiMonitor {
		menu.allMon = systray.AddMenuItemCheckbox("На всех мониторах", "", false)
		onClick(menu.allMon, func() { updateSettings(func(s *Settings) { s.AllMon = !s.AllMon }) })
	}
	menu.autorun = systray.AddMenuItemCheckbox("Запускать вместе с Windows", "", false)
	onClick(menu.autorun, func() { setAutostart(!autostartEnabled()) })

	systray.AddSeparator()
	onClick(systray.AddMenuItem("Салют!", "Новогодний фейерверк"), func() { fwReq.Store(true) })
	avatars := systray.AddMenuItem("Аватар", "Выбрать персонажа")
	for k, entry := range characterCatalog {
		k, id := k, entry.ID
		it := avatars.AddSubMenuItemCheckbox(entry.Label, "", false)
		menu.avatars[k] = it
		onClick(it, func() {
			updateSettings(func(s *Settings) { s.Avatar = id }) // выбор переживает перезапуск
			characterReq.Store(avatarByName(id))
		})
	}
	onClick(systray.AddMenuItem("Город для погоды…", "Открыть настройки в редакторе"), func() {
		saveSettings(cfg.Load())
		openInEditor(cfgPath())
	})
	systray.AddSeparator()
	onClick(systray.AddMenuItem("Об авторе", "Михаил Малышев, @tsingular"), func() { go showAbout() })
	exit := systray.AddMenuItem("Выход", "Закрыть Snow")
	go func() {
		<-exit.ClickedCh
		quit.Store(true)
		systray.Quit()
	}()

	syncMenu()
	go watchSettings()
	go weatherLoop()
}

func setCheck(it *systray.MenuItem, on bool) {
	if it == nil {
		return
	}
	if on {
		it.Check()
	} else {
		it.Uncheck()
	}
}

func syncMenu() {
	if menu.autorun == nil {
		return
	}
	s := cfg.Load()
	for k, it := range menu.modes {
		setCheck(it, s.Intensity == k)
	}
	for k, it := range menu.gusts {
		setCheck(it, s.Gusts == k)
	}
	setCheck(menu.pause, s.Paused)
	setCheck(menu.auto, s.AutoPause)
	setCheck(menu.sound, s.Sound)
	setCheck(menu.allMon, s.AllMon)
	setCheck(menu.autorun, autostartEnabled())
	for k, c := range characterCatalog {
		setCheck(menu.avatars[k], s.Avatar == c.ID)
	}
}

// Снежинка 32×32 в PNG.
func snowPNG() []byte {
	const n = 32
	segs := flakeSegs(0, 15.5, 15.5, 13.5)
	clamp := func(v float64) float64 { return math.Max(0, math.Min(1, v)) }

	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			d := 99.0
			for _, s := range segs {
				d = math.Min(d, segDist(float64(x)+0.5, float64(y)+0.5, s))
			}
			fa, oa := clamp(1.9-d), clamp(3.0-d) // заливка и тёмный контур
			a := fa + oa*(1-fa)
			if a <= 0 {
				continue
			}
			mix := func(f, o float64) uint8 { return uint8((f*fa + o*oa*(1-fa)) / a) }
			img.SetNRGBA(x, y, color.NRGBA{mix(215, 25), mix(240, 55), mix(255, 100), uint8(a * 255)})
		}
	}
	var p bytes.Buffer
	png.Encode(&p, img)
	return p.Bytes()
}

// Windows хочет .ico: PNG внутри ICO.
func pngToICO(p []byte) []byte {
	var ico bytes.Buffer
	binary.Write(&ico, binary.LittleEndian, []uint16{0, 1, 1})                // ICONDIR
	ico.Write([]byte{32, 32, 0, 0})                                           // ширина, высота, палитра, резерв
	binary.Write(&ico, binary.LittleEndian, []uint16{1, 32})                  // planes, bpp
	binary.Write(&ico, binary.LittleEndian, []uint32{uint32(len(p)), 6 + 16}) // размер, смещение
	ico.Write(p)
	return ico.Bytes()
}
