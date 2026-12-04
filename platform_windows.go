//go:build windows

package main

// Windows: WinAPI, реестр, ShellExecute.

import (
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"fyne.io/systray"
	"golang.org/x/sys/windows/registry"
)

const (
	nativeLogical = false // координаты WinAPI в физических пикселях
	multiMonitor  = true
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")

	pEnumWindows       = user32.NewProc("EnumWindows")
	pIsVisible         = user32.NewProc("IsWindowVisible")
	pIsIconic          = user32.NewProc("IsIconic")
	pGetPID            = user32.NewProc("GetWindowThreadProcessId")
	pGetClassName      = user32.NewProc("GetClassNameW")
	pGetTextLen        = user32.NewProc("GetWindowTextLengthW")
	pGetCursorPos      = user32.NewProc("GetCursorPos")
	pGetLongPtr        = user32.NewProc("GetWindowLongPtrW")
	pSetLongPtr        = user32.NewProc("SetWindowLongPtrW")
	pShowWindow        = user32.NewProc("ShowWindow")
	pSetForeground     = user32.NewProc("SetForegroundWindow")
	pGetAsyncKeyState  = user32.NewProc("GetAsyncKeyState")
	pKeybdEvent        = user32.NewProc("keybd_event")
	pSetWindowPos      = user32.NewProc("SetWindowPos")
	pMessageBox        = user32.NewProc("MessageBoxW")
	pGetForeground     = user32.NewProc("GetForegroundWindow")
	pMonitorFromWindow = user32.NewProc("MonitorFromWindow")
	pGetMonitorInfo    = user32.NewProc("GetMonitorInfoW")
	pEnumMonitors      = user32.NewProc("EnumDisplayMonitors")
	pGetLastInput      = user32.NewProc("GetLastInputInfo")
	pGetTickCount      = kernel32.NewProc("GetTickCount")
	pGetSystemTimes    = kernel32.NewProc("GetSystemTimes")
	pDwmGetAttribute   = dwmapi.NewProc("DwmGetWindowAttribute")
	gdi32              = syscall.NewLazyDLL("gdi32.dll")
	pGetDC             = user32.NewProc("GetDC")
	pReleaseDC         = user32.NewProc("ReleaseDC")
	pPrintWindow       = user32.NewProc("PrintWindow")
	pCreateCompatDC    = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatBmp   = gdi32.NewProc("CreateCompatibleBitmap")
	pSelectObject      = gdi32.NewProc("SelectObject")
	pGetPixel          = gdi32.NewProc("GetPixel")
	pDeleteDC          = gdi32.NewProc("DeleteDC")
	pDeleteObject      = gdi32.NewProc("DeleteObject")
	pShellExecute      = shell32.NewProc("ShellExecuteW")
	pQueryUNS          = shell32.NewProc("SHQueryUserNotificationState")
)

func className(h uintptr) string {
	var buf [64]uint16
	pGetClassName.Call(h, uintptr(unsafe.Pointer(&buf[0])), 64)
	return syscall.UTF16ToString(buf[:])
}

// Реальные границы окна без невидимой рамки.
func frameRect(h uintptr) (rect, bool) {
	var r rect
	res, _, _ := pDwmGetAttribute.Call(h, 9, uintptr(unsafe.Pointer(&r)), 16)
	return r, res == 0
}

// ---------- окна ----------

var (
	myPID   = uint32(os.Getpid())
	myHWND  uintptr // наше окно со снегом
	scanned []sysWin
	enumCB  = syscall.NewCallback(func(h, _ uintptr) uintptr {
		if v, _, _ := pIsVisible.Call(h); v == 0 {
			return 1
		}
		if v, _, _ := pIsIconic.Call(h); v != 0 {
			return 1
		}
		var pid uint32
		pGetPID.Call(h, uintptr(unsafe.Pointer(&pid)))
		if pid == myPID {
			if myHWND == 0 {
				myHWND = h
			}
			return 1
		}
		var cloaked uint32 // скрытые UWP-окна
		pDwmGetAttribute.Call(h, 14, uintptr(unsafe.Pointer(&cloaked)), 4)
		if cloaked != 0 {
			return 1
		}
		cls := className(h)
		if cls == "Progman" || cls == "WorkerW" {
			return 1
		}
		tray := cls == "Shell_TrayWnd" || cls == "Shell_SecondaryTrayWnd"
		if n, _, _ := pGetTextLen.Call(h); n == 0 && !tray {
			return 1
		}
		r, ok := frameRect(h)
		if !ok || r.R-r.L < 40 || r.B-r.T < 20 {
			return 1
		}
		scanned = append(scanned, sysWin{h, r, tray})
		return 1
	})
)

