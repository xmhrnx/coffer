package ui

import (
	"github.com/xmhrnx/giode/v2"
)

// tone is a pill button's color role.
type tone int

const (
	toneQuiet   tone = iota // outlined, for secondary actions
	tonePrimary             // filled with the accent
	toneDanger              // red text, for deleting
)

// pillButton is a compact rounded button with an optional icon. Its
// label, icon and handler may change from frame to frame.
type pillButton struct {
	*giode.PressableElement
	label    string
	icon     string
	tone     tone
	big      bool
	disabled bool
	onClick  func()
}

func newPillButton(label, iconName string, t tone) *pillButton {
	b := &pillButton{label: label, icon: iconName, tone: t}
	b.PressableElement = giode.Pressable(b.content).OnPrimaryClick(func(giode.ClickEvent) {
		if b.onClick != nil && !b.disabled {
			b.onClick()
		}
	})
	b.Label(label)

	return b
}

// set updates the label and icon, returning b for laying out.
func (b *pillButton) set(label, iconName string) *pillButton {
	b.label, b.icon = label, iconName
	return b
}

func (b *pillButton) handle(fn func()) *pillButton {
	b.onClick = fn
	return b
}

func (b *pillButton) large() *pillButton {
	b.big = true
	return b
}

func (b *pillButton) setDisabled(v bool) *pillButton {
	b.disabled = v
	b.Disabled(v)

	return b
}
