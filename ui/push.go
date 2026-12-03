package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/xmhrnx/giode"

	"coffer/internal/forge"
	"coffer/internal/vault"
)

// forgeKind names a service secrets are pushed to.
type forgeKind string

const (
	forgeGitHub forgeKind = "GitHub"
	forgeGitLab forgeKind = "GitLab"
)

func (r *Root) pushLabel(k forgeKind) string {
	if p := r.pushProgress[k]; p != "" {
		return p
	}
	return "Push to " + string(k)
}

// push resolves the selected app's secrets and, once confirmed, writes
// them to its repository.
func (r *Root) push(k forgeKind) {
	a := r.selected()
	if a == nil || r.pushing[k] {
		return
	}
	acc := r.data.Accounts
	var p forge.Pusher
	var repo string
	switch k {
	case forgeGitHub:
		repo = a.GitHubRepo
		if acc.GitHubToken != "" {
			p = forge.GitHub{Token: acc.GitHubToken}
		}
	case forgeGitLab:
		repo = a.GitLabProject
		if acc.GitLabToken != "" {
			p = forge.GitLab{Token: acc.GitLabToken, BaseURL: acc.GitLabURL}
		}
	}
	if p == nil {
		r.connDlg.open("Add a " + string(k) + " token to push secrets")
		return
	}
	values, missing := r.data.ResolveAll(a)
	if len(values) == 0 {
		r.toasts.Show(giode.ToastWarning, "No secrets with values to push")
		return
	}
	msg := fmt.Sprintf("%d secrets go to %s. Secrets there with the same names are replaced; others are left alone.", len(values), repo)
	if len(missing) > 0 {
		msg += "\n\nLeft out, without a value: " + strings.Join(missing, ", ")
	}
	r.confirm.askAction(fmt.Sprintf("Push to %s?", k), msg, "Push "+fmt.Sprint(len(values)), "cloud-upload", func() {
		r.runPush(k, p, a, repo, values)
	})
}

func (r *Root) runPush(k forgeKind, p forge.Pusher, a *vault.App, repo string, values map[string]string) {
	r.pushing[k] = true
	r.pushProgress[k] = "Pushing…"
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		err := p.Push(ctx, repo, values, func(done, total int) {
			r.app.Post(func() { r.pushProgress[k] = fmt.Sprintf("Pushing %d/%d…", done, total) })
		})
		r.app.Post(func() {
			r.pushing[k] = false
			r.pushProgress[k] = ""
			if err != nil {
				r.toasts.Show(giode.ToastError, string(k)+": "+err.Error())
				return
			}
			r.toasts.Show(giode.ToastSuccess, fmt.Sprintf("Pushed %d secrets to %s", len(values), repo))
		})
	}()
}
