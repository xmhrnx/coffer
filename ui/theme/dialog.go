package theme

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// Panel defines the shared appearance of Coffer dialogs.
func Panel(width int) giode.Styles {
	return giode.Styles{
		Background:   "theme.surface",
		BorderRadius: 16,
		BorderWidth:  1,
		BorderColor:  "theme.border",
		Width:        properties.Width(width),
		BoxShadow:    giode.BoxShadow{Y: 24, Blur: 64, Color: "#00000080"},
	}
}
