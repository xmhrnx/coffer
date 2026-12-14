package items

import (
	"github.com/xmhrnx/giode/v2"
)

func (d FilePicker) View() giode.Element {
	border := "theme.border"
	if d.Hovered {
		border = "theme.primary"
	}

	ks := Kinds[d.Kind]

	detail := ks.Label
	if d.Preview != nil && d.Preview.Detail != "" {
		detail = d.Preview.Detail
	}

	return d.picker(border, ks, detail)
}
