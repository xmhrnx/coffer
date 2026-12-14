package controls

import (
	"time"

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

func (b *Pill) content(s giode.PressState) giode.Element {
	st := giode.Styles{
		Align:        "center",
		Gap:          6,
		BorderRadius: 8,
		Padding:      giode.SymmetricInset(10, 6),
		FontSize:     12.5,
		FontWeight:   giode.FontWeightMedium,
		Cursor:       "pointer",
		Transition:   giode.StyleTransition{Duration: 120 * time.Millisecond},
	}
	if b.big {
		st.Padding = giode.SymmetricInset(16, 10)
		st.FontSize = 14
		st.BorderRadius = 10
	}

	switch b.tone {
	case Primary:
		st.Background = "theme.primary"

		st.Color = "theme.onprimary"
		if s.Hovered {
			st.Background = giode.Mix("#ffffff", "theme.primary", 0.12)
		}

		if s.Pressed {
			st.Background = giode.Mix("#000000", "theme.primary", 0.15)
		}
	case Danger:
		st.Color = "theme.danger"
		st.BorderWidth = 1

		st.BorderColor = giode.Mix("theme.danger", "theme.surface", 0.35)
		if s.Hovered {
			st.Background = giode.Mix("theme.danger", "theme.surface", 0.12)
		}
	default:
		st.Color = "theme.text"
		st.BorderWidth = 1
		st.BorderColor = "theme.border"

		st.Background = "theme.raised"
		if s.Hovered {
			st.Background = "theme.hover"
		}

		if s.Pressed {
			st.Background = "theme.selected"
		}
	}

	if b.disabled {
		st.Opacity = 0.45
		st.Cursor = giode.CursorDefault
	}

	size := 14
	if b.big {
		size = 17
	}

	return b.buttonFace(st, size)
}
