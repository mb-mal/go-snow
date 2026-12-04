//go:build !windows

package main

// kickOverlay: вне Windows пересоздание окна не требуется — залипание не
// воспроизводилось, а платформенные окна устроены иначе.
func kickOverlay() {}

// windowHash: вне Windows отпечаток окна не снимаем — проверка кадров идёт по
// счётчику Draw.
func windowHash() uint64 { return 0 }
