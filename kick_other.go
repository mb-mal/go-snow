//go:build !windows

package main

// kickOverlay: вне Windows пересоздание окна не требуется — залипание не
// воспроизводилось, а платформенные окна устроены иначе.
func kickOverlay() {}
