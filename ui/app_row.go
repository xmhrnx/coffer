package ui

import (
	"coffer/internal/vault"
	"coffer/ui/navigation"

	"github.com/xmhrnx/giode/v2"
)

// appRow is one app in the sidebar.
type appRow struct {
	*giode.PressableElement
	root     *Root
	app      *vault.App
	selected bool
	issues   *giode.TooltipElement
}

func newAppRow(r *Root) *appRow {
	row := &appRow{root: r}
	row.bindControls()
	return row
}

func (row *appRow) onPress(giode.ClickEvent) {
	if row.app != nil {
		row.root.selectApp(row.app.ID)
	}
}

// with points the row at a, for this frame.
func (row *appRow) with(a *vault.App, selected bool) *appRow {
	row.app, row.selected = a, selected
	row.Label(a.Name)

	return row
}

func (row *appRow) content(s giode.PressState) giode.Element {
	return navigation.AppRow(s, row.app, row.root.data, row.selected, row.issues)
}
