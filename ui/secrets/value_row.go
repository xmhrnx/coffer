package secrets

import (
	"github.com/xmhrnx/giode/v2"
)

type ChoiceRowProps struct {
	Hovered, Selected                bool
	Name, Field, Detail, Icon, Color string
}

func ChoiceRow(p ChoiceRowProps) giode.Element {
	bg := ""

	switch {
	case p.Selected:
		bg = "theme.selected"
	case p.Hovered:
		bg = "theme.hover"
	}

	return p.entry(bg)
}
