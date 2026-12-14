package ui

import (
	"coffer/internal/vault"
	"coffer/ui/controls"
	"coffer/ui/navigation"
	"coffer/ui/platform"

	"github.com/xmhrnx/giode/v2"
)

// sidebar lists the vault's apps with a search field and a button to
// add one.
type sidebar struct {
	root          *Root
	search        *giode.InputElement
	add           *controls.IconButton
	list          *giode.ScrollElement
	newApp        *controls.Pill
	fromRepos     *controls.IconButton
	fromReposWide *controls.Pill
	globals       *giode.PressableElement
	conns         *controls.IconButton
	spaces        *spaceSwitcher
	gIssues       *giode.TooltipElement
}

func newSidebar(r *Root) *sidebar {
	s := &sidebar{root: r}
	s.bindControls()
	s.spaces = newSpaceSwitcher(r)

	return s
}

func (s *sidebar) onAdd() { s.root.appDlg.openNew() }

func (s *sidebar) onFromRepos() { s.root.repoDlg.open() }

func (s *sidebar) onGlobals(giode.ClickEvent) { s.root.selectApp(vault.GlobalsID) }

func (s *sidebar) onConns() { s.root.settingsDlg.open("") }

func (s *sidebar) globalsRow(p giode.PressState) giode.Element {
	return navigation.GlobalsRow(p, s.root.data, s.root.selectedID == vault.GlobalsID, s.gIssues)
}

func (s *sidebar) view() giode.Element {
	var lock giode.Element
	if !platform.OverlayTitleBar {
		lock = s.root.frame.lock
	}

	return navigation.Sidebar{
		Lock:      lock,
		Count:     len(s.root.data.Apps),
		Spaces:    s.spaces.view(),
		Search:    s.search,
		Globals:   s.globals,
		FromRepos: s.fromRepos,
		Add:       s.add,
		List:      s.list,
		Settings:  s.conns,
	}.View()
}
