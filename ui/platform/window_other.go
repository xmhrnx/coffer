//go:build !darwin

package platform

// ShowWindowButtons is unnecessary with a system-managed title bar.
func ShowWindowButtons(uintptr) {}
