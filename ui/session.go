package ui

import (
	"context"
	"errors"
	"strings"
	"time"

	"coffer/internal/selfupdate"
	"coffer/internal/vault"
	"coffer/ui/platform"

	"github.com/xmhrnx/giode/v2"
)

// autoLockAfter is how long the window may stay in the background before
// the vault locks itself.
const autoLockAfter = 5 * time.Minute

// Unlock asks the system to confirm the owner, then opens the vault.
func (r *Root) Unlock() {
	if r.cancelUnlock != nil || r.data != nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	r.cancelUnlock = cancel
	r.lockErr = ""

	go func() {
		err := platform.Authenticate(ctx, r.app)
		var data *vault.Data
		if err == nil && ctx.Err() == nil {
			data, err = r.store.Load()
		}
		r.app.Post(func() {
			defer cancel()
			r.finishUnlock(ctx, data, err)
		})
	}()
}

// demoUnlocked is set only by the macOS sample memory check.
var demoUnlocked func(*Root)

// finishUnlock runs on the UI thread. Lock may have been requested while
// the system prompt or a blocking Keychain read was still in progress.
func (r *Root) finishUnlock(ctx context.Context, data *vault.Data, err error) {
	r.cancelUnlock = nil
	if ctx.Err() != nil {
		r.store.Lock()
		err = ctx.Err()
	}
	if err != nil {
		r.lockErr = unlockMessage(err)
		return
	}

	r.lock.method = ""
	r.rows = newVaultRows()
	r.all, r.data = data, data.CurrentSpace()
	if !data.OrchardDisabled {
		if err := r.orchard.start(); err != nil {
			r.toasts.Show(giode.ToastWarning, "Orchard is offline: "+err.Error())
		}
	}
	if r.selected() == nil {
		r.selectFirst()
	}
	r.scheduleUpdates()
	if demoUnlocked != nil {
		demoUnlocked(r)
	}
}

func unlockMessage(err error) string {
	switch {
	case errors.Is(err, context.Canceled):
		return ""
	case errors.Is(err, giode.ErrNotSupported):
		return "This computer has no system authentication Coffer can use."
	case strings.HasSuffix(err.Error(), "keychain error -128"):
		return "Keychain access was cancelled. Unlock again and choose Always Allow; your vault is untouched."
	case strings.HasSuffix(err.Error(), "keychain error -25293"), strings.HasSuffix(err.Error(), "keychain error -25308"):
		return "macOS didn't let Coffer read its key from the Keychain. Unlock again and choose Always Allow; your vault is untouched."
	}

	return err.Error()
}

// lockSoon locks once the frame being laid out is done, so the rest of
// it isn't drawn from a vault that's gone.
func (r *Root) lockSoon() { giode.AfterLayout(r.lockNow) }

// lockNow forgets everything decrypted and shows the lock screen.
func (r *Root) lockNow() {
	if r.cancelUnlock != nil {
		// Wait for finishUnlock before allowing another Load on the same store.
		r.cancelUnlock()
	}
	if r.data == nil {
		return
	}

	r.clip.clear()
	r.appDlg.close()
	r.itemDlg.close()
	r.confirm.Close()
	r.secretDlg.close()
	r.profileDlg.close()
	r.settingsDlg.close()
	r.updates.stopChecks()
	selfupdate.Updates.Cancel()
	r.orchard.stop()
	r.installDlg.stop()
	r.spaceDlg.close()
	r.exportDlg.close()
	r.importDlg.close()
	r.repoDlg.close()
	r.sidebar.spaces.menu.Close()

	r.sidebar.apps = nil
	r.rows.detach()
	r.rows, r.all, r.data = nil, nil, nil
	r.endSession()
	clear(r.pushing)
	clear(r.pushProgress)
	clear(r.pushingSecret)
	r.startSession()
	r.store.Lock()
	r.detail.reset()

	// The idle lock screen may not allocate enough to trigger another GC.
	r.trimWhenIdle()
}

// CloseRequested clears a secret copied less than a minute ago from the
// clipboard before Coffer quits, since its timer won't outlive the app.
func (r *Root) CloseRequested() bool {
	r.updates.stopChecks()
	r.orchard.stop()
	if !r.clip.holdsSecret() {
		return true
	}

	r.clip.clearThen(r.app.Quit)

	return false
}

// FocusChanged starts the auto-lock countdown while the window is in
// the background, and stops it when the window comes back.
func (r *Root) FocusChanged(focused bool) {
	r.lockGen++
	if r.lockTimer != nil {
		r.lockTimer.Stop()
		r.lockTimer = nil
	}

	if !focused {
		r.trimWhenIdle()
		gen := r.lockGen
		r.lockTimer = time.AfterFunc(autoLockAfter, func() {
			r.app.Post(func() {
				if gen == r.lockGen {
					r.lockNow()
				}
			})
		})
	}
}

// Suspended locks the vault when the computer goes to sleep.
func (r *Root) Suspended() { r.app.Post(r.lockNow) }
