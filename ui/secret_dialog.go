package ui

import (
	"coffer/internal/vault"
	"fmt"
	"strings"
	"time"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
)

// secretChoice is one entry of the secret dialog's value list.
type secretChoice struct {
	group  string // heading it's listed under
	name   string // what it reads from
	field  string // which part of it, for items
	detail string // what tells it apart from items of the same name
	icon   string
	color  string
	source vault.Source
	itemID string
	random bool
}

func (c secretChoice) key() string {
	return fmt.Sprint(c.source, "/", c.itemID, "/", c.random)
}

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
	cancel   *pillButton
	save     *pillButton
}

func newSecretDialog(r *Root) *secretDialog {
	d := &secretDialog{root: r}
	mono := fieldStyles.With(giode.Styles{FontFamily: monoFont})
	d.name = giode.Input.Text("BUILD_CERTIFICATE_BASE64", mono).Submit(func(string) { d.commit() })
	d.picker = newValuePicker(d.chose)
	d.value = giode.Input.Text("The value", mono).Password(true).Submit(func(string) { d.commit() })
	d.password.init(d.value)
	d.cancel = newPillButton("Cancel", "", toneQuiet).large().handle(d.close)
	d.save = newPillButton("Add secret", "check", tonePrimary).large().handle(d.commit)
	d.dialog = giode.Dialog(&d.isOpen, d.content, dialogPanel.With(giode.Styles{Width: 560})).Padding(giode.UniformInset(24))

	return d
}

func (d *secretDialog) openNew(a *vault.App) {
	d.open(a, nil)
	d.name.SetText("")
	d.value.SetText("")
	d.save.set("Add secret", "check")
}

func (d *secretDialog) openEdit(a *vault.App, s *vault.CISecret) {
	d.open(a, s)
	d.load(s)
	d.save.set("Save secret", "check")
}

func (d *secretDialog) openOverride(a *vault.App, s *vault.CISecret) {
	d.open(a, nil)
	d.override = s
	d.load(s)
	d.save.set("Save for this app", "check")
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

// buildChoices lists every value a secret of a can take: typed text,
// the app's IDs, and each field of the app's and the globals' items.
func (d *secretDialog) buildChoices(a *vault.App) []secretChoice {
	const general = "General"

	gray := "#94A3B8"

	idsFrom := "App's"
	if a.IsGlobals() {
		idsFrom = "Each app's"
	}

	out := []secretChoice{
		{group: general, name: "Custom value", icon: "pencil", color: gray, source: vault.SourceText},
		{group: general, name: "Generate a password", icon: "sparkles", color: gray, source: vault.SourceText, random: true},
		{group: general, name: idsFrom + " bundle ID", icon: "package", color: gray, source: vault.SourceBundleID},
		{group: general, name: idsFrom + " team ID", icon: "certificate", color: gray, source: vault.SourceTeamID},
		{
			group: general, name: idsFrom + " provisioning profile", field: "base64", icon: kindStyles[vault.KindProfile].icon,
			color: kindStyles[vault.KindProfile].color, source: vault.SourceProfile,
		},
	}

	owners := []*vault.App{a}
	if !a.IsGlobals() {
		owners = append(owners, d.root.data.Globals)
	}

	for _, owner := range owners {
		group := owner.Name + " items"
		if owner.IsGlobals() {
			group = "Global items"
		}

		for _, it := range owner.Items {
			ks := kindStyles[it.Kind]
			detail := itemDetail(it)

			add := func(field string, src vault.Source) {
				out = append(out, secretChoice{group: group, name: it.Name, field: field, detail: detail, icon: ks.icon, color: ks.color, source: src, itemID: it.ID})
			}
			if len(it.Data) > 0 {
				add("base64", vault.SourceBase64)
			}

			if it.Password != "" {
				add("password", vault.SourcePassword)
			}

			if it.KeyID != "" {
				add("key ID", vault.SourceKeyID)
			}

			if it.IssuerID != "" {
				add("issuer ID", vault.SourceIssuerID)
			}
		}
	}

	return out
}

// itemDetail is the kind, expiry and file of it, on one line.
func itemDetail(it *vault.Item) string {
	parts := []string{kindStyles[it.Kind].label}
	if l := vault.ExpiryLabel(it.Expires, time.Now()); l != "" {
		parts = append(parts, l)
	}

	if it.FileName != "" {
		parts = append(parts, it.FileName)
	}

	return strings.Join(parts, " · ")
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
	title := "New CI secret"
	if d.editing != nil {
		title = "Edit " + d.editing.Name
	}

	where := ""
	if d.app != nil {
		where = "For " + d.app.Name
		if d.app.IsGlobals() {
			where = "Shared by every app"
		}
	}

	var nameField giode.Element = d.name
	if d.override != nil {
		title = "Override " + d.override.Name
		where = "Only for " + d.app.Name + " · the global value stays unchanged"
		nameField = giode.Text(d.override.Name, mutedText)
	}

	kids := []giode.Element{
		dialogHeader("hash", "#A78BFA", title, where),
		formField("Secret name", nameField),
		formField("Value", d.picker.view()),
	}
	if d.choice().source == vault.SourceText {
		if d.choice().random {
			kids = append(kids, d.password.view())
		}
		kids = append(kids, formField("Text", d.value))
	}

	if d.err != "" {
		kids = append(kids, giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter},
			icon("alert", 14, "theme.danger"), giode.Text(d.err, giode.Styles{Color: "theme.danger", FontSize: 12.5})))
	}

	kids = append(kids, giode.Row(giode.Styles{Width: -1, Justify: giode.JustifyEnd, Gap: 8, Margin: giode.Inset{Top: 4}}, d.cancel, d.save))

	return giode.Stack(giode.Styles{Gap: 16, Width: -1}, kids...)
}
