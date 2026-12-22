package ui

import (
	"errors"
	"testing"
	"time"

	"gioui.org/io/input"
)

func TestUpdateSchedule(t *testing.T) {
	var u updateChecks
	now := time.Now()
	u.record("done", nil, now)
	if u.status != "done" || u.next.Sub(now) != 24*time.Hour {
		t.Fatal("expected daily check")
	}
	u.record("failed", errors.New("offline"), now)
	if u.status != "failed" || u.next.Sub(now) != time.Hour {
		t.Fatal("expected retry")
	}
}

func TestUpdateSettingsAndLock(t *testing.T) {
	r, _ := testWindow(t)
	u := &r.updates
	t.Cleanup(u.stopChecks)
	u.installed = "1.0.0"
	u.record("Up to date", nil, time.Now())
	r.scheduleUpdates()
	if u.timer == nil {
		t.Fatal("checks should be enabled for existing vaults")
	}
	store := &settingsTestVault{err: errors.New("save failed")}
	r.store = store
	d := r.settingsDlg
	d.open("")
	labels := renderWindow(r, new(input.Router))
	for _, label := range []string{"Check for updates", "Save"} {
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
