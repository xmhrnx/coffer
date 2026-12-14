package controls

import (
	"coffer/ui/theme"

	"github.com/xmhrnx/giode/v2"
)

// Swatches lets the user pick one of the accent colors for the given owner.
func Swatches(owner any, color *int) giode.Element {
	kids := make([]giode.Element, len(theme.Accents))
	for i := range theme.Accents {
		kids[i] = giode.Keyed(owner, i, func() *giode.PressableElement {
			return Choice(func(s giode.PressState) giode.Element {
				return swatch(i, *color == i, s.Hovered)
			}, func(giode.ClickEvent) { *color = i })
		})
	}

	return colorChoices(kids)
}
