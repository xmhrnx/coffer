package ui

import (
	"strings"
	"time"

	"coffer/internal/apple"
	"coffer/internal/vault"
	"coffer/ui/controls"
	"coffer/ui/items"
	"coffer/ui/secrets"
	"coffer/ui/theme"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
)

type profileDialog struct {
	root         *Root
	app          *vault.App
	secret       *vault.CISecret
	isOpen       bool
	dialog       *giode.DialogElement
	picker       *valuePicker
	cancel, save *controls.Pill
}

func newProfileDialog(r *Root) *profileDialog {
	d := &profileDialog{root: r, picker: newValuePicker(nil)}
	d.cancel = controls.NewPill("Cancel", "", controls.Quiet).Handle(d.close)
	d.save = controls.NewPill("Save", "check", controls.Primary).Handle(d.commit)
	d.dialog = giode.Dialog(&d.isOpen, d.content, theme.DialogPanel).Padding(giode.UniformInset(24))
	return d
}

func (d *profileDialog) open(a *vault.App, s *vault.CISecret) {
	var choices []secretChoice
	selected := -1
	for _, p := range a.ProvisioningProfiles() {
		if p.ID == a.SecretProfiles[s.ID] {
			selected = len(choices)
		}
		var details []string
		if p.FileName != "" {
			details = append(details, p.FileName)
		}
		if parsed, err := apple.ParseProfile(p.Data); err == nil {
			for _, platform := range parsed.Platforms {
				if platform == "OSX" {
					platform = "macOS"
				}
				details = append(details, platform)
			}
		}
		if p.Detail != "" {
			details = append(details, p.Detail)
		}
		if expiry := vault.ExpiryLabel(p.Expires, time.Now()); expiry != "" {
			details = append(details, expiry)
		}
		detail := strings.Join(details, " · ")
		choices = append(choices, secretChoice{group: "This app's profiles", name: p.Name, detail: detail,
			itemID: p.ID, icon: "profile", color: items.Kinds[vault.KindProfile].Color})
	}
	if len(choices) == 1 {
		selected = 0 // one suggested option, never persisted without Save
	}
	d.app, d.secret, d.isOpen = a, s, true
	d.picker.set(choices, selected)
}

func (d *profileDialog) close() {
	d.isOpen = false
	d.app, d.secret = nil, nil
}

func (d *profileDialog) Layout(gtx layout.Context) layout.Dimensions { return d.dialog.Layout(gtx) }

func (d *profileDialog) commit() {
	i := d.picker.selected
	if !d.isOpen || i < 0 || i >= len(d.picker.choices) {
		return
	}
	a, id := d.app, d.secret.ID
	old := a.SecretProfiles[id]
	a.SetSecretProfile(id, d.picker.choices[i].itemID)
	if _, err := a.SecretProfile(id); err != nil || !d.root.save() {
		a.SetSecretProfile(id, old)
		return
	}
	d.close()
}

// promptForProfile opens the first unresolved mapping once a profile is present.
func (r *Root) promptForProfile(a *vault.App) {
	if pending := r.data.PendingProfileSecrets(a); len(pending) != 0 && len(a.ProvisioningProfiles()) != 0 {
		r.profileDlg.open(a, pending[0].CISecret)
	}
}

func (d *profileDialog) content() giode.Element {
	if d.app == nil {
		return nil
	}
	var name, info string
	if len(d.picker.choices) == 1 {
		name = d.picker.choices[0].name
		info = d.picker.choices[0].detail
	}
	return secrets.ProfilePicker{
		Count:    len(d.picker.choices),
		Name:     name,
		Detail:   info,
		Subtitle: d.secret.Name + " · " + d.app.Name,
		List:     d.picker.view(),
		Cancel:   d.cancel,
		Save:     d.save.SetDisabled(d.picker.selected < 0),
	}.View()
}
