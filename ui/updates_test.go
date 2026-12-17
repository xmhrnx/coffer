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
	if !u.record(updates.Release{Tag: "v1.1.0"}, nil, now) || u.record(updates.Release{Tag: "v1.1.0"}, nil, now) || u.next.Sub(now) != 24*time.Hour {
		t.Fatal("expected one notification and a daily check")
	}
	if u.record(updates.Release{}, updates.ErrCheck, now) || u.available.Tag != "v1.1.0" || u.next.Sub(now) != time.Hour {
		t.Fatal("network errors should retain the known update and schedule a retry")
	}
	if u.record(updates.Release{}, updates.ErrPending, now) || u.available.Tag != "" || u.next.Sub(now) != 15*time.Minute {
		t.Fatal("wait for the new package to be published")
	}
	if !u.record(updates.Release{Tag: "v1.2.0"}, nil, now) || u.available.Tag != "v1.2.0" {
		t.Fatal("missing notification for the next release")
	}
	if u.record(updates.Release{}, nil, now) || u.available.Tag != "" {
		t.Fatal("up-to-date result should clear the release link")
	}
}

func TestUpdateSettingsAndLock(t *testing.T) {
	r, _ := testWindow(t)
	u := &r.updates
	t.Cleanup(u.stop)
	u.installed = "1.0.0"
	u.record(updates.Release{Tag: "v1.1.0"}, nil, time.Now())
	r.scheduleUpdates()
	if u.timer == nil {
		t.Fatal("checks should be enabled for existing vaults")
	}
	store := &settingsTestVault{err: errors.New("save failed")}
	r.store = store
	d := r.settingsDlg
	d.open("")
	labels := renderWindow(r, new(input.Router))
	for _, label := range []string{"Update now", "Check for updates", "Save"} {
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

func TestLockCancelsDownloadWithoutWaitingForNetwork(t *testing.T) {
	r, _ := testWindow(t)
	canceled := make(chan struct{})
	result := make(chan updateResult, 1)
	r.updates.transfer = &updateTransfer{cancel: func() { close(canceled) }, result: result}
	r.lockNow()
	select {
	case <-canceled:
	default:
		t.Fatal("lock did not cancel the download")
	}
	if r.updates.active() || r.all != nil {
		t.Fatal("lock retained a download or the vault")
	}
	// The worker can finish after the vault has been cleared.
	result <- updateResult{pkg: &updates.Package{}}
	r.Shutdown()
}

func TestUpdateInstallGuards(t *testing.T) {
	r, _ := testWindow(t)
	u, d := &r.updates, r.settingsDlg
	u.installed = "1.0.0"
	u.record(updates.Release{Tag: "v1.1.0"}, nil, time.Now())
	u.ready = &updates.Package{}
	d.open("")
	labels := renderWindow(r, new(input.Router))
	for _, label := range []string{updates.InstallLabel, "Discard"} {
		if labels[label].Bounds.Empty() {
			t.Fatalf("missing %q", label)
		}
	}
	d.githubToken.SetText("unsaved")
	r.installUpdate()
	if u.ready == nil || r.all == nil || !d.Opened() {
		t.Fatal("installation discarded unsaved settings")
	}
	d.close()
	d.open("")
	if d.hasChanges() {
		t.Fatal("fresh Settings dialog unexpectedly dirty")
	}
	r.pushingSecret["active"] = true
	r.installUpdate()
	if u.ready == nil || r.all == nil || u.installing {
		t.Fatal("interrupted an active push")
	}
	delete(r.pushingSecret, "active")
	r.lockNow()
	if u.active() || u.ready != nil {
		t.Fatal("lock retained staged installer")
	}
}

func TestInstallingKeepsVaultLocked(t *testing.T) {
	r, _ := testWindow(t)
	r.lockNow()
	r.updates.installing = true
	r.Unlock()
	if r.cancelUnlock != nil || r.CloseRequested() {
		t.Fatal("unlock or close allowed during installation")
	}
	r.lock.asked = true
	r.lock.method = "Touch ID"
	if !renderWindow(r, new(input.Router))["Unlock"].Bounds.Empty() {
		t.Fatal("unlock still visible during installation")
	}
}
