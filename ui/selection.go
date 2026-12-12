package ui

import (
	"path/filepath"
	"slices"
	"strings"

	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

// FilesDropped opens a dropped export for importing, or adds a dropped
// file to the selected app.
func (r *Root) FilesDropped(paths []string) {
	if r.data == nil || len(paths) == 0 {
		return
	}

	if strings.EqualFold(filepath.Ext(paths[0]), vault.ExportExt) {
		r.importDlg.openPath(paths[0])
		return
	}

	if a := r.selected(); a != nil {
		r.itemDlg.openWithPath(a, paths[0])
	}
}

// switchSpace shows the profile with id.
func (r *Root) switchSpace(id string) {
	sp := r.all.FindSpace(id)
	if sp == nil || sp == r.data {
		return
	}

	r.updateProfiles(func(data *vault.Data) { data.Current = sp.ID })
}

// updateProfiles stages changes to the profile list and selection. The callback
// may replace profiles, but must not edit the contents of existing ones.
func (r *Root) updateProfiles(change func(*vault.Data)) bool {
	before := *r.all
	r.all.Spaces = slices.Clone(before.Spaces)
	change(r.all)
	if !r.save() {
		*r.all = before
		return false
	}
	r.data = r.all.CurrentSpace()
	r.sidebar.search.SetText("")
	r.selectFirst()
	r.detail.reset()
	return true
}

// save writes the vault, reporting a failure.
func (r *Root) save() bool {
	if err := r.store.Save(r.all); err != nil {
		r.toasts.Show(giode.ToastError, "Couldn't save: "+err.Error())
		return false
	}

	return true
}

func (r *Root) selected() *vault.App {
	if r.data == nil {
		return nil
	}

	return r.data.FindApp(r.selectedID)
}

func (r *Root) selectApp(id string) {
	if r.selectedID != id {
		r.detail.reset()
	}

	r.selectedID = id
}

func (r *Root) selectFirst() {
	r.selectedID = ""
	if apps := r.data.SortedApps(""); len(apps) > 0 {
		r.selectedID = apps[0].ID
	}
}

// deleteApp asks, then removes the app and everything it holds.
func (r *Root) deleteApp(a *vault.App) {
	r.confirm.Ask("Delete "+a.Name+"?",
		"Its profiles, certificates, keys and passwords are removed from the vault. This can't be undone.",
		"Delete app", func() {
			apps := slices.Clone(r.data.Apps)
			r.data.RemoveApp(a.ID)
			if !r.save() {
				r.data.Apps = apps
				return
			}

			r.selectFirst()
			r.toasts.Show(giode.ToastInfo, a.Name+" deleted")
		})
}

// deleteItem asks, then removes one item from an app.
func (r *Root) deleteItem(a *vault.App, it *vault.Item) {
	r.confirm.Ask("Delete "+it.Name+"?", "It's removed from "+a.Name+". This can't be undone.", "Delete", func() {
		giode.AfterLayout(func() {
			items := slices.Clone(a.Items)
			a.RemoveItem(it.ID)
			if !r.save() {
				a.Items = items
			}
		})
	})
}
