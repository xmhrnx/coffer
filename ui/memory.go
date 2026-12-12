package ui

import (
	"runtime/debug"
)

// releaseMemory returns unused heap pages after locking the vault or
// hashing an export passphrase (scrypt uses 128 MB). Run off the UI thread.
func releaseMemory() { debug.FreeOSMemory() }
