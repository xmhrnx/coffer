package ui

import (
	"time"

	"coffer/internal/selfupdate"
)

// All state changes happen on the UI thread. Keep only public release
// information across locks, and never wake a locked window to check.
type updateChecks struct {
	installed string
	status    string
	next      time.Time
	timer     *time.Timer
	run       runGuard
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
		return
	}
	u.stopChecks()
	ctxSession := r.session
	ctx, id := u.run.begin(ctxSession)

	go func() {
		message, err := selfupdate.Updates.Check(ctx)
		r.app.Post(func() {
			if !u.run.current(id) || ctx.Err() != nil {
				return
			}
			u.run.stop()
			u.record(message, err, time.Now())
			r.scheduleUpdates()
		})
	}()
}

func (u *updateChecks) record(message string, err error, now time.Time) {
	u.status = message
	u.next = now.Add(24 * time.Hour)
	if err != nil {
		u.next = now.Add(time.Hour)
	}
}

// Shutdown cancels the session check and any download even if the OS closes
// the window.
func (r *Root) Shutdown() {
	r.updates.stopChecks()
	selfupdate.Updates.Stop()
}
