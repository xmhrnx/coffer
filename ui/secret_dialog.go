package ui

import (
	"coffer/internal/vault"
	"coffer/ui/controls"
	"coffer/ui/secrets"
	"coffer/ui/theme"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
)

// secretDialog adds or edits a CI secret: a name and where its value
// comes from.
type secretDialog struct {
	root     *Root
	isOpen   bool
	dialog   *giode.DialogElement
	app      *vault.App
	editing  *vault.CISecret
	override *vault.CISecret
	choices  []secretChoice
	err      string

	name     *giode.InputElement
	picker   *valuePicker
	value    *giode.InputElement
	password passwordGenerator
	cancel   *controls.Pill
	save     *controls.Pill
}

func newSecretDialog(r *Root) *secretDialog {
	d := &secretDialog{root: r}
	mono := theme.Field.With(giode.Styles{FontFamily: theme.MonoFont})
	d.name = giode.Input.Text("BUILD_CERTIFICATE_BASE64", mono).Submit(func(string) { d.commit() })
	d.picker = newValuePicker(d.chose)
	d.value = giode.Input.Text("The value", mono).Password(true).Submit(func(string) { d.commit() })
	d.password.init(d.value)
	d.cancel = controls.NewPill("Cancel", "", controls.Quiet).Large().Handle(d.close)
	d.save = controls.NewPill("Add secret", "check", controls.Primary).Large().Handle(d.commit)
	d.dialog = giode.Dialog(&d.isOpen, d.content, theme.DialogPanel.With(giode.Styles{Width: 560})).Padding(giode.UniformInset(24))

	return d
}

func (d *secretDialog) openNew(a *vault.App) {
	d.open(a, nil)
	d.name.SetText("")
	d.value.SetText("")
	d.save.Set("Add secret", "check")
}

func (d *secretDialog) openEdit(a *vault.App, s *vault.CISecret) {
	d.open(a, s)
	d.load(s)
	d.save.Set("Save secret", "check")
}

func (d *secretDialog) openOverride(a *vault.App, s *vault.CISecret) {
	d.open(a, nil)
	d.override = s
	d.load(s)
	d.save.Set("Save for this app", "check")
}

func (d *secretDialog) load(s *vault.CISecret) {
	d.name.SetText(s.Name)
	d.value.SetText(s.Value)

	for i, c := range d.choices {
		if c.source == s.Source && c.itemID == s.ItemID && !c.random {
			d.picker.selected = i
			break
		}
	}
}

func (d *secretDialog) open(a *vault.App, s *vault.CISecret) {
	d.app, d.editing, d.override, d.err = a, s, nil, ""
	d.choices = d.buildChoices(a)
	d.picker.set(d.choices, 0)
	d.password.reset(d.root.all.PasswordOptions())
	d.isOpen = true
	d.name.Focus()
}

func (d *secretDialog) chose(i int) {
	if i >= 0 && i < len(d.choices) && d.choices[i].random {
		d.password.generate()
	}
}

func (d *secretDialog) close() {
	d.isOpen = false
	d.value.SetText("")
	d.app, d.editing, d.override = nil, nil, nil
}

// Layout lays the dialog out; it paints over the window while open.
func (d *secretDialog) Layout(gtx layout.Context) layout.Dimensions { return d.dialog.Layout(gtx) }

func (d *secretDialog) choice() secretChoice { return d.picker.choice() }

func (d *secretDialog) commit() {
	if !d.isOpen || d.app == nil {
		return
	}
	r := d.root

	name := vault.CleanSecretName(d.name.Text())
	if d.override != nil {
		name = d.override.Name
	}
	if err := vault.ValidateSecretName(name); err != nil {
		d.err = "Name: " + err.Error()
		return
	}

	for _, s := range d.app.Secrets {
		if s.Name == name && s != d.editing {
			d.err = name + " is already set for this app."
			return
		}
	}

	c := d.choice()

	a, s := d.app, d.editing
	isNew := s == nil
	if isNew {
		s = &vault.CISecret{ID: vault.NewID()}
		a.Secrets = append(a.Secrets, s)
	}
	previous := *s
	s.Name, s.Source, s.ItemID, s.Value = name, c.source, c.itemID, ""
	if c.source == vault.SourceText {
		s.Value = d.value.Text()
	}

	cleared := map[*vault.App]string{}
	if previous.Source == vault.SourceProfile && s.Source != vault.SourceProfile {
		owners := []*vault.App{a}
		if a.IsGlobals() {
			owners = r.data.Apps
		}
		for _, owner := range owners {
			cleared[owner] = owner.SecretProfiles[s.ID]
			owner.SetSecretProfile(s.ID, "")
		}
	}
	if !r.save() {
		if isNew {
			a.Secrets = removeSecret(a.Secrets, s.ID)
		} else {
			*s = previous
		}
		for owner, id := range cleared {
			owner.SetSecretProfile(s.ID, id)
		}
		return
	}
	d.close()
	if s.Source == vault.SourceProfile {
		if a.IsGlobals() {
			r.toasts.Show(giode.ToastInfo, "Each app must confirm its profile for "+s.Name+" before pushing")
		} else if _, err := a.SecretProfile(s.ID); err != nil {
			r.profileDlg.open(a, s)
		}
	}
}

func (d *secretDialog) content() giode.Element {
	choice := d.choice()
	return secrets.Editor{
		App:      d.app,
		Editing:  d.editing,
		Override: d.override,
		IsText:   choice.source == vault.SourceText,
		Random:   choice.random,
		Name:     d.name,
		Picker:   d.picker.view(),
		Password: d.password.view(),
		Value:    d.value,
		Cancel:   d.cancel,
		Save:     d.save,
		Err:      d.err,
	}.View()
}
