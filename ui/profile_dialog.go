package ui

import (
	"coffer/internal/apple"
	"coffer/internal/vault"
	"strings"
	"time"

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
	cancel, save *pillButton
}

func newProfileDialog(r *Root) *profileDialog {
	d := &profileDialog{root: r, picker: newValuePicker(nil)}
	d.cancel = newPillButton("Cancel", "", toneQuiet).handle(d.close)
	d.save = newPillButton("Save", "check", tonePrimary).handle(d.commit)
	d.dialog = giode.Dialog(&d.isOpen, d.content, dialogPanel).Padding(giode.UniformInset(24))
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
			itemID: p.ID, icon: "profile", color: kindStyles[vault.KindProfile].color})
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

func (d *profileDialog) content() giode.Element {
	if d.app == nil {
		return giode.Box(giode.Styles{})
	}
	title := "Choose a provisioning profile"
	var picker giode.Element
	switch len(d.picker.choices) {
	case 0:
		picker = giode.Text("Add a provisioning profile to this app, then confirm it here before pushing.", mutedText)
	case 1:
		title = "Use this profile for this variable?"
		c := d.picker.choices[0]
		picker = giode.Stack(giode.Styles{Gap: 4},
			giode.Text(c.name), giode.Text(c.detail, mutedText))
	default:
		picker = d.picker.view()
	}
	return giode.Stack(giode.Styles{Gap: 16, Width: -1},
		dialogHeader("profile", kindStyles[vault.KindProfile].color, title, d.secret.Name+" · "+d.app.Name),
		picker,
		giode.Row(giode.Styles{Width: -1, Justify: giode.JustifyEnd, Gap: 8},
			d.cancel, d.save.setDisabled(d.picker.selected < 0)),
	)
}

// promptForProfile opens the first unresolved mapping once a profile is present.
func (r *Root) promptForProfile(a *vault.App) {
	if pending := r.data.PendingProfileSecrets(a); len(pending) != 0 && len(a.ProvisioningProfiles()) != 0 {
		r.profileDlg.open(a, pending[0].CISecret)
	}
}
