package ui

import (
	"fmt"
	"strings"

	"coffer/ui/navigation"

	"github.com/xmhrnx/giode/v2"
)

// spaceSwitcher shows the current profile at the top of the sidebar and
// opens a menu to switch profiles, manage them and move the vault.
type spaceSwitcher struct {
	root    *Root
	menu    *giode.MenuElement
	trigger giode.Element
	built   string // the profiles the menu was last built for
}

func newSpaceSwitcher(r *Root) *spaceSwitcher {
	s := &spaceSwitcher{root: r}
	s.menu = giode.Menu(giode.Styles{Background: "theme.raised", BorderRadius: 10}).HoverColor("theme.hover")
	s.trigger = s.menu.Trigger(giode.Pressable(s.face).Label("Switch profile"))

	return s
}

func (s *spaceSwitcher) view() giode.Element {
	s.rebuild()
	return s.trigger
}

// rebuild refills the menu when the profiles change.
func (s *spaceSwitcher) rebuild() {
	r := s.root

	var sig strings.Builder
	for _, sp := range r.all.Spaces {
		fmt.Fprintf(&sig, "%s=%s;", sp.ID, sp.Name)
	}

	if sig.String() == s.built {
		return
	}

	s.built = sig.String()
	m := s.menu.Clear()

	for _, sp := range r.all.Spaces {
		id := sp.ID
		m.RadioItem(sp.Name, func() bool { return r.data != nil && r.data.ID == id }, func() { r.switchSpace(id) })
	}

	m.Separator().
		Item("New profile…", func() { r.spaceDlg.openNew() }).
		Item("Edit this profile…", func() { r.spaceDlg.openEdit(r.data) }).
		Separator().
		Item("Export…", func() { r.exportDlg.open() }).
		Item("Import…", func() { r.importDlg.open() })
}

func (s *spaceSwitcher) face(p giode.PressState) giode.Element {
	return navigation.Switcher(p, s.root.data, len(s.root.all.Spaces), s.menu.Opened())
}
