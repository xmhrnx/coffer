package ui

import (
	"context"
	"strings"
	"time"

	"coffer/internal/forge"
	"coffer/internal/vault"
	"coffer/ui/controls"
	"coffer/ui/settings"
	"coffer/ui/theme"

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

	checkGitHub          *controls.Pill
	checkGitLab          *controls.Pill
	cancel               *controls.Pill
	save                 *controls.Pill
	orchard              *orchardSettings
	generator            passwordGenerator
	defaults             *controls.Pill
	scroll               *giode.ScrollElement
	githubRun, gitlabRun runGuard
}

func newSettingsDialog(r *Root) *settingsDialog {
	d := &settingsDialog{root: r}
	mono := theme.Field.With(giode.Styles{FontFamily: theme.MonoFont})
	d.githubToken = giode.Input.Text("github_pat_…", mono).Password(true)
	d.gitlabURL = giode.Input.Text("https://gitlab.com", mono)
	d.gitlabToken = giode.Input.Text("glpat-…", mono).Password(true)
	d.checkGitHub = controls.NewPill("Test", "check", controls.Quiet).Handle(func() {
		d.test(&d.githubState, &d.githubRun, forge.GitHub{Token: strings.TrimSpace(d.githubToken.Text())})
	})
	d.checkGitLab = controls.NewPill("Test", "check", controls.Quiet).Handle(func() {
		d.test(&d.gitlabState, &d.gitlabRun, forge.GitLab{Token: strings.TrimSpace(d.gitlabToken.Text()), BaseURL: d.gitlabURL.Text()})
	})
	d.orchard = newOrchardSettings(r)
	d.generator.init(nil)
	d.defaults = controls.NewPill("Reset to default", "", controls.Quiet).Handle(d.resetDefaults)
	d.cancel = controls.NewPill("Cancel", "", controls.Quiet).Large().Handle(d.close)
	d.save = controls.NewPill("Save", "check", controls.Primary).Large().Handle(d.commit)
	d.scroll = giode.Scroll(d.content, giode.Styles{ScrollBar: giode.ScrollBar{Width: 5, ThumbColor: "theme.border"}}).FitContent(true)
	d.dialog = giode.Dialog(&d.isOpen, func() giode.Element { return d.scroll }, theme.DialogPanel.With(giode.Styles{Width: 856})).Padding(giode.Inset{}).Label("Settings")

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

func (d *settingsDialog) resetDefaults() { d.generator.reset(vault.DefaultPasswordOptions()) }

func (d *settingsDialog) content() giode.Element {

	return settings.Page{
		Reason:      d.reason,
		GitHubState: d.githubState,
		GitLabState: d.gitlabState,
		GitHubToken: d.githubToken,
		GitLabToken: d.gitlabToken,
		GitLabURL:   d.gitlabURL,
		CheckGitHub: d.checkGitHub,
		CheckGitLab: d.checkGitLab,
		Orchard:     d.orchard.view(),
		Generator:   d.generator.view(),
		Defaults:    d.defaults,
		Cancel:      d.cancel,
		Save:        d.save,
	}.View()
}
