//go:build darwin

package platform

/*
#cgo CFLAGS: -fmodules -fobjc-arc -x objective-c
#include <stdint.h>
#include <malloc/malloc.h>
#cgo LDFLAGS: -framework QuartzCore

void cofferNativeWindowButtons(uintptr_t view);
*/
import "C"

// ShowWindowButtons keeps the system's window buttons on the window
// whose view is view, over the content that runs under the title bar.
func ShowWindowButtons(view uintptr) {
	if view != 0 {
		C.cofferNativeWindowButtons(C.uintptr_t(view))
	}
}

// ReleaseUnusedMemory asks the system allocator to give back unused pages
// from native allocations, which are outside the Go runtime budget.
func ReleaseUnusedMemory() { C.malloc_zone_pressure_relief(nil, 0) }
