package ui

import (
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
