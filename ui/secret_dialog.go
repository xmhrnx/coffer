package ui

import (
	"gioui.org/layout"
	"github.com/xmhrnx/giode"

	"coffer/internal/vault"
)

// secretChoice is one entry of the secret dialog's value list.
type secretChoice struct {
	label  string
	source vault.Source
	itemID string
	random bool
}

// secretDialog adds or edits a CI secret: a name and where its value
// comes from.
type secretDialog struct {
	root    *Root
	isOpen  bool
	dialog  *giode.DialogElement
	app     *vault.App
	editing *vault.CISecret
	choices []secretChoice
	err     string

	name   *giode.InputElement
	source *giode.SelectElement
	value  *giode.InputElement
	cancel *pillButton
	save   *pillButton
}

func newSecretDialog(r *Root) *secretDialog {
	d := &secretDialog{root: r}
	mono := fieldStyles.With(giode.Styles{FontFamily: "Go Mono"})
	d.name = giode.Input.Text("BUILD_CERTIFICATE_BASE64", mono).Submit(func(string) { d.commit() })
	d.source = giode.Input.Select(giode.Styles{Background: "theme.field", BorderColor: "theme.border", BorderRadius: 8, Color: "theme.text", Width: -1}, "Custom value").
		OnChange(func(i int) { d.chose(i) })
	d.source.ListStyles(giode.Styles{Background: "theme.raised"})
	d.source.HoverColor("theme.hover")
	d.value = giode.Input.Text("The value", mono).Password(true).Submit(func(string) { d.commit() })
	d.cancel = newPillButton("Cancel", "", toneQuiet).large().handle(d.close)
	d.save = newPillButton("Add secret", "check", tonePrimary).large().handle(d.commit)
	d.dialog = giode.Dialog(&d.isOpen, d.content, dialogPanel.With(giode.Styles{Width: 500})).Padding(giode.UniformInset(24))
	return d
}

func (d *secretDialog) openNew(a *vault.App) {
	d.open(a, nil)
	d.name.SetText("")
	d.value.SetText("")
	d.source.SetSelected(0)
	d.save.set("Add secret", "check")
}

func (d *secretDialog) openEdit(a *vault.App, s *vault.CISecret) {
	d.open(a, s)
	d.name.SetText(s.Name)
	d.value.SetText(s.Value)
	d.source.SetSelected(0)
	for i, c := range d.choices {
		if c.source == s.Source && c.itemID == s.ItemID && !c.random {
			d.source.SetSelected(i)
			break
		}
	}
	d.save.set("Save secret", "check")
}

func (d *secretDialog) open(a *vault.App, s *vault.CISecret) {
	d.app, d.editing, d.err = a, s, ""
	d.choices = d.buildChoices(a)
	labels := make([]string, len(d.choices))
	for i, c := range d.choices {
		labels[i] = c.label
	}
	d.source.SetOptions(labels...)
	d.isOpen = true
	d.name.Focus()
}

// buildChoices lists every value a secret of a can take: typed text,
// the app's IDs, and each field of the app's and the globals' items.
func (d *secretDialog) buildChoices(a *vault.App) []secretChoice {
	out := []secretChoice{
		{label: "Custom value", source: vault.SourceText},
		{label: "Random password (for a CI keychain)", source: vault.SourceText, random: true},
		{label: "App's bundle ID", source: vault.SourceBundleID},
		{label: "App's team ID", source: vault.SourceTeamID},
	}
	owners := []*vault.App{a}
	if !a.IsGlobals() {
		owners = append(owners, d.root.data.Globals)
	}
	for _, owner := range owners {
		prefix := ""
		if owner.IsGlobals() && !a.IsGlobals() {
			prefix = "Global · "
		}
		for _, it := range owner.Items {
			name := prefix + it.Name
			if len(it.Data) > 0 {
				out = append(out, secretChoice{label: name + " → base64", source: vault.SourceBase64, itemID: it.ID})
			}
			if it.Password != "" {
				out = append(out, secretChoice{label: name + " → password", source: vault.SourcePassword, itemID: it.ID})
			}
			if it.KeyID != "" {
				out = append(out, secretChoice{label: name + " → key ID", source: vault.SourceKeyID, itemID: it.ID})
			}
			if it.IssuerID != "" {
				out = append(out, secretChoice{label: name + " → issuer ID", source: vault.SourceIssuerID, itemID: it.ID})
			}
		}
	}
	return out
}

func (d *secretDialog) chose(i int) {
	if i >= 0 && i < len(d.choices) && d.choices[i].random {
		d.value.SetText(vault.RandomPassword())
	}
}

func (d *secretDialog) close() {
	d.isOpen = false
	d.value.SetText("")
}

// Layout lays the dialog out; it paints over the window while open.
func (d *secretDialog) Layout(gtx layout.Context) layout.Dimensions { return d.dialog.Layout(gtx) }

func (d *secretDialog) choice() secretChoice {
	if i := d.source.Selected(); i >= 0 && i < len(d.choices) {
		return d.choices[i]
	}
	return d.choices[0]
}

func (d *secretDialog) commit() {
	r := d.root
	name := vault.CleanSecretName(d.name.Text())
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
	s := d.editing
	if s == nil {
		s = &vault.CISecret{ID: vault.NewID()}
		d.app.Secrets = append(d.app.Secrets, s)
	}
	s.Name, s.Source, s.ItemID, s.Value = name, c.source, c.itemID, ""
	if c.source == vault.SourceText {
		s.Value = d.value.Text()
	}
	if r.save() {
		d.close()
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
	kids := []giode.Element{
		dialogHeader("hash", "#A78BFA", title, where),
		formField("Secret name", d.name),
		formField("Value", d.source),
	}
	if d.choice().source == vault.SourceText {
		kids = append(kids, formField("Text", d.value))
	}
	if d.err != "" {
		kids = append(kids, giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter},
			icon("alert", 14, "theme.danger"), giode.Text(d.err, giode.Styles{Color: "theme.danger", FontSize: 12.5})))
	}
	kids = append(kids, giode.Row(giode.Styles{Width: -1, Justify: giode.JustifyEnd, Gap: 8, Margin: giode.Inset{Top: 4}}, d.cancel, d.save))
	return giode.Stack(giode.Styles{Gap: 16, Width: -1}, kids...)
}
