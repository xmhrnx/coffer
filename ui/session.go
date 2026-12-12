package ui

import (
	"context"
	"errors"
	"strings"
	"time"

	"coffer/internal/vault"
	"coffer/ui/platform"

	"github.com/xmhrnx/giode/v2"
)

// autoLockAfter is how long the window may stay in the background before
// the vault locks itself.
const autoLockAfter = 5 * time.Minute

// Unlock asks the system to confirm the owner, then opens the vault.
func (r *Root) Unlock() {
	if r.unlocking || r.data != nil {
		return
	}

	r.unlocking = true
	r.lockErr = ""

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()

		err := platform.Authenticate(ctx, r.app)

		var data *vault.Data
		if err == nil {
			data, err = r.store.Load()
		}

		r.app.Post(func() {
			r.unlocking = false
			if err != nil {
				r.lockErr = unlockMessage(err)
				return
			}

			r.lock.method = ""
			r.rows = newVaultRows()
			r.all, r.data = data, data.CurrentSpace()
			if data.Orchard.Paired() {
				if err := r.orchard.start(); err != nil {
					r.toasts.Show(giode.ToastWarning, "Orchard is offline: "+err.Error())
				}
			}
			if r.selected() == nil {
				r.selectFirst()
			}
		})
	}()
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
	if r.data == nil {
		return
	}

	r.clip.clear()
	r.appDlg.close()
	r.itemDlg.close()
	r.confirm.close()
	r.secretDlg.close()
	r.profileDlg.close()
	r.settingsDlg.close()
	r.orchard.stop()
	r.installDlg.stop()
	r.spaceDlg.close()
	r.exportDlg.close()
	r.importDlg.close()
	r.repoDlg.close()
	r.sidebar.spaces.menu.Close()

	// Hidden dialogs can still own apps or closures over a whole profile.
	r.appDlg.editing = nil
	r.itemDlg.app = nil
	r.confirm.onConfirm = nil
	r.installDlg.item = nil
	r.spaceDlg.editing = nil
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
	go releaseMemory()
}

// CloseRequested clears a secret copied less than a minute ago from the
// clipboard before Coffer quits, since its timer won't outlive the app.
func (r *Root) CloseRequested() bool {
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
