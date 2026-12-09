package ui

import "github.com/xmhrnx/giode/v2"

// iconButton is a square, borderless button holding one icon, with a
// tooltip naming what it does.
type iconButton struct {
	*giode.TooltipElement
	press   *giode.PressableElement
	icon    string
	danger  bool
	onClick func()
}

func newIconButton(iconName, tip string) *iconButton {
	b := &iconButton{icon: iconName}
	b.press = giode.Pressable(b.content).Label(tip).OnPrimaryClick(func(giode.ClickEvent) {
		if b.onClick != nil {
			b.onClick()
		}
	})
	b.TooltipElement = giode.Tooltip(b.press, tip, giode.Styles{FontSize: 12})

	return b
}

func (b *iconButton) handle(fn func()) *iconButton {
	b.onClick = fn
	return b
}

func (b *iconButton) setIcon(name string) *iconButton {
	b.icon = name
	return b
}

func (b *iconButton) dangerous() *iconButton {
	b.danger = true
	return b
}

func (b *iconButton) content(s giode.PressState) giode.Element {
	color := "theme.muted"
	bg := ""

	if s.Hovered {
		color = "theme.text"
		bg = "theme.hover"

		if b.danger {
			color = "theme.danger"
		}
	}

	return giode.Box(giode.Styles{
		Width: 30, Height: 30, BorderRadius: 8, Background: bg, Cursor: giode.CursorPointer,
		Align: giode.AlignCenter, Justify: giode.JustifyCenter,
	}, icon(b.icon, 16, color))
}
