package ui

import (
	"fmt"
	"strings"

	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

// secretRow is one CI secret: its name, where its value comes from and
// buttons to copy either.
type secretRow struct {
	root   *Root
	app    *vault.App
	secret vault.Effective

	copyName   *iconButton
	copyValue  *pillButton
	edit       *iconButton
	profile    *pillButton
	remove     *iconButton
	push       *iconButton
	include    *giode.SwitchElement // inherited globals: whether the app gets it
	includeTip *giode.TooltipElement
}

func newSecretRow(r *Root) *secretRow {
	s := &secretRow{root: r}
	s.copyName = newIconButton("copy", "Copy name").handle(func() { r.clip.copyPlain(s.secret.Name) })
	s.copyValue = newPillButton("Copy value", "braces", toneQuiet).handle(func() {
		v, err := r.data.Resolve(s.app, s.secret.CISecret)
		if err != nil {
			r.toasts.Show(giode.ToastWarning, s.secret.Name+" has "+err.Error())
			return
		}

		r.clip.copy(v, s.secret.Name)
	})
	s.profile = newPillButton("Choose profile", "profile", toneQuiet).handle(func() {
		r.profileDlg.open(s.app, s.secret.CISecret)
	})
	s.include = giode.Input.Switch("").OnChange(func(on bool) {
		a, id := s.app, s.secret.ID

		giode.AfterLayout(func() {
			before := a.SkipsGlobal(id)
			a.SetSkipsGlobal(id, !on)
			if !r.save() {
				a.SetSkipsGlobal(id, before)
			} else if on {
				r.promptForProfile(a)
			}
		})
	})
	s.includeTip = giode.Tooltip(s.include, "", giode.Styles{FontSize: 12})
	s.push = newIconButton("cloud-upload", "Push").handle(func() { r.pushSecret(s.app, s.secret.CISecret) })
	s.edit = newIconButton("pencil", "Edit secret").handle(func() {
		if s.secret.Inherited {
			r.secretDlg.openOverride(s.app, s.secret.CISecret)
		} else {
			r.secretDlg.openEdit(s.app, s.secret.CISecret)
		}
	})

	s.remove = newIconButton("trash", "Delete secret").dangerous().handle(func() {
		a, sec := s.app, s.secret.CISecret
		r.confirm.ask("Delete "+sec.Name+"?", "Only the mapping is removed from Coffer; repositories you pushed it to keep their copy.",
			"Delete", func() {
				giode.AfterLayout(func() {
					r.deleteSecret(a, sec.ID)
				})
			})
	})

	return s
}

// pushTip names where the row's push button sends the secret, or is ""
// when there's nowhere to push it.
func (s *secretRow) pushTip(a *vault.App, e vault.Effective, err error) string {
	r := s.root

	if !e.Applies() {
		return ""
	}

	tip := ""

	switch {
	case a.IsGlobals():
		n := 0

		for _, app := range r.data.Apps {
			if (app.GitHubRepo != "" || app.GitLabProject != "") && !app.SkipsGlobal(e.ID) {
				n++
			}
		}

		if n == 0 {
			return ""
		}

		tip = "Push to every linked app that gets it"
	case err != nil || len(r.data.PendingProfileSecrets(a)) != 0:
		return ""
	default:
		var repos []string

		for _, repo := range []string{a.GitHubRepo, a.GitLabProject} {
			if repo != "" {
				repos = append(repos, repo)
			}
		}

		if len(repos) == 0 {
			return ""
		}

		tip = "Push only this to " + strings.Join(repos, " and ")
	}

	if r.pushingSecret[secretKey(a, e.CISecret)] {
		s.push.setIcon("clock").SetContent("Pushing…")
	} else {
		s.push.setIcon("cloud-upload").SetContent(tip)
	}

	return tip
}

// preview hints at a value without showing it.
func preview(src vault.Source, v string, encodedSize int) string {
	switch {
	case encodedSize > 0:
		return fmt.Sprintf("%.1f KB", float64(encodedSize)/1024)
	case v == "":
		return ""
	case src == vault.SourceBundleID || src == vault.SourceTeamID || src == vault.SourceKeyID:
		return v
	}

	return "••••••••"
}
