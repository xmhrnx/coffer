package ui

import (
	"coffer/internal/vault"
	"coffer/ui/controls"
	"coffer/ui/detail"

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
	add     *controls.Pill
	addMore *controls.Pill
	edit    *controls.IconButton
	remove  *controls.IconButton
	first   *controls.Pill
	secrets *secretsSection
}

func newAppView(r *Root) *appView {
	v := &appView{root: r}
	v.bindControls()
	v.secrets = newSecretsSection(r)

	return v
}

func (v *appView) onAdd() {
	r := v.root

	if a := r.selected(); a != nil {
		r.itemDlg.open(a)
	}
}

func (v *appView) onEdit() {
	r := v.root

	if a := r.selected(); a != nil {
		r.appDlg.openEdit(a)
	}
}

func (v *appView) onRemove() {
	r := v.root

	if a := r.selected(); a != nil {
		r.deleteApp(a)
	}
}

func (v *appView) onFirst() { v.root.appDlg.openNew() }

// reset scrolls back to the top, for a newly selected app.
func (v *appView) reset() { v.scroll.ScrollTo(0) }

func (v *appView) section(a *vault.App, title string, items []*vault.Item) giode.Element {
	r := v.root

	cards := make([]giode.Element, 0, len(items))
	for _, it := range items {
		c := r.rows.items.Get(it.ID, func() *itemCard { return newItemCard(r) })
		cards = append(cards, c.with(a, it))
	}

	return detail.ItemSection(title, cards)
}

func (v *appView) view() giode.Element {
	r := v.root

	a := r.selected()
	_, dragging := r.app.FileDrag()
	return v.panel(a, dragging)
}
