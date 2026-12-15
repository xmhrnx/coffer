//go:build !darwin && (!linux || !cgo)

package platform

// ReleaseUnusedMemory is a no-op where Coffer uses only runtime scavenging.
func ReleaseUnusedMemory() {}
