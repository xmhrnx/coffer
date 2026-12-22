package ui

import (
	"coffer/internal/selfupdate"
	"errors"
	"github.com/xmhrnx/giode/autoupdate"
	"strings"
	"time"

	"coffer/internal/updates"

	"github.com/xmhrnx/giode/v2"
)

// All state changes happen on the UI thread. Keep only public release
// information across locks, and never wake a locked window to check.
type updateChecks struct {
	installed string
	available updates.Release
	updateInstall
	notified string
	status   string
	next     time.Time
	timer    *time.Timer
	run      runGuard
}

func (u *updateChecks) stop() {
	u.stopChecks()
	u.discard()
}

func (u *updateChecks) stopChecks() {
	u.run.stop()
	if u.timer != nil {
		u.timer.Stop()
		u.timer = nil
	}
}

func (r *Root) scheduleUpdates() {
	u := &r.updates
	if r.all == nil || u.active() || r.all.UpdateChecksDisabled || u.installed == "" || u.run.cancel != nil || u.timer != nil {
		return
	}
	delay := time.Until(u.next)
	if delay <= 0 {
		r.checkUpdates(false)
		return
	}
	session := r.session
	u.timer = time.AfterFunc(delay, func() {
		r.app.Post(func() {
			if session.Err() == nil && time.Now().After(u.next) {
				r.checkUpdates(false)
			}
		})
	})
}

func (r *Root) checkUpdates(manual bool) {
	u := &r.updates
	if r.all == nil || u.active() || (!manual && r.all.UpdateChecksDisabled) || u.run.cancel != nil {
		return
	}
	if u.installed == "" {
		return
	}
	u.stopChecks()
	ctxSession := r.session
	ctx, id := u.run.begin(ctxSession)
	installed := u.installed
	go func() {
		if !manual || autoupdate.Managed() {
			cfg := selfupdate.Config()
			message := ""
			notify := cfg.Notify
			cfg.Notify = func(status string) { message = status; notify(status) }
			tag, err := cfg.Run(ctx)
			r.app.Post(func() {
				if !u.run.current(id) || ctx.Err() != nil {
					return
				}
				u.run.stop()
				u.record(updates.Release{}, err, time.Now())
				if tag != "" {
					u.status = message
					return
				}
				r.scheduleUpdates()
			})
			return
		}
		release, err := updates.Check(ctx, installed)
		r.app.Post(func() {
			if !u.run.current(id) || ctx.Err() != nil {
				return
			}
			u.run.stop()
			notify := u.record(release, err, time.Now())
			r.scheduleUpdates()
			if !notify {
				return
			}
			message := "Coffer " + u.versionLabel() + " is available"
			r.toasts.ShowAction(giode.ToastInfo, message, "Update now", func() {
				if u.available == release && ctxSession.Err() == nil {
					r.showUpdate()
				}
			})
		})
	}()
}

// Retain a known update across temporary network failures. Notify once per
// version per launch, even when a user locks and unlocks repeatedly.
func (u *updateChecks) record(rel updates.Release, err error, now time.Time) bool {
	u.next = now.Add(24 * time.Hour)
	switch {
	case errors.Is(err, updates.ErrUnsupported):
		u.available = updates.Release{}
		u.status = "No installer for this system."
	case errors.Is(err, updates.ErrPending):
		u.available = updates.Release{}
		u.status = "Waiting for the release package."
		u.next = now.Add(15 * time.Minute)
	case err != nil:
		u.status = "Couldn’t check for updates. Try again."
		u.next = now.Add(time.Hour)
	case rel.Tag == "":
		u.available = updates.Release{}
		u.status = "You’re up to date."
	default:
		u.available = rel
		u.status = u.versionLabel() + " is available."
		if rel.Tag != u.notified {
			u.notified = rel.Tag
			return true
		}
	}
	return false
}

func (u *updateChecks) versionLabel() string { return "v" + strings.TrimPrefix(u.available.Tag, "v") }
