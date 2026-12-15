package ui

import (
	"runtime/debug"
	"time"

	"coffer/ui/platform"
)

// Keep room for Metal drawables, text rasterization and AppKit. This is a
// soft runtime budget. A large vault or scrypt can require more live memory.
const runtimeBudget = 48 << 20

// releaseMemory also returns unused pages in native allocators after the Go
// collector has run. Called off the UI thread, never during layout.
func releaseMemory() {
	debug.FreeOSMemory()
	platform.ReleaseUnusedMemory()
}

// An idle window stops drawing, so it may otherwise keep the high-water mark
// of a font scan, a large vault read or a burst of layouts. Debounce requests
// and never invalidate the window from the timer.
func (r *Root) trimWhenIdle() {
	const quiet = 2 * time.Second
	if r.trimTimer == nil {
		r.trimTimer = time.AfterFunc(quiet, releaseMemory)
	} else {
		r.trimTimer.Reset(quiet)
	}
}

// ConfigureMemory sets the desktop runtime budget without increasing an
// explicit, tighter GOMEMLIMIT.
func ConfigureMemory() {
	if debug.SetMemoryLimit(-1) > runtimeBudget {
		debug.SetMemoryLimit(runtimeBudget)
	}
}
