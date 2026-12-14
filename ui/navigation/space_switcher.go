package navigation

import (
	"fmt"

	"coffer/internal/vault"
	"coffer/ui/format"

	"github.com/xmhrnx/giode/v2"
)

func Switcher(p giode.PressState, sp *vault.Space, count int, open bool) giode.Element {
	bg := "theme.raised"
	if p.Hovered || open {
		bg = "theme.hover"
	}

	sub := format.Count(len(sp.Apps), "app")
	if n := count; n > 1 {
		sub += fmt.Sprintf(" · %d profiles", n)
	}

	return switcherFace(sp, bg, sub)
}
