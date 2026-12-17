package ui

import (
	"coffer/internal/vault"
	"coffer/ui/controls"
	"coffer/ui/platform"

	"github.com/xmhrnx/giode/v2"
)

// sidebar lists the vault's apps with a search field and a button to
// add one.
type sidebar struct {
	root          *Root
	search        *giode.InputElement
	apps          []*vault.App
	add           *controls.IconButton
	list          *giode.LazyListElement
	newApp        *controls.Pill
	fromRepos     *controls.IconButton
	fromReposWide *controls.Pill
	globals       *giode.PressableElement
	conns         *controls.IconButton
	update        *controls.Pill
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

func (s *sidebar) view() giode.Element {
	switch {
	case s.root.updates.transfer != nil:
		s.update.Set("Downloading…", "download")
	case s.root.updates.ready != nil:
		s.update.Set("Ready to install", "download")
	default:
		s.update.Set("Update available", "download")
	}
	var lock giode.Element
	if !platform.OverlayTitleBar {
		lock = s.root.frame.lock
	}

	return s.navigation(lock)
}
