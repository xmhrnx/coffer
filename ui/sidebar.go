package ui

import (
	"fmt"

	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

// sidebar lists the vault's apps with a search field and a button to
// add one.
type sidebar struct {
	root          *Root
	search        *giode.InputElement
	add           *iconButton
	list          *giode.ScrollElement
	newApp        *pillButton
	fromRepos     *iconButton
	fromReposWide *pillButton
	globals       *giode.PressableElement
	conns         *iconButton
	spaces        *spaceSwitcher
	gIssues       *giode.TooltipElement
}

func newSidebar(r *Root) *sidebar {
	s := &sidebar{root: r}
	s.search = giode.Input.Text("Search apps", giode.Styles{
		Background: "transparent", BorderColor: "transparent", Color: "theme.text", FontSize: 13,
		Padding: giode.SymmetricInset(4, 7),
	})
	s.add = newIconButton("plus", "New app (⌘N)").handle(func() { r.appDlg.openNew() })
	s.newApp = newPillButton("New app", "plus", toneQuiet).handle(func() { r.appDlg.openNew() })
	s.fromRepos = newIconButton("git-branch", "Add apps from GitHub or GitLab").handle(func() { r.repoDlg.open() })
	s.fromReposWide = newPillButton("From GitHub or GitLab", "git-branch", toneQuiet).handle(func() { r.repoDlg.open() })
	s.globals = giode.Pressable(s.globalsRow).Label("Globals").OnPrimaryClick(func(giode.ClickEvent) { r.selectApp(vault.GlobalsID) })
	s.conns = newIconButton("settings", "Settings").handle(func() { r.settingsDlg.open("") })
	s.spaces = newSpaceSwitcher(r)
	s.gIssues = giode.Tooltip(issueDot(), "", giode.Styles{FontSize: 12})
	s.list = giode.Scroll(s.rows, giode.Styles{ScrollBar: giode.ScrollBar{Width: 4, AutoHide: true, ThumbColor: "theme.border"}})

	return s
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}

	return fmt.Sprintf("%d %ss", n, word)
}
