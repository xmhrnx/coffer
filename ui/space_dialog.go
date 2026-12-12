package ui

import (
	"fmt"
	"strings"

	"coffer/internal/vault"
	"coffer/ui/controls"
	"coffer/ui/format"
	"coffer/ui/navigation"
	"coffer/ui/theme"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
)

// spaceDialog creates a profile or renames, recolors or deletes one.
type spaceDialog struct {
	root    *Root
	isOpen  bool
	dialog  *giode.DialogElement
	editing *vault.Space // nil when creating
	color   int
	err     string

	name   *giode.InputElement
	remove *controls.Pill
	cancel *controls.Pill
	save   *controls.Pill
}

func newSpaceDialog(r *Root) *spaceDialog {
	d := &spaceDialog{root: r}
	d.name = giode.Input.Text("Work, a client's name…", theme.Field).Submit(func(string) { d.commit() })
	d.remove = controls.NewPill("Delete profile", "trash", controls.Danger).Large().Handle(d.askRemove)
	d.cancel = controls.NewPill("Cancel", "", controls.Quiet).Large().Handle(d.close)
	d.save = controls.NewPill("Create profile", "check", controls.Primary).Large().Handle(d.commit)
	d.dialog = giode.Dialog(&d.isOpen, d.content, theme.DialogPanel.With(giode.Styles{Width: 440})).Padding(giode.UniformInset(24))

	return d
}

func (d *spaceDialog) openNew() {
	d.editing, d.err = nil, ""
	d.color = len(d.root.all.Spaces) % len(theme.Accents)
	d.name.SetText("")
	d.save.Set("Create profile", "check")
	d.isOpen = true
	d.name.Focus()
}

func (d *spaceDialog) openEdit(sp *vault.Space) {
	d.editing, d.err = sp, ""
	d.color = sp.Color
	d.name.SetText(sp.Name)
	d.save.Set("Save changes", "check")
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
	r.confirm.Ask("Delete the "+sp.Name+" profile?",
		fmt.Sprintf("Its %s, globals and GitHub and GitLab connections are removed from the vault. This can't be undone; export it first to keep a copy.",
			format.Count(len(sp.Apps), "app")),
		"Delete profile", func() {
			giode.AfterLayout(func() {
				if len(r.all.Spaces) > 1 && r.updateProfiles(func(data *vault.Data) { data.RemoveSpace(sp.ID) }) {
					r.toasts.Show(giode.ToastInfo, sp.Name+" deleted")
				}
			})
		})
}

func (d *spaceDialog) content() giode.Element {

	return navigation.ProfileEditor{
		Editing:   d.editing,
		CanDelete: d.editing != nil && len(d.root.all.Spaces) > 1,
		Color:     d.color,
		Name:      d.name,
		Swatches:  controls.Swatches(d, &d.color),
		Remove:    d.remove,
		Cancel:    d.cancel,
		Save:      d.save,
		Err:       d.err,
	}.View()
}
