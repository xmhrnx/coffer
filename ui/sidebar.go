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
	s.search = giode.Input.Text("Search apps", giode.Styles{
		Background: "transparent", BorderColor: "transparent", Color: "theme.text", FontSize: 13,
		Padding: giode.SymmetricInset(4, 7),
	})
	s.add = controls.NewIconButton("plus", "New app ("+platform.Shortcut("N")+")").Handle(func() { r.appDlg.openNew() })
	s.newApp = controls.NewPill("New app", "plus", controls.Quiet).Handle(func() { r.appDlg.openNew() })
	s.fromRepos = controls.NewIconButton("git-branch", "Add apps from GitHub or GitLab").Handle(func() { r.repoDlg.open() })
	s.fromReposWide = controls.NewPill("From GitHub or GitLab", "git-branch", controls.Quiet).Handle(func() { r.repoDlg.open() })
	s.globals = giode.Pressable(s.globalsRow).Label("Globals").OnPrimaryClick(func(giode.ClickEvent) { r.selectApp(vault.GlobalsID) })
	s.conns = controls.NewIconButton("settings", "Settings").Handle(func() { r.settingsDlg.open("") })
	s.spaces = newSpaceSwitcher(r)
	s.gIssues = giode.Tooltip(controls.IssueDot(), "", giode.Styles{FontSize: 12})
	s.list = giode.Scroll(s.rows, giode.Styles{ScrollBar: giode.ScrollBar{Width: 4, AutoHide: true, ThumbColor: "theme.border"}})

	return s
}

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
