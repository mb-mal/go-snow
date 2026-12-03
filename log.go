package main

// Журнал: %APPDATA%\Snow\snow.log — запуски, паники и рестарты watchdog'а.
// При автозапуске из реестра stderr не виден, поэтому всё важное пишем в файл.

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

var logMu sync.Mutex

func logPath() string {
	d, err := os.UserConfigDir()
	if err != nil {
		d = "."
	}
	return filepath.Join(d, "Snow", "snow.log")
}

func logLine(msg string) {
	logMu.Lock()
	defer logMu.Unlock()
	f, err := os.OpenFile(logPath(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s %s\n", time.Now().Format("2006-01-02 15:04:05"), msg)
}

// Паники — в журнал: иначе при автозапуске они исчезают вместе со stderr.
func logPanic() {
	if r := recover(); r != nil {
		logLine(fmt.Sprintf("panic: %v\n%s", r, debug.Stack()))
		panic(r)
	}
}

// recentRestarts — сколько рестартов записано за последние dur; защита от зацикливания.
func recentRestarts(dur time.Duration) int {
	b, err := os.ReadFile(logPath())
	if err != nil {
		return 0
	}
	n := 0
	cutoff := time.Now().Add(-dur)
	for _, line := range strings.Split(string(b), "\n") {
		if len(line) < 19 || !strings.Contains(line, "restarting") {
			continue
		}
		if t, err := time.ParseInLocation("2006-01-02 15:04:05", line[:19], time.Local); err == nil && t.After(cutoff) {
			n++
		}
	}
	return n
}
