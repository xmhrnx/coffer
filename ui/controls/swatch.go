package controls

import (
	"github.com/xmhrnx/giode/v2"
)

func swatch(i int, selected, hovered bool) giode.Element {
	ring := "transparent"
	if selected {
		ring = "theme.text"
	} else if hovered {
		ring = "theme.border"
	}

	return colorSample(i, ring)
}
