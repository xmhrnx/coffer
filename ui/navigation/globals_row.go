package navigation

import (
	"strings"
	"time"

	"coffer/internal/vault"
	"coffer/ui/format"

	"github.com/xmhrnx/giode/v2"
)

func GlobalsRow(p giode.PressState, sp *vault.Space, selected bool, tip *giode.TooltipElement) giode.Element {
	bg := ""

	switch {
	case selected:
		bg = "theme.selected"
	case p.Hovered:
		bg = "theme.hover"
	}

	g := sp.Globals

	issues := sp.Issues(g, time.Now())
	if len(issues) > 0 {
		tip.SetContent(strings.Join(issues, "\n"))
	}
	return globalEntry(bg, format.Count(len(g.Items), "item")+" · "+format.Count(len(g.Secrets), "secret"), len(issues) > 0, tip)
}
