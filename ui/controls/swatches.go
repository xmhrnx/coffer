package controls

import (
	"coffer/ui/theme"

	"github.com/xmhrnx/giode/v2"
)

func Swatches(owner any, color *int) giode.Element {
	kids := make([]giode.Element, len(theme.Accents))
	for i := range theme.Accents {
		kids[i] = giode.Keyed(owner, i, func() *giode.PressableElement {
			return giode.Pressable(func(s giode.PressState) giode.Element {
				return swatch(i, *color == i, s.Hovered)
			}).OnPrimaryClick(func(giode.ClickEvent) { *color = i })
		})
	}

	return colorChoices(kids)
}
