package settings

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
)

func service(name, help, state string, fields giode.Element, test giode.Element) giode.Element {
	color := "theme.muted"

	switch {
	case strings.HasPrefix(state, "✓"):
		color = "theme.success"
	case strings.HasPrefix(state, "✗"):
		color = "theme.danger"
	}

	return serviceCard(name, help, state, color, fields, test)
}
