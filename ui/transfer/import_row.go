package transfer

import (
	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

func importRow(sp *vault.Space, replacing bool) giode.Element {
	tagText, tagColor := "new", "theme.success"
	if replacing {
		tagText, tagColor = "replaces yours", "theme.warning"
	}
	return profileEntry(sp, tagText, tagColor)
}
