package ui

import (
	"gioui.org/layout"
	"github.com/xmhrnx/giode"
)

// windowFrame replaces the system's title bar: Mac-style window buttons
// on Coffer's sidebar color, the open app's name, and a thin line under
// it in that app's colors, so the frame follows whichever app is open.
type windowFrame struct {
	root *Root
	bar  *giode.TitleBarElement
	lock *iconButton
}

func newWindowFrame(r *Root) *windowFrame {
	f := &windowFrame{root: r}
	f.lock = newIconButton("lock", "Lock now (⌘L)").handle(r.lockSoon)
	f.bar = giode.TitleBar(r.app, "Coffer", giode.Styles{
		Background: "theme.sidebar",
		Color:      "theme.muted",
		Height:     40,
		FontSize:   13,
		FontWeight: giode.FontWeightSemiBold,
	}).Variant(giode.TitleBarMac).
		Icon(icon("shield", 15, "theme.primary")).
		Trailing(unlockedOnly{r, f.lock})

	return f
}

// unlockedOnly lays out el only while the vault is open.
type unlockedOnly struct {
	root *Root
	el   giode.Element
}

func (u unlockedOnly) Layout(gtx layout.Context) layout.Dimensions {
	if u.root.data == nil {
		return layout.Dimensions{}
	}

	return u.el.Layout(gtx)
}

func (f *windowFrame) view() giode.Element {
	r := f.root

	var line *giode.LinearGradient

	title := "Coffer"

	switch a := r.selected(); {
	case r.data == nil:
		title = "Coffer — Locked"
	case a != nil:
		title = "Coffer — " + a.Name
		line = giode.Linear(90, accentFor(a.Color).from, accentFor(a.Color).to)
	}

	f.bar.Title(title)

	return giode.Stack(giode.Styles{Width: -1},
		f.bar,
		giode.Box(giode.Styles{Width: -1, Height: 2, BackgroundGradient: line, Background: "theme.border"}),
	)
}
