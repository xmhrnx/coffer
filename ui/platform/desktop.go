package platform

import (
	"runtime"

	"github.com/xmhrnx/giode/v2"
)

// Only AppKit draws its window buttons over Coffer's own title strip.
// Windows and Linux keep the system caption, hit testing and resize borders.
const OverlayTitleBar = runtime.GOOS == "darwin"

// NativeFrame uses the theme variant on X11. Windows also supports
// caption, text and border colors and rounded corners through DWM.
func NativeFrame() giode.NativeFrame {
	return giode.NativeFrame{
		Appearance: giode.FrameAppearanceTheme,
		TitleBar:   "theme.sidebar",
		TitleText:  "theme.text",
		Border:     "theme.border",
		Corners:    giode.FrameCornersRound,
	}
}

func Shortcut(key string) string {
	if runtime.GOOS == "darwin" {
		return "⌘" + key
	}
	return "Ctrl+" + key
}

// UnlockHint describes the platform prompt. Linux's fprintd has no UI of its own.
func UnlockHint(method string) string {
	switch method {
	case "Windows Hello":
		return "Verify your identity with Windows Hello."
	case "your fingerprint":
		return "Touch the fingerprint reader with an enrolled finger."
	case "Touch ID":
		return "Use Touch ID or your Mac password"
	}
	return "Use " + method
}
