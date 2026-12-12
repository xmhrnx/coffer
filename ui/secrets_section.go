package ui

import (
	"coffer/internal/vault"
	"fmt"

	"github.com/xmhrnx/giode/v2"
)

// secretsSection lists the repository secrets an app's CI reads, with
// buttons to add them and push them all to GitHub or GitLab.
type secretsSection struct {
	root       *Root
	add        *pillButton
	standard   *pillButton
	pushGitHub *pillButton
	pushGitLab *pillButton
	link       *pillButton
}

func newSecretsSection(r *Root) *secretsSection {
	s := &secretsSection{root: r}
	s.add = newPillButton("Add secret", "plus", toneQuiet).handle(func() {
		if a := r.selected(); a != nil {
			r.secretDlg.openNew(a)
		}
	})
	s.standard = newPillButton("Standard set", "sparkles", toneQuiet).handle(func() {
		a := r.selected()
		if a == nil {
			return
		}

		before := len(a.Secrets)
		if n := r.data.AddStandardSecretsWithOptions(a, r.all.PasswordOptions()); n == 0 {
			r.toasts.Show(giode.ToastInfo, "Nothing to add — the standard names are there, or the items they need aren't")
		} else if r.save() {
			r.toasts.Show(giode.ToastSuccess, fmt.Sprintf("Added %d secrets", n))
			r.promptForProfile(a)
		} else {
			clear(a.Secrets[before:])
			a.Secrets = a.Secrets[:before]
		}
	})
	s.pushGitHub = newPillButton("Push to GitHub", "cloud-upload", tonePrimary).handle(func() { r.push(forgeGitHub) })
	s.pushGitLab = newPillButton("Push to GitLab", "cloud-upload", toneQuiet).handle(func() { r.push(forgeGitLab) })
	s.link = newPillButton("Link repositories", "link", toneQuiet).handle(func() {
		if a := r.selected(); a != nil {
			r.appDlg.openEdit(a)
		}
	})

	return s
}

func (s *secretsSection) view(a *vault.App) giode.Element {
	r := s.root
	effective := r.data.EffectiveSecrets(a)

	rows := make([]giode.Element, 0, len(effective)*2)
	for i, e := range effective {
		if i > 0 {
			rows = append(rows, giode.Box(giode.Styles{Width: -1, Height: 1, Background: "theme.border"}))
		}

		row := r.rows.secrets.Get(a.ID+"/"+e.ID, func() *secretRow { return newSecretRow(r) })
		rows = append(rows, row.with(a, e))
	}

	if len(rows) == 0 {
		rows = append(rows, giode.Stack(giode.Styles{Width: -1, Align: giode.AlignCenter, Gap: 4, Padding: giode.UniformInset(22)},
			giode.Text("No secrets yet", giode.Styles{Color: "theme.text", FontSize: 13.5, FontWeight: giode.FontWeightSemiBold}),
			giode.Text("“Standard set” adds the names Apple CI workflows usually read, filled from this app's items.", mutedText),
		))
	}

	sub := "Edit a global here to override it for this app only."
	if a.IsGlobals() {
		sub = "Every app inherits these. An app's own secret with the same name wins."
	}

	return giode.Stack(card.With(giode.Styles{Width: -1, Gap: 0}),
		giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Gap: 12, Padding: giode.UniformInset(16), Wrap: giode.WrapNoWrap},
			giode.Box(giode.Styles{
				Width: 40, Height: 40, BorderRadius: 11, Background: giode.Mix("#A78BFA", "theme.surface", 0.16),
				Align: giode.AlignCenter, Justify: giode.JustifyCenter,
			}, icon("git-branch", 19, "#A78BFA")),
			giode.Stack(giode.Styles{FlexGrow: 1, Gap: 3},
				giode.Text("CI secrets", giode.Styles{Color: "theme.text", FontSize: 14, FontWeight: giode.FontWeightSemiBold}),
				giode.Text(sub, giode.Styles{Color: "theme.muted", FontSize: 12, TextOverflow: giode.TextOverflowEllipsis}),
			),
			s.standard, s.add,
		),
		giode.Box(giode.Styles{Width: -1, Height: 1, Background: "theme.border"}),
		giode.Stack(giode.Styles{Width: -1, Padding: giode.SymmetricInset(16, 4)}, rows...),
		s.destinations(a),
	)
}

// destinations shows where the app's secrets go, with the push buttons.
func (s *secretsSection) destinations(a *vault.App) giode.Element {
	st := giode.Styles{
		Width: -1, Align: giode.AlignCenter, Gap: 10, Padding: giode.SymmetricInset(16, 12), Wrap: giode.WrapNoWrap,
		Background: "theme.raised", BorderRadii: giode.BottomCorners(12),
	}
	if a.IsGlobals() {
		return giode.Row(st, icon("globe", 14, "theme.faint"),
			giode.Text("Pushed together with each app's own secrets", mutedText))
	}

	r := s.root
	if pending := r.data.PendingProfileSecrets(a); len(pending) > 0 {
		return giode.Row(st, icon("alert", 14, "theme.danger"),
			giode.Text("Push blocked until you confirm the required provisioning profiles above.", mutedText))
	}

	kids := []giode.Element{}
	if a.GitHubRepo != "" {
		kids = append(kids, destination("GitHub", a.GitHubRepo), s.pushGitHub.set(r.pushLabel(a, forgeGitHub), "cloud-upload").setDisabled(r.isPushing(a, forgeGitHub)))
	}

	if a.GitLabProject != "" {
		kids = append(kids, destination("GitLab", a.GitLabProject), s.pushGitLab.set(r.pushLabel(a, forgeGitLab), "cloud-upload").setDisabled(r.isPushing(a, forgeGitLab)))
	}

	if len(kids) == 0 {
		kids = append(kids, giode.Box(giode.Styles{FlexGrow: 1},
			giode.Text("Link a GitHub repository or GitLab project to push these in one click", mutedText)), s.link)
	}

	return giode.Row(st, kids...)
}

func destination(service, repo string) giode.Element {
	return giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter, FlexGrow: 1},
		icon("git-branch", 14, "theme.faint"),
		giode.Text(service, giode.Styles{Color: "theme.muted", FontSize: 12}),
		giode.Text(repo, giode.Styles{Color: "theme.text", FontSize: 12.5, FontFamily: monoFont, TextOverflow: giode.TextOverflowEllipsis}),
	)
}
