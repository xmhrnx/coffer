package ui

import (
	"github.com/xmhrnx/giode"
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
	b.PressableElement.Label(label)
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
	b.PressableElement.Disabled(v)
	return b
}

func (b *pillButton) content(s giode.PressState) giode.Element {
	st := giode.Styles{
		Align:        giode.AlignCenter,
		Gap:          6,
		BorderRadius: 8,
		Padding:      giode.SymmetricInset(10, 6),
		FontSize:     12.5,
		FontWeight:   giode.FontWeightMedium,
		Cursor:       giode.CursorPointer,
		Transition:   giode.StyleTransition{Duration: 120e6},
	}
	if b.big {
		st.Padding = giode.SymmetricInset(16, 10)
		st.FontSize = 14
		st.BorderRadius = 10
	}
	switch b.tone {
	case tonePrimary:
		st.Background = "theme.primary"
		st.Color = "theme.onprimary"
		if s.Hovered {
			st.Background = giode.Mix("#ffffff", "theme.primary", 0.12)
		}
		if s.Pressed {
			st.Background = giode.Mix("#000000", "theme.primary", 0.15)
		}
	case toneDanger:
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
	kids := []giode.Element{}
	if b.icon != "" {
		kids = append(kids, icon(b.icon, size, ""))
	}
	if b.label != "" {
		kids = append(kids, giode.Text(b.label))
	}
	return giode.Row(st, kids...)
}
