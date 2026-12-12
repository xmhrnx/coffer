package ui

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"coffer/internal/forge"
	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

// forgeKind names a service secrets are pushed to.
type forgeKind string

const (
	forgeGitHub forgeKind = "GitHub"
	forgeGitLab forgeKind = "GitLab"
)

// pushTarget is one app's push to one service: each has its own
// progress.
type pushTarget struct {
	appID string
	kind  forgeKind
}

func (r *Root) pushLabel(a *vault.App, k forgeKind) string {
	if p := r.pushProgress[pushTarget{a.ID, k}]; p != "" {
		return p
	}

	return "Push to " + string(k)
}

func (r *Root) isPushing(a *vault.App, k forgeKind) bool { return r.pushing[pushTarget{a.ID, k}] }

// push resolves the selected app's secrets and, once confirmed, writes
// them to its repository.
func (r *Root) push(k forgeKind) {
	a := r.selected()
	if a == nil || r.isPushing(a, k) {
		return
	}

	if names := pendingProfileNames(r.data, a); len(names) > 0 {
		r.toasts.Show(giode.ToastWarning, "Confirm a provisioning profile for "+strings.Join(names, ", ")+" before pushing")
		return
	}

	p, repo, err := r.pusherFor(a, k)
	if errors.Is(err, errNoToken) {
		r.settingsDlg.open("Add a " + string(k) + " token to push secrets")
		return
	}

	if p == nil {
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

	r.confirm.askAction(fmt.Sprintf("Push to %s?", k), msg, "Push "+strconv.Itoa(len(values)), "cloud-upload", func() {
		r.runPush(k, p, a, repo, values)
	})
}

func (r *Root) runPush(k forgeKind, p forge.Pusher, a *vault.App, repo string, values map[string]string) {
	t := pushTarget{a.ID, k}
	r.pushing[t] = true
	r.pushProgress[t] = "Pushing…"

	session := r.session
	ctx, cancel := r.background(3 * time.Minute)
	go func() {
		defer cancel()

		err := p.Push(ctx, repo, values, func(done, total int) {
			r.app.Post(func() {
				if session.Err() == nil && r.pushing[t] {
					r.pushProgress[t] = fmt.Sprintf("Pushing %d/%d…", done, total)
				}
			})
		})

		r.app.Post(func() {
			if session.Err() != nil {
				return
			}
			delete(r.pushing, t)
			delete(r.pushProgress, t)

			if r.data == nil {
				return // locked: the push was cancelled
			}

			if err != nil {
				r.toasts.Show(giode.ToastError, a.Name+" → "+string(k)+": "+err.Error())
				return
			}

			r.toasts.Show(giode.ToastSuccess, fmt.Sprintf("Pushed %d secrets to %s", len(values), repo))
		})
	}()
}

func pendingProfileNames(sp *vault.Space, a *vault.App) []string {
	var names []string
	for _, e := range sp.PendingProfileSecrets(a) {
		names = append(names, e.Name)
	}
	return names
}
