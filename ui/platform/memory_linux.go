//go:build linux && cgo

package platform

/*
#include <stdlib.h>
#ifdef __GLIBC__
#include <malloc.h>
#endif

static void cofferTrim(void) {
#ifdef __GLIBC__
 malloc_trim(0);
#endif
}
*/
import "C"

// ReleaseUnusedMemory releases free pages retained by graphics libraries.
func ReleaseUnusedMemory() { C.cofferTrim() }