func enumWindows() []sysWin {
	scanned = scanned[:0]
	pEnumWindows.Call(enumCB, 0)
	return scanned
}

func overlayFound() bool { return myHWND != 0 }

// ---------- мониторы ----------

var (
	monRects []rect
	monCB    = syscall.NewCallback(func(_, _, lprc, _ uintptr) uintptr {
		monRects = append(monRects, *(*rect)(unsafe.Pointer(lprc)))
		return 1
	})
)

func monitors() []rect {
	monRects = monRects[:0]
	pEnumMonitors.Call(0, 0, monCB, 0)
	return monRects
}

// ---------- система ----------

func cursorPos() (int32, int32) {
	var pt struct{ X, Y int32 }
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	return pt.X, pt.Y
}

func foreground() uintptr {
	h, _, _ := pGetForeground.Call()
	return h
}

func idleSeconds() float32 {
	li := struct{ Size, Time uint32 }{8, 0}
	pGetLastInput.Call(uintptr(unsafe.Pointer(&li)))
	t, _, _ := pGetTickCount.Call()
	return float32(uint32(t)-li.Time) / 1000
}

var prevIdle, prevTotal uint64

func cpuLoad() float32 {
	var idle, kern, user uint64
	pGetSystemTimes.Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&kern)), uintptr(unsafe.Pointer(&user)))
	total := kern + user // kernel уже включает idle
	di, dt := idle-prevIdle, total-prevTotal
	prevIdle, prevTotal = idle, total
	if dt == 0 {
		return 0
	}
	return min(max(1-float32(di)/float32(dt), 0), 1)
}

func fullscreenBusy() bool {
	var st int32
	if r, _, _ := pQueryUNS.Call(uintptr(unsafe.Pointer(&st))); r == 0 && (st == 2 || st == 3 || st == 4) {
		return true
	}
	h := foreground()
	if h == 0 || h == myHWND {
		return false
	}
	switch className(h) {
	case "Progman", "WorkerW", "Shell_TrayWnd":
		return false
	}
	r, ok := frameRect(h)
	if !ok {
		return false
	}
	m, _, _ := pMonitorFromWindow.Call(h, 2) // MONITOR_DEFAULTTONEAREST
	mi := struct {
		Size      uint32
		Mon, Work rect
		Flags     uint32
	}{Size: 40}
	pGetMonitorInfo.Call(m, uintptr(unsafe.Pointer(&mi)))
	return covers(r, mi.Mon)
}

// ---------- наше окно ----------
// Отдельный поток: из игрового потока Ebitengine возможна взаимоблокировка.

var winCh = make(chan func(), 32)

func init() {
	go func() {
		runtime.LockOSThread()
		for f := range winCh {
			f()
		}
	}()
}

func winDo(f func()) {
	select {
	case winCh <- f:
	default:
	}
}

// winDoSync выполняет f на оконном потоке и ждёт результата не дольше timeout:
// watchdog не должен залипнуть, если сам оконный поток встал.
func winDoSync(f func(), timeout time.Duration) bool {
	done := make(chan struct{})
	select {
	case winCh <- func() {
		defer close(done)
		f()
	}:
	default:
		return false
	}
	select {
	case <-done:
		return true
	case <-time.After(timeout):
		return false
	}
}

// windowHash — отпечаток того, что реально лежит в нашем окне (PrintWindow 96x96).
// Нужен, чтобы отличить «цикл рисует» от «кадры доходят до экрана»: Draw может
// идти, а окно при этом держать старую картинку.
func windowHash() uint64 {
	if myHWND == 0 {
		return 0
	}
	var hash uint64
	ok := winDoSync(func() {
		h := myHWND
		screen, _, _ := pGetDC.Call(0)
		if screen == 0 {
			return
		}
		defer pReleaseDC.Call(0, screen)
		mem, _, _ := pCreateCompatDC.Call(screen)
		if mem == 0 {
			return
		}
		defer pDeleteDC.Call(mem)
		bmp, _, _ := pCreateCompatBmp.Call(screen, 96, 96)
		if bmp == 0 {
			return
		}
		defer pDeleteObject.Call(bmp)
		pSelectObject.Call(mem, bmp)
		if r, _, _ := pPrintWindow.Call(h, mem, 2); r == 0 { // PW_RENDERFULLCONTENT
			return
		}
		const fnvOffset, fnvPrime = 14695981039346656037, 1099511628211
		hash = fnvOffset
		for y := 0; y < 96; y += 4 {
			for x := 0; x < 96; x += 4 {
				px, _, _ := pGetPixel.Call(mem, uintptr(x), uintptr(y))
				hash = (hash ^ uint64(px)) * fnvPrime
			}
		}
	}, 2*time.Second)
	if !ok {
		return 0
	}
	return hash
}

