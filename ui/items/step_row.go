package items

import (
	"coffer/internal/keychain"

	"github.com/xmhrnx/giode/v2"
)

func stepRow(s keychain.Step) giode.Element {
	mark, color, detail := "check", "theme.success", s.Detail
	if s.Err != nil {
		mark, color, detail = "x", "theme.danger", s.Err.Error()
	}

	return step(mark, color, s.Title, detail)
}
