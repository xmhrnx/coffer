package navigation

import (
	"fmt"
	"strings"
	"time"

	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

func AppRow(s giode.PressState, a *vault.App, sp *vault.Space, selected bool, tip *giode.TooltipElement) giode.Element {
	bg := ""

	switch {
	case selected:
		bg = "theme.selected"
	case s.Hovered:
		bg = "theme.hover"
	}

	sub := a.BundleID
	if sub == "" {
		sub = fmt.Sprintf("%d items", len(a.Items))
	}

	issues := sp.Issues(a, time.Now())
	if len(issues) > 0 {
		tip.SetContent(strings.Join(issues, "\n"))
	}
	return appEntry(a, bg, sub, len(issues) > 0, tip)
}
