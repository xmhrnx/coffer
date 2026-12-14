package repository

import (
	"github.com/xmhrnx/giode/v2"
)

func PrivacyIcon(private bool) giode.Element {
	name := "globe"
	if private {
		name = "lock"
	}
	return privacyGlyph(name)
}
