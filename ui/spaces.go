package ui

import (
	"coffer/internal/vault"
	"fmt"
	"strings"

	"gioui.org/layout"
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
	r := s.root
	sp := r.data

	bg := "theme.raised"
	if p.Hovered || s.menu.Opened() {
		bg = "theme.hover"
	}

	sub := plural(len(sp.Apps), "app")
	if n := len(r.all.Spaces); n > 1 {
		sub += fmt.Sprintf(" · %d profiles", n)
	}

	return giode.Row(giode.Styles{
		Width: -1, Align: giode.AlignCenter, Gap: 10, Wrap: giode.WrapNoWrap, Padding: giode.SymmetricInset(10, 8),
		BorderRadius: 10, Background: bg, BorderWidth: 1, BorderColor: "theme.border", Cursor: giode.CursorPointer,
	},
		avatar(sp.Name, sp.Color, 28),
		giode.Stack(giode.Styles{FlexGrow: 1, Gap: 1},
			giode.Text(sp.Name, giode.Styles{
				Color: "theme.text", FontSize: 13.5, FontWeight: giode.FontWeightSemiBold,
				MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis,
			}),
			giode.Text(sub, giode.Styles{Color: "theme.faint", FontSize: 11}),
		),
		icon("chevrons-up-down", 15, "theme.faint"),
	)
}

// spaceDialog creates a profile or renames, recolors or deletes one.
type spaceDialog struct {
	root    *Root
	isOpen  bool
	dialog  *giode.DialogElement
	editing *vault.Space // nil when creating
	color   int
	err     string

	name   *giode.InputElement
	remove *pillButton
	cancel *pillButton
	save   *pillButton
}

func newSpaceDialog(r *Root) *spaceDialog {
	d := &spaceDialog{root: r}
	d.name = giode.Input.Text("Work, a client's name…", fieldStyles).Submit(func(string) { d.commit() })
	d.remove = newPillButton("Delete profile", "trash", toneDanger).large().handle(d.askRemove)
	d.cancel = newPillButton("Cancel", "", toneQuiet).large().handle(d.close)
	d.save = newPillButton("Create profile", "check", tonePrimary).large().handle(d.commit)
	d.dialog = giode.Dialog(&d.isOpen, d.content, dialogPanel.With(giode.Styles{Width: 440})).Padding(giode.UniformInset(24))

	return d
}

func (d *spaceDialog) openNew() {
	d.editing, d.err = nil, ""
	d.color = len(d.root.all.Spaces) % len(accents)
	d.name.SetText("")
	d.save.set("Create profile", "check")
	d.isOpen = true
	d.name.Focus()
}

func (d *spaceDialog) openEdit(sp *vault.Space) {
	d.editing, d.err = sp, ""
	d.color = sp.Color
	d.name.SetText(sp.Name)
	d.save.set("Save changes", "check")
	d.isOpen = true
	d.name.Focus()
}

func (d *spaceDialog) close() { d.isOpen = false }

// Layout lays the dialog out; it paints over the window while open.
func (d *spaceDialog) Layout(gtx layout.Context) layout.Dimensions { return d.dialog.Layout(gtx) }

func (d *spaceDialog) commit() {
	r := d.root

	name := strings.TrimSpace(d.name.Text())
	if name == "" {
		d.err = "Give the profile a name."
		return
	}

	for _, sp := range r.all.Spaces {
		if sp != d.editing && strings.EqualFold(sp.Name, name) {
			d.err = "There's already a profile called " + sp.Name + "."
			return
		}
	}

	if sp := d.editing; sp != nil {
		oldName, oldColor := sp.Name, sp.Color
		sp.Name, sp.Color = name, d.color
		if r.save() {
			d.close()
		} else {
			sp.Name, sp.Color = oldName, oldColor
		}

		return
	}

	sp := vault.NewSpace(name, d.color)

	if r.updateProfiles(func(data *vault.Data) {
		data.Spaces = append(data.Spaces, sp)
		data.Current = sp.ID
	}) {
		d.close()
	}
}

func (d *spaceDialog) askRemove() {
	r, sp := d.root, d.editing
	if sp == nil {
		return
	}

	d.close()
	r.confirm.ask("Delete the "+sp.Name+" profile?",
		fmt.Sprintf("Its %s, globals and GitHub and GitLab connections are removed from the vault. This can't be undone; export it first to keep a copy.",
			plural(len(sp.Apps), "app")),
		"Delete profile", func() {
			giode.AfterLayout(func() {
				if len(r.all.Spaces) > 1 && r.updateProfiles(func(data *vault.Data) { data.RemoveSpace(sp.ID) }) {
					r.toasts.Show(giode.ToastInfo, sp.Name+" deleted")
				}
			})
		})
}

func (d *spaceDialog) content() giode.Element {
	title, sub := "New profile", "Its own apps, globals and connections, kept apart from your other profiles."
	if d.editing != nil {
		title, sub = "Edit profile", d.editing.Name
	}

	kids := []giode.Element{
		dialogHeader("users", accentFor(d.color).from, title, sub),
		formField("Name", d.name),
		formField("Color", swatches(d, &d.color)),
	}
	if d.err != "" {
		kids = append(kids, giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter},
			icon("alert", 14, "theme.danger"), giode.Text(d.err, giode.Styles{Color: "theme.danger", FontSize: 12.5})))
	}

	buttons := []giode.Element{giode.Box(giode.Styles{FlexGrow: 1})}
	if d.editing != nil && len(d.root.all.Spaces) > 1 {
		buttons = []giode.Element{d.remove, giode.Box(giode.Styles{FlexGrow: 1})}
	}

	buttons = append(buttons, d.cancel, d.save)
	kids = append(kids, giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Gap: 8, Margin: giode.Inset{Top: 4}, Wrap: giode.WrapNoWrap}, buttons...))

	return giode.Stack(giode.Styles{Gap: 16, Width: -1}, kids...)
}

// swatches lets the user pick one of the accent colors into color; owner
// keys the swatches' state.
func swatches(owner any, color *int) giode.Element {
	kids := make([]giode.Element, len(accents))
	for i := range accents {
		kids[i] = giode.Keyed(owner, i, func() *giode.PressableElement {
			return giode.Pressable(func(s giode.PressState) giode.Element {
				ring := "transparent"
				if *color == i {
					ring = "theme.text"
				} else if s.Hovered {
					ring = "theme.border"
				}

				return giode.Box(giode.Styles{Padding: giode.UniformInset(3), BorderRadius: 99, BorderWidth: 2, BorderColor: ring, Cursor: giode.CursorPointer},
					giode.Box(giode.Styles{Width: 24, Height: 24, BorderRadius: 12, BackgroundGradient: accents[i].gradient(135)}))
			}).OnPrimaryClick(func(giode.ClickEvent) { *color = i })
		})
	}

	return giode.Row(giode.Styles{Gap: 6}, kids...)
}
