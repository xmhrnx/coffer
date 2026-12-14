package transfer

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"
)

func FilePicker(s giode.PressState, name string, size int, picked bool) giode.Element {
	border := "theme.border"
	if s.Hovered {
		border = "theme.primary"
	}

	return picker(border, name, fmt.Sprintf("%.1f KB", float64(size)/1024), picked)
}
