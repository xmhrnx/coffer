package ui

import (
	"fmt"

	"coffer/internal/vault"
	"coffer/ui/controls"

	"github.com/xmhrnx/giode/v2"
)

// secretsSection lists the repository secrets an app's CI reads, with
// buttons to add them and push them all to GitHub or GitLab.
type secretsSection struct {
	root       *Root
	add        *controls.Pill
	standard   *controls.Pill
	pushGitHub *controls.Pill
	pushGitLab *controls.Pill
	link       *controls.Pill
}

func newSecretsSection(r *Root) *secretsSection {
	s := &secretsSection{root: r}
	s.bindControls()
	return s
}

func (s *secretsSection) onAdd() {
	r := s.root

	if a := r.selected(); a != nil {
		r.secretDlg.openNew(a)
	}
}

func (s *secretsSection) onStandard() {
	r := s.root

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
}

func (s *secretsSection) onPushGitHub() { s.root.push(forgeGitHub) }

func (s *secretsSection) onPushGitLab() { s.root.push(forgeGitLab) }

func (s *secretsSection) onLink() {
	r := s.root

	if a := r.selected(); a != nil {
		r.appDlg.openEdit(a)
	}
}

func (s *secretsSection) view(a *vault.App) giode.Element {
	r := s.root
	effective := r.data.EffectiveSecrets(a)

	rows := make([]giode.Element, 0, len(effective)*2)
	for i, e := range effective {
		if i > 0 {
			rows = append(rows, controls.Rule())
		}

		row := r.rows.secrets.Get(a.ID+"/"+e.ID, func() *secretRow { return newSecretRow(r) })
		rows = append(rows, row.with(a, e))
	}

	sub := "Edit a global here to override it for this app only."
	if a.IsGlobals() {
		sub = "Every app inherits these. An app's own secret with the same name wins."
	}

	return s.section(a, rows, sub)
}
