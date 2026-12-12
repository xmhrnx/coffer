package ui

import (
	"fmt"
	"strings"

	"coffer/internal/vault"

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
