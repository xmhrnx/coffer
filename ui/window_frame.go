package ui

import (
	"coffer/ui/controls"
	"coffer/ui/platform"

	"github.com/xmhrnx/giode/v2"
)

// windowFrame is the strip under the system's title bar: the window
// content runs beneath it, so the macOS window buttons sit on Coffer's
// sidebar color, beside the open app's name and over a thin line in
// that app's colors. Where the system's buttons can't be shown, it
// draws Mac-style ones itself.
type windowFrame struct {
	root    *Root
	bar     *giode.TitleBarElement
	lock    *controls.IconButton
	started bool // the system's buttons were asked for
}

// titleBarHeight is the height of the macOS title bar, so the system's
// buttons are centered in the strip.
const titleBarHeight = 28

// windowButtonsWidth is the room the system's three buttons take at the
// strip's start.
const windowButtonsWidth = 78

func newWindowFrame(r *Root) *windowFrame {
	f := &windowFrame{root: r}
	f.lock = controls.NewIconButton("lock", "Lock now (⌘L)").Handle(r.lockSoon)
	f.bar = giode.TitleBar(r.app, "Coffer", f.styles()).
		Variant(giode.TitleBarMac).
		TitlePlacement(giode.TitleBarTitleCenter).
		Trailing(unlockedOnly{r, f.lock})

	if platform.NativeWindowButtons {
		f.bar.Hide(giode.TitleBarMinimize, giode.TitleBarMaximize, giode.TitleBarClose)
	} else {
		f.bar.Icon(controls.Icon("shield", 15, "theme.primary"))
	}

	return f
}

func (f *windowFrame) styles() giode.Styles {
	st := giode.Styles{
		Background: "theme.sidebar",
		Color:      "theme.muted",
		Height:     40,
		FontSize:   13,
		FontWeight: giode.FontWeightSemiBold,
	}
	if !platform.NativeWindowButtons {
		return st
	}

	st.Height = titleBarHeight
	st.Padding = giode.Inset{Left: windowButtonsWidth, Right: 6}

	if f.root.app.Fullscreen() {
		st.Padding.Left = 12 // the system hides its buttons in full screen
	}

	return st
}

// showSystemButtons puts the system's window buttons on the window once
// it exists.
func (f *windowFrame) showSystemButtons() {
	if f.started || !platform.NativeWindowButtons {
		return
	}

	if view := f.root.app.NativeHandle(); view != 0 {
		f.started = true

		platform.ShowWindowButtons(view)
	}
}
