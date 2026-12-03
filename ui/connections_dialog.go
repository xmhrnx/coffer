package ui

import (
	"context"
	"strings"
	"time"

	"gioui.org/layout"
	"github.com/xmhrnx/giode"

	"coffer/internal/forge"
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

	checkGitHub *pillButton
	checkGitLab *pillButton
	cancel      *pillButton
	save        *pillButton
}

func newConnectionsDialog(r *Root) *connectionsDialog {
	d := &connectionsDialog{root: r}
	mono := fieldStyles.With(giode.Styles{FontFamily: "Go Mono"})
	d.githubToken = giode.Input.Text("github_pat_…", mono).Password(true)
	d.gitlabURL = giode.Input.Text("https://gitlab.com", mono)
	d.gitlabToken = giode.Input.Text("glpat-…", mono).Password(true)
	d.checkGitHub = newPillButton("Test", "check", toneQuiet).handle(func() {
		d.test(&d.githubState, forge.GitHub{Token: strings.TrimSpace(d.githubToken.Text())})
	})
	d.checkGitLab = newPillButton("Test", "check", toneQuiet).handle(func() {
		d.test(&d.gitlabState, forge.GitLab{Token: strings.TrimSpace(d.gitlabToken.Text()), BaseURL: d.gitlabURL.Text()})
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
	d.isOpen = true
}

func (d *connectionsDialog) close() {
	d.isOpen = false
	d.githubToken.SetText("")
	d.gitlabToken.SetText("")
}

// Layout lays the dialog out; it paints over the window while open.
func (d *connectionsDialog) Layout(gtx layout.Context) layout.Dimensions { return d.dialog.Layout(gtx) }

func (d *connectionsDialog) test(state *string, p forge.Pusher) {
	*state = "Checking…"
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		user, err := p.User(ctx)
		d.root.app.Post(func() {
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
	r.data.Accounts.GitLabURL = strings.TrimSuffix(strings.TrimSpace(d.gitlabURL.Text()), "/")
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
		dialogHeader("link", "#7C83FF", "Connections", sub),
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
	return giode.Stack(giode.Styles{Width: -1, Gap: 10, Padding: giode.UniformInset(14), BorderRadius: 12, BorderWidth: 1,
		BorderColor: "theme.border", Background: "theme.raised"}, kids...)
}
