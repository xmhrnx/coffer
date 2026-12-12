package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"coffer/internal/vault"
	"coffer/ui/format"

	"github.com/xmhrnx/giode/v2"
)

func secretKey(owner *vault.App, s *vault.CISecret) string { return owner.ID + "/" + s.ID }

// pushSecret writes the one secret s to where it goes; a global asks
// first, since it can reach many repositories.
func (r *Root) pushSecret(owner *vault.App, s *vault.CISecret) {
	key := secretKey(owner, s)
	if r.pushingSecret[key] {
		return
	}

	targets, missing, blocked := r.secretTargets(owner, s)
	if len(blocked) > 0 {
		r.toasts.Show(giode.ToastWarning, "Confirm provisioning profiles before pushing · "+strings.Join(blocked, "; "))
		return
	}
	if len(targets) == 0 {
		switch {
		case len(missing) > 0:
			r.settingsDlg.open("Add a " + string(missing[0]) + " token to push secrets")
		case owner.IsGlobals():
			r.toasts.Show(giode.ToastInfo, "No app that gets "+s.Name+" is linked to a repository with a value for it")
		default:
			r.toasts.Show(giode.ToastInfo, "Link a GitHub repository or GitLab project to "+owner.Name+" first")
		}

		return
	}

	if !owner.IsGlobals() {
		r.runSecretPush(key, s.Name, targets)
		return
	}

	repos := make([]string, len(targets))
	for i, t := range targets {
		repos[i] = t.repo
	}

	msg := fmt.Sprintf("Each app's value of %s replaces the one in %s.", s.Name, strings.Join(repos, ", "))
	r.confirm.AskAction("Push "+s.Name+" to "+format.Count(len(targets), "repository")+"?", msg, "Push", "cloud-upload", func() {
		r.runSecretPush(key, s.Name, targets)
	})
}

func (r *Root) runSecretPush(key, name string, targets []secretTarget) {
	r.pushingSecret[key] = true
	session := r.session

	go func() {
		var failed []string

		for _, t := range targets {
			if session.Err() != nil {
				return
			}
			ctx, cancel := context.WithTimeout(session, time.Minute)
			err := t.p.Push(ctx, t.repo, map[string]string{name: t.value}, nil)

			cancel()

			if err != nil {
				failed = append(failed, t.repo+": "+err.Error())
			}
		}

		r.app.Post(func() {
			if session.Err() != nil {
				return
			}
			delete(r.pushingSecret, key)

			if r.data == nil {
				return // locked: the push was cancelled
			}

			switch {
			case len(failed) > 0:
				r.toasts.Show(giode.ToastError, "Couldn't push "+name+" to "+strings.Join(failed, "; "))
			case len(targets) == 1:
				r.toasts.Show(giode.ToastSuccess, "Pushed "+name+" to "+targets[0].repo)
			default:
				r.toasts.Show(giode.ToastSuccess, "Pushed "+name+" to "+format.Count(len(targets), "repository"))
			}
		})
	}()
}
