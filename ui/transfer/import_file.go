package transfer

import (
	"github.com/xmhrnx/giode/v2"
)

func FilePicker(s giode.PressState, name string, size int, picked bool) giode.Element {
	border := "theme.border"
	if s.Hovered {
		border = "theme.primary"
	}

	return picker(border, name, size, picked)
}
