package ui

import (
	"context"
	"errors"
	"strings"
	"time"

	"coffer/internal/updates"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/notification"
	"github.com/xmhrnx/giode/v2/system/open"
)

// All state changes happen on the UI thread. Keep only public release
// information across locks, and never wake a locked window to check.
type updateChecks struct {
	installed string
	available string
	notified  string
	status    string
	next      time.Time
	timer     *time.Timer
	run       runGuard
}

func (u *updateChecks) stop() {
	u.run.stop()
	if u.timer != nil {
		u.timer.Stop()
		u.timer = nil
	}
}

func (r *Root) scheduleUpdates() {
	u := &r.updates
	if r.all == nil || r.all.UpdateChecksDisabled || u.installed == "" || u.run.cancel != nil || u.timer != nil {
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
	if r.all == nil || (!manual && r.all.UpdateChecksDisabled) || u.run.cancel != nil {
		return
	}
	if u.installed == "" {
		r.openRelease()
		return
	}
	u.stop()
	ctx, id := u.run.begin(r.session)
	installed := u.installed
	go func() {
		tag, err := updates.Check(ctx, installed)
		r.app.Post(func() {
			if !u.run.current(id) || ctx.Err() != nil {
				return
			}
			u.run.stop()
			notify := u.record(tag, err, time.Now())
			r.scheduleUpdates()
			if !notify {
				return
			}
			message := "Coffer " + u.versionLabel() + " is available"
			r.toasts.ShowAction(giode.ToastInfo, message, "View release", r.openRelease)
			if !manual && !r.app.Focused() {
				go func() { _ = notification.Notify(r.app, message, "Open Coffer Settings to view the release.") }()
			}
		})
	}()
}

// Retain a known update across temporary network failures. Notify once per
// version per launch, even when a user locks and unlocks repeatedly.
func (u *updateChecks) record(tag string, err error, now time.Time) bool {
	u.next = now.Add(24 * time.Hour)
	switch {
	case errors.Is(err, updates.ErrPending):
		u.available = ""
		u.status = "Waiting for the release package."
		u.next = now.Add(15 * time.Minute)
	case err != nil:
		u.status = "Couldn’t check for updates. Try again."
		u.next = now.Add(time.Hour)
	case tag == "":
		u.available = ""
		u.status = "You’re up to date."
	default:
		u.available = tag
		u.status = u.versionLabel() + " is available."
		if tag != u.notified {
			u.notified = tag
			return true
		}
	}
	return false
}

func (u *updateChecks) versionLabel() string { return "v" + strings.TrimPrefix(u.available, "v") }

func (r *Root) openRelease() {
	if r.all == nil {
		return
	}
	url := updates.Page(r.updates.available)
	session := r.session
	go func() {
		ctx, cancel := context.WithTimeout(session, 10*time.Second)
		defer cancel()
		if err := open.URL(ctx, r.app, url); err != nil && session.Err() == nil {
			r.toasts.Show(giode.ToastWarning, "Couldn’t open the browser. Visit github.com/xmhrnx/coffer/releases.")
		}
	}()
}
