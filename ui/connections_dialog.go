package ui

import (
	"coffer/internal/forge"
	"context"
	"strings"
	"time"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
)

// connectionsDialog keeps the GitHub and GitLab tokens Coffer pushes
// CI secrets with, inside the encrypted vault.
type connectionsDialog struct {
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
	orchard, passwords   *pillButton
	githubRun, gitlabRun runGuard
}

func newConnectionsDialog(r *Root) *connectionsDialog {
	d := &connectionsDialog{root: r}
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
	d.orchard = newPillButton("Connect Orchard", "link", toneQuiet).handle(func() {
		d.close()
		r.orchardDlg.open()
	})
	d.passwords = newPillButton("Password generator", "sparkles", toneQuiet).handle(func() {
		d.close()
		r.passwordSettings.open()
	})
	d.cancel = newPillButton("Cancel", "", toneQuiet).large().handle(d.close)
	d.save = newPillButton("Save", "check", tonePrimary).large().handle(d.commit)
	d.dialog = giode.Dialog(&d.isOpen, d.content, dialogPanel.With(giode.Styles{Width: 520})).Padding(giode.UniformInset(24))

	return d
}

// open shows the dialog; reason, when set, says why it was opened.
func (d *connectionsDialog) open(reason string) {
	acc := d.root.data.Accounts
	d.reason = reason
	d.githubToken.SetText(acc.GitHubToken)
	d.gitlabToken.SetText(acc.GitLabToken)
	d.gitlabURL.SetText(acc.GitLabURL)
	d.githubState, d.gitlabState = "", ""
	d.githubRun.stop()
	d.gitlabRun.stop()
	d.isOpen = true
}

func (d *connectionsDialog) close() {
	d.isOpen = false
	d.githubRun.stop()
	d.gitlabRun.stop()
	d.githubToken.SetText("")
	d.gitlabToken.SetText("")
}

// Layout lays the dialog out; it paints over the window while open.
func (d *connectionsDialog) Layout(gtx layout.Context) layout.Dimensions { return d.dialog.Layout(gtx) }

// test checks a token, showing the result in state; run drops the
// result of an earlier test of the same field.
func (d *connectionsDialog) test(state *string, run *runGuard, p forge.Pusher) {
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

func (d *connectionsDialog) commit() {
	r := d.root
	r.data.Accounts.GitHubToken = strings.TrimSpace(d.githubToken.Text())
	r.data.Accounts.GitLabToken = strings.TrimSpace(d.gitlabToken.Text())

	gitlabURL := strings.TrimSuffix(strings.TrimSpace(d.gitlabURL.Text()), "/")
	if gitlabURL != "" {
		if err := forge.CheckURL(gitlabURL); err != nil {
			r.toasts.Show(giode.ToastError, "GitLab address: "+err.Error())
			return
		}
	}

	r.data.Accounts.GitLabURL = gitlabURL
	if r.save() {
		r.toasts.Show(giode.ToastSuccess, "Connections saved")
		d.close()
	}
}

func (d *connectionsDialog) content() giode.Element {
	sub := "Tokens are stored inside the encrypted vault"
	if d.reason != "" {
		sub = d.reason
	}

	return giode.Stack(giode.Styles{Gap: 16, Width: -1},
		dialogHeader("settings", "#7C83FF", "Settings", sub),
		d.preferences(),

		d.service("GitHub", "Fine-grained token with “Secrets: Read and write” on the repositories, or a classic token with repo.",
			d.githubState, formField("Token", d.githubToken), d.checkGitHub),
		d.service("GitLab", "Token with the api scope, from a Maintainer of the projects. Leave the URL empty for gitlab.com.",
			d.gitlabState, giode.Stack(giode.Styles{Gap: 10, Width: -1}, formField("Server", d.gitlabURL), formField("Token", d.gitlabToken)), d.checkGitLab),
		giode.Row(giode.Styles{Width: -1, Justify: giode.JustifyEnd, Gap: 8, Margin: giode.Inset{Top: 4}}, d.cancel, d.save),
	)
}

func (d *connectionsDialog) service(name, help, state string, fields giode.Element, test *pillButton) giode.Element {
	color := "theme.muted"

	switch {
	case strings.HasPrefix(state, "✓"):
		color = "theme.success"
	case strings.HasPrefix(state, "✗"):
		color = "theme.danger"
	}

	kids := []giode.Element{
		giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Justify: giode.JustifySpaceBetween},
			giode.Text(name, giode.Styles{Color: "theme.text", FontSize: 14, FontWeight: giode.FontWeightSemiBold}),
			test),
		giode.Text(help, giode.Styles{Color: "theme.muted", FontSize: 12}),
		fields,
	}
	if state != "" {
		kids = append(kids, giode.Text(state, giode.Styles{Color: color, FontSize: 12}))
	}

	return giode.Stack(giode.Styles{
		Width: -1, Gap: 10, Padding: giode.UniformInset(14), BorderRadius: 12, BorderWidth: 1,
		BorderColor: "theme.border", Background: "theme.raised",
	}, kids...)
}

func (d *connectionsDialog) preferences() giode.Element {
	label := "Connect Orchard"
	if d.root.orchard.paired() {
		label = "Manage Orchard"
	}
	return giode.Row(giode.Styles{Width: -1, Gap: 8, Align: giode.AlignCenter},
		d.orchard.set(label, "link"), d.passwords)
}
