package controls

import (
	"github.com/xmhrnx/giode/v2"
)

// IconButton is a square, borderless button holding one icon, with a
// tooltip naming what it does.
type IconButton struct {
	*giode.TooltipElement
	press   *giode.PressableElement
	icon    string
	danger  bool
	onClick func()
}

func NewIconButton(iconName, tip string) *IconButton {
	b := &IconButton{icon: iconName}
	b.press = giode.Pressable(b.content).Label(tip).OnPrimaryClick(func(giode.ClickEvent) {
		if b.onClick != nil {
			b.onClick()
		}
	})
	b.TooltipElement = giode.Tooltip(b.press, tip, giode.Styles{FontSize: 12})

	return b
}

func (b *IconButton) Handle(fn func()) *IconButton {
	b.onClick = fn
	return b
}

// SetContent keeps the accessible label in sync with the tooltip.
func (b *IconButton) SetContent(label string) {
	b.press.Label(label)
	b.TooltipElement.SetContent(label)
}

func (b *IconButton) SetIcon(name string) *IconButton {
	b.icon = name
	return b
}

func (b *IconButton) Dangerous() *IconButton {
	b.danger = true
	return b
}

func (b *IconButton) content(s giode.PressState) giode.Element {
	color := "theme.muted"
	bg := ""

	if s.Hovered {
		color = "theme.text"
		bg = "theme.hover"

		if b.danger {
			color = "theme.danger"
		}
	}

	return b.iconFace(bg, color)
}
