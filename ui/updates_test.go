package ui

import (
	"errors"
	"testing"
	"time"

	"coffer/internal/updates"
	"gioui.org/io/input"
)

func TestUpdateNotifications(t *testing.T) {
	var u updateChecks
	now := time.Now()
	if !u.record("v1.1.0", nil, now) || u.record("v1.1.0", nil, now) || u.next.Sub(now) != 24*time.Hour {
		t.Fatal("expected one notification and a daily check")
	}
	if u.record("", updates.ErrCheck, now) || u.available != "v1.1.0" || u.next.Sub(now) != time.Hour {
		t.Fatal("network errors should retain the known update and schedule a retry")
	}
	if u.record("", updates.ErrPending, now) || u.available != "" || u.next.Sub(now) != 15*time.Minute {
		t.Fatal("wait for the new package to be published")
	}
	if !u.record("v1.2.0", nil, now) || u.available != "v1.2.0" {
		t.Fatal("missing notification for the next release")
	}
	if u.record("", nil, now) || u.available != "" {
		t.Fatal("up-to-date result should clear the release link")
	}
}

func TestUpdateSettingsAndLock(t *testing.T) {
	r, _ := testWindow(t)
	u := &r.updates
	t.Cleanup(u.stop)
	u.installed = "1.0.0"
	u.record("v1.1.0", nil, time.Now())
	r.scheduleUpdates()
	if u.timer == nil {
		t.Fatal("checks should be enabled for existing vaults")
	}
	store := &settingsTestVault{err: errors.New("save failed")}
	r.store = store
	d := r.settingsDlg
	d.open("")
	labels := renderWindow(r, new(input.Router))
	for _, label := range []string{"View release", "Check for updates", "Save"} {
		if labels[label].Bounds.Empty() {
			t.Errorf("missing %q", label)
		}
	}
	d.autoUpdates.SetChecked(false)
	d.commit()
	if r.all.UpdateChecksDisabled || u.timer == nil {
		t.Fatal("failed save changed the schedule")
	}
	store.err = nil
	d.commit()
	r.scheduleUpdates()
	if !r.all.UpdateChecksDisabled || u.timer != nil {
		t.Fatal("disabled checks should leave no timers")
	}
	if renderWindow(r, new(input.Router))["Update available"].Bounds.Empty() {
		t.Fatal("known release should still be accessible in the sidebar")
	}
	d.open("")
	if d.autoUpdates.Checked() {
		t.Fatal("opt-out lost on reopen")
	}
	d.autoUpdates.SetChecked(true)
	d.commit()
	if u.timer == nil || r.all.UpdateChecksDisabled {
		t.Fatal("checks did not resume")
	}
	r.lockNow()
	r.scheduleUpdates()
	if u.timer != nil || u.run.cancel != nil {
		t.Fatal("checks should stop while locked")
	}
}

func TestLockCancelsUpdateRequest(t *testing.T) {
	r, _ := testWindow(t)
	ctx, id := r.updates.run.begin(r.session)
	r.lockNow()
	if ctx.Err() == nil || r.updates.run.current(id) {
		t.Fatal("late responses must be ignored")
	}
}
