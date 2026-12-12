package ui

import (
	"time"

	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

// section groups an app's items of some kinds under a heading.
type section struct {
	title string
	kinds []vault.Kind
}

var sections = []section{
	{"Provisioning profiles", []vault.Kind{vault.KindProfile}},
	{"Certificates", []vault.Kind{vault.KindP12, vault.KindCertificate}},
	{"App Store Connect keys", []vault.Kind{vault.KindAPIKey}},
	{"Passwords & files", []vault.Kind{vault.KindSecret, vault.KindFile}},
}

// appView shows the selected app: its details and everything it holds.
type appView struct {
	root    *Root
	scroll  *giode.ScrollElement
	add     *pillButton
	addMore *pillButton
	edit    *iconButton
	remove  *iconButton
	first   *pillButton
	secrets *secretsSection
}

func newAppView(r *Root) *appView {
	v := &appView{root: r}
	v.scroll = giode.Scroll(v.content, giode.Styles{ScrollBar: giode.ScrollBar{Width: 6, AutoHide: true, ThumbColor: "theme.border"}})
	v.add = newPillButton("Add item", "plus", tonePrimary).handle(func() {
		if a := r.selected(); a != nil {
			r.itemDlg.open(a)
		}
	})
	v.addMore = newPillButton("Choose files…", "upload", toneQuiet).handle(func() {
		if a := r.selected(); a != nil {
			r.itemDlg.open(a)
		}
	})
	v.edit = newIconButton("pencil", "Edit app").handle(func() {
		if a := r.selected(); a != nil {
			r.appDlg.openEdit(a)
		}
	})
	v.remove = newIconButton("trash", "Delete app").dangerous().handle(func() {
		if a := r.selected(); a != nil {
			r.deleteApp(a)
		}
	})
	v.secrets = newSecretsSection(r)
	v.first = newPillButton("Add your first app", "plus", tonePrimary).large().handle(func() { r.appDlg.openNew() })

	return v
}

// reset scrolls back to the top, for a newly selected app.
func (v *appView) reset() { v.scroll.ScrollTo(0) }

// expiryColor is the status color for an expiry date.
func expiryColor(t, now time.Time) string {
	switch {
	case t.IsZero():
		return "theme.muted"
	case t.Before(now):
		return "theme.danger"
	case t.Sub(now) < 30*24*time.Hour:
		return "theme.warning"
	}

	return "theme.success"
}
