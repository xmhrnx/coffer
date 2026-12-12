package ui

import (
	"coffer/ui/controls"
	"coffer/ui/platform"

	"github.com/xmhrnx/giode/v2"
)

// windowFrame owns the accent line and the optional macOS title strip.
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
	f.lock = controls.NewIconButton("lock", "Lock now ("+platform.Shortcut("L")+")").Handle(r.lockSoon)
	if !platform.OverlayTitleBar {
		return f
	}
	f.bar = giode.TitleBar(r.app, "Coffer", f.styles()).
		Variant(giode.TitleBarMac).
		TitlePlacement(giode.TitleBarTitleCenter).
		Trailing(unlockedOnly{r, f.lock}).
		Hide(giode.TitleBarMinimize, giode.TitleBarMaximize, giode.TitleBarClose)

	return f
}

func (f *windowFrame) styles() giode.Styles {
	st := giode.Styles{
		Background: "theme.sidebar",
		Color:      "theme.muted",
		Height:     titleBarHeight,
		Padding:    giode.Inset{Left: windowButtonsWidth, Right: 6},
		FontSize:   13,
		FontWeight: giode.FontWeightSemiBold,
	}
	if f.root.app.Fullscreen() {
		st.Padding.Left = 12 // the system hides its buttons in full screen
	}

	return st
}

// showSystemButtons puts the system's window buttons on the window once
// it exists.
func (f *windowFrame) showSystemButtons() {
	if f.started {
		return
	}

	if view := f.root.app.NativeHandle(); view != 0 {
		f.started = true

		platform.ShowWindowButtons(view)
	}
}
