package ui

import (
	"coffer/internal/forge"
	"coffer/internal/vault"
	"context"
	"strings"
	"time"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
)

// settingsDialog edits the current profile's accounts and the vault's
// password defaults together. Orchard manages its own live connection.
type settingsDialog struct {
	root   *Root
	isOpen bool
	dialog *giode.DialogElement
	reason string

	githubToken *giode.InputElement
	gitlabURL   *giode.InputElement
	gitlabToken *giode.InputElement
	githubState string
	gitlabState string

	checkGitHub          *pillButton
	checkGitLab          *pillButton
	cancel               *pillButton
	save                 *pillButton
	orchard              *orchardSettings
	generator            passwordGenerator
	defaults             *pillButton
	scroll               *giode.ScrollElement
	githubRun, gitlabRun runGuard
}

func newSettingsDialog(r *Root) *settingsDialog {
	d := &settingsDialog{root: r}
	mono := fieldStyles.With(giode.Styles{FontFamily: monoFont})
	d.githubToken = giode.Input.Text("github_pat_…", mono).Password(true)
	d.gitlabURL = giode.Input.Text("https://gitlab.com", mono)
	d.gitlabToken = giode.Input.Text("glpat-…", mono).Password(true)
	d.checkGitHub = newPillButton("Test", "check", toneQuiet).handle(func() {
		d.test(&d.githubState, &d.githubRun, forge.GitHub{Token: strings.TrimSpace(d.githubToken.Text())})
	})
	d.checkGitLab = newPillButton("Test", "check", toneQuiet).handle(func() {
		d.test(&d.gitlabState, &d.gitlabRun, forge.GitLab{Token: strings.TrimSpace(d.gitlabToken.Text()), BaseURL: d.gitlabURL.Text()})
	})
	d.orchard = newOrchardSettings(r)
	d.generator.init(nil)
	d.defaults = newPillButton("Reset to default", "", toneQuiet).handle(func() {
		d.generator.reset(vault.DefaultPasswordOptions())
	})
	d.cancel = newPillButton("Cancel", "", toneQuiet).large().handle(d.close)
	d.save = newPillButton("Save", "check", tonePrimary).large().handle(d.commit)
	d.scroll = giode.Scroll(d.content, giode.Styles{ScrollBar: giode.ScrollBar{Width: 5, ThumbColor: "theme.border"}}).FitContent(true)
	d.dialog = giode.Dialog(&d.isOpen, func() giode.Element { return d.scroll }, dialogPanel.With(giode.Styles{Width: 856})).Padding(giode.Inset{}).Label("Settings")

	return d
}

// open shows the dialog; reason, when set, says why it was opened.
func (d *settingsDialog) open(reason string) {
	acc := d.root.data.Accounts
	d.reason = reason
	d.scroll.ScrollTo(0)
	d.generator.reset(d.root.all.PasswordOptions())
	d.orchard.err = ""
	d.orchard.confirming = false
	d.githubToken.SetText(acc.GitHubToken)
	d.gitlabToken.SetText(acc.GitLabToken)
	d.gitlabURL.SetText(acc.GitLabURL)
	d.githubState, d.gitlabState = "", ""
	d.githubRun.stop()
	d.gitlabRun.stop()
	d.isOpen = true
}

func (d *settingsDialog) close() {
	d.isOpen = false
	d.githubRun.stop()
	d.gitlabRun.stop()
	d.githubToken.SetText("")
	d.gitlabToken.SetText("")
}

// Layout lays the dialog out; it paints over the window while open.
func (d *settingsDialog) Layout(gtx layout.Context) layout.Dimensions { return d.dialog.Layout(gtx) }

// test checks a token, showing the result in state; run drops the
// result of an earlier test of the same field.
func (d *settingsDialog) test(state *string, run *runGuard, p forge.Pusher) {
	*state = "Checking…"

	ctx, id := run.begin(d.root.session)
	go func() {
		ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()

		user, err := p.User(ctx)

		d.root.app.Post(func() {
			if !run.current(id) {
				return
			}

			if err != nil {
				*state = "✗ " + err.Error()
				return
			}

			*state = "✓ Connected as " + user
		})
	}()
}

func (d *settingsDialog) commit() {
	r := d.root
	if !d.isOpen || r.all == nil || r.data == nil {
		return
	}
	options := d.generator.options()
	if err := options.Validate(); err != nil {
		d.generator.err = err.Error()
		return
	}
	d.generator.err = ""

	gitlabURL := strings.TrimSuffix(strings.TrimSpace(d.gitlabURL.Text()), "/")
	if gitlabURL != "" {
		if err := forge.CheckURL(gitlabURL); err != nil {
			d.gitlabState = "✗ " + err.Error()
			return
		}
	}

	oldAccounts, oldDefaults := r.data.Accounts, r.all.PasswordDefaults
	r.data.Accounts = vault.Accounts{
		GitHubToken: strings.TrimSpace(d.githubToken.Text()),
		GitLabToken: strings.TrimSpace(d.gitlabToken.Text()),
		GitLabURL:   gitlabURL,
	}
	r.all.PasswordDefaults = &options
	if !r.save() {
		r.data.Accounts, r.all.PasswordDefaults = oldAccounts, oldDefaults
		return
	}
	r.toasts.Show(giode.ToastSuccess, "Settings saved")
	d.close()
}

var settingsRow = giode.Styles{Width: -1, Gap: 16, Wrap: giode.WrapNoWrap, Align: giode.AlignStretch}

var settingsCard = card.With(giode.Styles{
	FlexGrow: 1, Justify: giode.JustifySpaceBetween, Gap: 10, Padding: giode.UniformInset(14), Background: "theme.raised",
})

var settingsTitle = giode.Styles{Color: "theme.text", FontSize: 14, FontWeight: giode.FontWeightSemiBold}

func (d *settingsDialog) service(name, help, state string, fields giode.Element, test *pillButton) giode.Element {
	color := "theme.muted"

	switch {
	case strings.HasPrefix(state, "✓"):
		color = "theme.success"
	case strings.HasPrefix(state, "✗"):
		color = "theme.danger"
	}

	kids := []giode.Element{
		giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Justify: giode.JustifySpaceBetween},
			giode.Text(name, settingsTitle),
			test),
		giode.Text(help, giode.Styles{Color: "theme.muted", FontSize: 12}),
		fields,
	}
	if state != "" {
		kids = append(kids, giode.Text(state, giode.Styles{Color: color, FontSize: 12}))
	}

	return giode.Stack(settingsCard, kids...)
}
