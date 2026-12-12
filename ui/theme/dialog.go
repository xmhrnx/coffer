package theme

import (
	"github.com/xmhrnx/giode/v2"
)

// DialogPanel is the shared look of Coffer's dialogs.
var DialogPanel = giode.Styles{
	Background:   "theme.surface",
	BorderRadius: 16,
	BorderWidth:  1,
	BorderColor:  "theme.border",
	Width:        460,
	BoxShadow:    giode.BoxShadow{Y: 24, Blur: 64, Color: "#00000080"},
}
