package controls

import (
	"github.com/xmhrnx/giode/v2"
)

// Tone is a pill button's color role.
type Tone int

const (
	Quiet   Tone = iota // outlined, for secondary actions
	Primary             // filled with the accent
	Danger              // red text, for deleting
)

// Pill is a compact rounded button with an optional icon. Its
// label, icon and handler may change from frame to frame.
type Pill struct {
	*giode.PressableElement
	label    string
	icon     string
	tone     Tone
	big      bool
	disabled bool
	onClick  func()
}

func NewPill(label, iconName string, t Tone) *Pill {
	b := &Pill{label: label, icon: iconName, tone: t}
	b.PressableElement = giode.Pressable(b.content).OnPrimaryClick(func(giode.ClickEvent) {
		if b.onClick != nil && !b.disabled {
			b.onClick()
		}
	})
	b.Label(label)

	return b
}

// Set updates the label and icon, returning b for laying out.
func (b *Pill) Set(label, iconName string) *Pill {
	b.label, b.icon = label, iconName
	b.Label(label)
	return b
}

func (b *Pill) Handle(fn func()) *Pill {
	b.onClick = fn
	return b
}

func (b *Pill) Large() *Pill {
	b.big = true
	return b
}

func (b *Pill) SetDisabled(v bool) *Pill {
	b.disabled = v
	b.Disabled(v)

	return b
}
