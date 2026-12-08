//go:build !darwin

package platform

// NativeWindowButtons reports whether ShowWindowButtons puts the
// system's own close, minimize and zoom buttons on the window.
const NativeWindowButtons = false

// ShowWindowButtons does nothing here: the window keeps the buttons
// Coffer's title bar draws.
func ShowWindowButtons(uintptr) {}
