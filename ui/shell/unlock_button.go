package shell

import (
	"github.com/xmhrnx/giode/v2"
)

func UnlockButton(s giode.PressState, method string, waiting bool) giode.Element {
	bg := "theme.primary"
	if s.Hovered {
		bg = giode.Mix("#ffffff", "theme.primary", 0.12)
	}

	label := "Unlock with " + method

	if waiting {
		label = "Waiting for you…"
	}

	return unlockFace(bg, label)
}
