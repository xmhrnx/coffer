package ui

import (
	"coffer/internal/vault"
	"fmt"
	"strings"
	"time"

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
	orchard       *pillButton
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
	s.conns = newIconButton("settings", "Connections — this profile's GitHub & GitLab tokens").handle(func() { r.connDlg.open("") })
	s.orchard = newPillButton("Connect Orchard", "link", toneQuiet).handle(func() { r.orchardDlg.open() })
	s.spaces = newSpaceSwitcher(r)
	s.gIssues = giode.Tooltip(issueDot(), "", giode.Styles{FontSize: 12})
	s.list = giode.Scroll(s.rows, giode.Styles{ScrollBar: giode.ScrollBar{Width: 4, AutoHide: true, ThumbColor: "theme.border"}})

	return s
}

func (s *sidebar) view() giode.Element {
	r := s.root

	label := "Connect Orchard"
	if r.orchard.paired() {
		label = "Orchard connected"
	}
	return giode.Stack(giode.Styles{
		Width: 272, Background: "theme.sidebar", Padding: giode.Inset{Top: 14, Bottom: 14},
		BorderColor: "theme.border",
	},
		giode.Box(giode.Styles{Padding: giode.Inset{Left: 14, Right: 14, Bottom: 10}, Width: -1}, s.spaces.view()),
		giode.Box(giode.Styles{Padding: giode.SymmetricInset(14, 0), Width: -1},
			giode.Row(giode.Styles{
				Width: -1, Align: giode.AlignCenter, Gap: 6, Wrap: giode.WrapNoWrap,
				Background: "theme.field", BorderRadius: 9, BorderWidth: 1, BorderColor: "theme.border",
				Padding: giode.Inset{Left: 10, Right: 4},
			}, icon("search", 15, "theme.faint"), giode.Box(giode.Styles{FlexGrow: 1}, s.search)),
		),
		giode.Box(giode.Styles{Width: -1, Padding: giode.Inset{Left: 10, Right: 10, Top: 12}}, s.globals),
		giode.Row(giode.Styles{
			Width: -1, Align: giode.AlignCenter, Justify: giode.JustifySpaceBetween,
			Padding: giode.Inset{Left: 20, Right: 12, Top: 10, Bottom: 6},
		},
			giode.Text(fmt.Sprintf("Apps · %d", len(r.data.Apps)), labelText),
			giode.Row(giode.Styles{Gap: 2, Align: giode.AlignCenter}, s.fromRepos, s.add),
		),
		giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, s.list),
		giode.Box(giode.Styles{Width: -1, Padding: giode.Inset{Left: 14, Top: 8}}, s.orchard.set(label, "link")),
		s.footer(),
	)
}

func (s *sidebar) rows() giode.Element {
	r := s.root
	apps := r.data.SortedApps(s.search.Text())

	rows := make([]giode.Element, 0, len(apps)+1)
	for _, a := range apps {
		row := giode.Keyed(s, a.ID, func() *appRow { return newAppRow(r) })
		rows = append(rows, row.with(a, a.ID == r.selectedID))
	}

	if len(apps) == 0 {
		msg := "No apps yet"
		if s.search.Text() != "" {
			msg = "No apps match"
		}

		rows = append(rows, giode.Stack(giode.Styles{Width: -1, Align: giode.AlignCenter, Gap: 12, Padding: giode.UniformInset(24)},
			giode.Text(msg, mutedText),
			s.newApp,
			s.fromReposWide,
		))
	}

	return giode.Stack(giode.Styles{Width: -1, Gap: 2, Padding: giode.SymmetricInset(10, 2)}, rows...)
}

func (s *sidebar) footer() giode.Element {
	return giode.Row(giode.Styles{
		Width: -1, Align: giode.AlignCenter, Gap: 8, Margin: giode.Inset{Left: 14, Right: 14, Top: 10},
		Padding: giode.SymmetricInset(12, 10), BorderRadius: 10, Background: "theme.raised",
		BorderWidth: 1, BorderColor: "theme.border", Wrap: giode.WrapNoWrap,
	},
		icon("shield", 16, "theme.success"),
		giode.Stack(giode.Styles{Gap: 1, FlexGrow: 1},
			giode.Text("Vault unlocked", giode.Styles{Color: "theme.text", FontSize: 12.5, FontWeight: giode.FontWeightSemiBold}),
			giode.Text("AES-256 · key in Keychain", giode.Styles{Color: "theme.faint", FontSize: 11}),
		),
		s.conns,
	)
}

func (s *sidebar) globalsRow(p giode.PressState) giode.Element {
	r := s.root
	bg := ""

	switch {
	case r.selectedID == vault.GlobalsID:
		bg = "theme.selected"
	case p.Hovered:
		bg = "theme.hover"
	}

	g := r.data.Globals

	kids := []giode.Element{
		globalsTile(32),
		giode.Stack(giode.Styles{FlexGrow: 1, Gap: 2},
			giode.Text("Globals", giode.Styles{Color: "theme.text", FontSize: 13.5, FontWeight: giode.FontWeightSemiBold}),
			giode.Text(plural(len(g.Items), "item")+" · "+plural(len(g.Secrets), "secret"), giode.Styles{Color: "theme.muted", FontSize: 11.5}),
		),
	}
	if issues := r.data.Issues(g, time.Now()); len(issues) > 0 {
		s.gIssues.SetContent(strings.Join(issues, "\n"))
		kids = append(kids, s.gIssues)
	}

	return giode.Row(giode.Styles{
		Width: -1, Align: giode.AlignCenter, Gap: 11, Padding: giode.SymmetricInset(10, 8),
		BorderRadius: 9, Background: bg, Cursor: giode.CursorPointer, Wrap: giode.WrapNoWrap,
	}, kids...)
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}

	return fmt.Sprintf("%d %ss", n, word)
}