func setupOverlay(r rect, first, ok bool) {
	h := myHWND
	r.B-- // на 1px меньше экрана, чтобы Windows не считал окно полноэкранной игрой
	winDo(func() {
		if first {
			const (
				toolWindow = 0x00000080
				appWindow  = 0x00040000
				noActivate = 0x08000000
			)
			idx := -20 // GWL_EXSTYLE
			st, _, _ := pGetLongPtr.Call(h, uintptr(idx))
			st = st&^appWindow | toolWindow | noActivate
			pShowWindow.Call(h, 0) // SW_HIDE
			pSetLongPtr.Call(h, uintptr(idx), st)
			pShowWindow.Call(h, 4) // SW_SHOWNOACTIVATE
		}
		if ok {
			topmost := -1 // HWND_TOPMOST
			pSetWindowPos.Call(h, uintptr(topmost), uintptr(r.L), uintptr(r.T),
				uintptr(r.R-r.L), uintptr(r.B-r.T), 0x10) // SWP_NOACTIVATE
		}
	})
}

func showOverlay(on bool) {
	h := myHWND
	cmd := uintptr(0) // SW_HIDE
	if on {
		cmd = 4 // SW_SHOWNOACTIVATE
	}
	winDo(func() { pShowWindow.Call(h, cmd) })
}

// kickOverlay пересоздаёт окно поверх DWM: если композитор перестал забирать
// кадры, скрытие и показ возвращают поверхность в оборот. Только для видимого
// окна — иначе «лечение» показало бы снег поверх полноэкранного видео.
func kickOverlay() {
	if !overlayShown.Load() || myHWND == 0 {
		return
	}
	h := myHWND
	winDo(func() { pShowWindow.Call(h, 0) }) // SW_HIDE
	time.Sleep(150 * time.Millisecond)
	winDo(func() { pShowWindow.Call(h, 4) }) // SW_SHOWNOACTIVATE
}

// Игровой режим: окно может стать активным и получать клавиатуру.
func focusOverlay(on bool) {
	h := myHWND
	winDo(func() {
		time.Sleep(50 * time.Millisecond) // пусть Ebitengine сначала переключит сквозные клики
		const noActivate = 0x08000000
		idx := -20 // GWL_EXSTYLE
		st, _, _ := pGetLongPtr.Call(h, uintptr(idx))
		if on {
			st &^= noActivate
		} else {
			st |= noActivate
		}
		pSetLongPtr.Call(h, uintptr(idx), st)
		if on {
			// нажатие Alt снимает запрет Windows на смену активного окна фоновым процессом
			pKeybdEvent.Call(0x12, 0, 0, 0)
			pKeybdEvent.Call(0x12, 0, 2, 0) // KEYEVENTF_KEYUP
			pSetForeground.Call(h)
		}
	})
}

func mouseDown() bool {
	r, _, _ := pGetAsyncKeyState.Call(0x01) // VK_LBUTTON
	return r&0x8000 != 0
}

func platformCheck() {}

// ---------- автозапуск ----------

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

func autostartEnabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue("Snow")
	return err == nil
}

func setAutostart(on bool) {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	if on {
		if exe, err := os.Executable(); err == nil {
			k.SetStringValue("Snow", `"`+exe+`"`)
		}
	} else {
		k.DeleteValue("Snow")
	}
}

// ---------- оболочка ----------

func utf16(s string) uintptr {
	p, _ := syscall.UTF16PtrFromString(s)
	return uintptr(unsafe.Pointer(p))
}

func openInEditor(path string) {
	pShellExecute.Call(0, utf16("open"), utf16("notepad.exe"), utf16(`"`+path+`"`), 0, 1)
}

func showAbout() {
	// MB_YESNO | MB_ICONINFORMATION | MB_TOPMOST
	r, _, _ := pMessageBox.Call(0, utf16(aboutText+"\n\nОткрыть канал в Telegram?"), utf16("Об авторе"), 0x4|0x40|0x40000)
	if r == 6 { // IDYES
		pShellExecute.Call(0, utf16("open"), utf16(channelURL), 0, 0, 1)
	}
}

// ---------- трей ----------

func platformTray(onReady func()) {
	go func() {
		runtime.LockOSThread() // у трея свой поток с очередью сообщений
		systray.Run(onReady, func() {})
	}()
}

func platformFirstUpdate() {}
