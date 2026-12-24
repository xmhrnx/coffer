package ui

import (
	"context"
	"strings"
	"time"

	"coffer/internal/forge"
	"coffer/internal/vault"
	"coffer/ui/controls"

	"github.com/xmhrnx/giode/autoupdate"
	"github.com/xmhrnx/giode/v2"
)

// settingsDialog edits the current profile's accounts and the vault's
// password defaults together. Orchard manages its own live connection.
type settingsDialog struct {
	root *Root
	controls.Dialog
	reason string

	githubToken *giode.InputElement
	gitlabURL   *giode.InputElement
	gitlabToken *giode.InputElement
	githubState string
	gitlabState string

	autoUpdates          *giode.CheckboxElement
	nextUpdate           *controls.Pill
	updateStep           autoupdate.Action // the step nextUpdate offers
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
	d.bindControls()
	d.orchard = newOrchardSettings(r)
	d.generator.init(nil)
	return d
}

func (d *settingsDialog) onCheckGitHub() {
	d.test(&d.githubState, &d.githubRun, forge.GitHub{Token: strings.TrimSpace(d.githubToken.Text())})
}

func (d *settingsDialog) onCheckGitLab() {
	d.test(&d.gitlabState, &d.gitlabRun, forge.GitLab{Token: strings.TrimSpace(d.gitlabToken.Text()), BaseURL: d.gitlabURL.Text()})
}

// open shows the dialog; reason, when set, says why it was opened.
func (d *settingsDialog) open(reason string) {
	acc := d.root.data.Accounts
	d.reason = reason
	d.scroll.ScrollTo(0)
	d.generator.reset(d.root.all.PasswordOptions())
	d.autoUpdates.SetChecked(!d.root.all.UpdateChecksDisabled)
	d.githubToken.SetText(acc.GitHubToken)
	d.gitlabToken.SetText(acc.GitLabToken)
	d.gitlabURL.SetText(acc.GitLabURL)
	d.githubState, d.gitlabState = "", ""
	d.githubRun.stop()
	d.gitlabRun.stop()
	d.Show()
}

func (d *settingsDialog) close() {
	d.Hide()
	d.githubRun.stop()
	d.gitlabRun.stop()
	d.githubToken.SetText("")
	d.gitlabToken.SetText("")
}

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
	if !d.Opened() || r.all == nil || r.data == nil {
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

	oldDisabled := r.all.UpdateChecksDisabled
	r.all.UpdateChecksDisabled = !d.autoUpdates.Checked()
	oldAccounts, oldDefaults := r.data.Accounts, r.all.PasswordDefaults
	r.data.Accounts = vault.Accounts{
		GitHubToken: strings.TrimSpace(d.githubToken.Text()),
		GitLabToken: strings.TrimSpace(d.gitlabToken.Text()),
		GitLabURL:   gitlabURL,
	}
	r.all.PasswordDefaults = &options
	if !r.save() {
		r.data.Accounts, r.all.PasswordDefaults = oldAccounts, oldDefaults
		r.all.UpdateChecksDisabled = oldDisabled
		return
	}
	if oldDisabled != r.all.UpdateChecksDisabled {
		if r.all.UpdateChecksDisabled {
			r.updates.stopChecks()
		} else {
			r.scheduleUpdates()
		}
	}
	r.toasts.Show(giode.ToastSuccess, "Settings saved")
	d.close()
}

func (d *settingsDialog) resetDefaults() { d.generator.reset(vault.DefaultPasswordOptions()) }
