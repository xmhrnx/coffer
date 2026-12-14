package secrets

import (
	"github.com/xmhrnx/giode/v2"
)

func (p ChoiceRow) View() giode.Element {
	bg := ""

	switch {
	case p.Selected:
		bg = "theme.selected"
	case p.Hovered:
		bg = "theme.hover"
	}

	return p.entry(bg)
}
