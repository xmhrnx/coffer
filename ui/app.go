// Package ui is Coffer's interface: the lock screen, the app list and
// the vault's contents.
package ui

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/xmhrnx/giode"

	"coffer/internal/vault"
	"coffer/ui/platform"
)

// autoLockAfter is how long the window may stay in the background before
// the vault locks itself.
const autoLockAfter = 5 * time.Minute

// Root owns Coffer's state and builds its view.
type Root struct {
	app   *giode.App
	store platform.Vault

	data       *vault.Data // nil while locked
	selectedID string
	unlocking  bool
	lockErr    string
	lockTimer  *time.Timer

	toasts  *giode.ToasterElement
	clip    *clipboardGuard
	frame   *windowFrame
	lock    *lockScreen
	sidebar *sidebar
	detail  *appView
	appDlg  *appDialog
	itemDlg *itemDialog
	confirm *confirmDialog

	secretDlg    *secretDialog
	connDlg      *connectionsDialog
	installDlg   *installDialog
	pushing      map[forgeKind]bool
	pushProgress map[forgeKind]string
}

// New creates the interface for app, reading and writing store.
func New(app *giode.App, store platform.Vault) (*Root, error) {
	if err := setupTheme(); err != nil {
		return nil, err
	}
	r := &Root{app: app, store: store, pushing: map[forgeKind]bool{}, pushProgress: map[forgeKind]string{}}
	r.toasts = giode.Toaster().Placement(giode.ToastBottomEnd).Duration(3500 * time.Millisecond).Max(3)
	r.clip = newClipboardGuard(app, r.toasts)
	r.frame = newWindowFrame(r)
	r.lock = newLockScreen(r)
	r.sidebar = newSidebar(r)
	r.detail = newAppView(r)
	r.appDlg = newAppDialog(r)
	r.itemDlg = newItemDialog(r)
	r.confirm = newConfirmDialog()
	r.secretDlg = newSecretDialog(r)
	r.connDlg = newConnectionsDialog(r)
	r.installDlg = newInstallDialog(r)
	return r, nil
}

// View builds the window's contents for the current frame.
func (r *Root) View() giode.Element {
	giode.Shortcuts(
		giode.Shortcut("Mod+L", r.lockNow),
		giode.Shortcut("Mod+N", func() {
			if r.data != nil {
				r.appDlg.openNew()
			}
		}),
	)
	var body giode.Element
	if r.data == nil {
		body = giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, r.lock)
	} else {
		body = giode.Row(giode.Styles{Width: -1, FlexGrow: 1, Wrap: giode.WrapNoWrap, Align: giode.AlignStretch},
			r.sidebar.view(),
			r.detail.view(),
		)
	}
	return giode.Stack(giode.Styles{Width: -1, Height: -1, Background: "theme.background"},
		r.frame.view(),
		body,
		r.appDlg,
		r.itemDlg,
		r.secretDlg,
		r.connDlg,
		r.installDlg,
		r.confirm,
		r.toasts,
	)
}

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
			r.data = data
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
	r.connDlg.close()
	r.installDlg.isOpen = false
	r.data = nil
	r.store.Lock()
	r.detail.reset()
}

// FocusChanged starts the auto-lock countdown while the window is in
// the background, and stops it when the window comes back.
func (r *Root) FocusChanged(focused bool) {
	if r.lockTimer != nil {
		r.lockTimer.Stop()
		r.lockTimer = nil
	}
	if !focused {
		r.lockTimer = time.AfterFunc(autoLockAfter, func() { r.app.Post(r.lockNow) })
	}
}

// Suspended locks the vault when the computer goes to sleep.
func (r *Root) Suspended() { r.app.Post(r.lockNow) }

// FilesDropped adds dropped files to the selected app.
func (r *Root) FilesDropped(paths []string) {
	a := r.selected()
	if a == nil || len(paths) == 0 {
		return
	}
	r.itemDlg.openWithPath(a, paths[0])
}

// save writes the vault, reporting a failure.
func (r *Root) save() bool {
	if err := r.store.Save(r.data); err != nil {
		r.toasts.Show(giode.ToastError, "Couldn't save: "+err.Error())
		return false
	}
	return true
}

func (r *Root) selected() *vault.App {
	if r.data == nil {
		return nil
	}
	return r.data.FindApp(r.selectedID)
}

func (r *Root) selectApp(id string) {
	if r.selectedID != id {
		r.detail.reset()
	}
	r.selectedID = id
}

func (r *Root) selectFirst() {
	r.selectedID = ""
	if apps := r.data.SortedApps(""); len(apps) > 0 {
		r.selectedID = apps[0].ID
	}
}

// deleteApp asks, then removes the app and everything it holds.
func (r *Root) deleteApp(a *vault.App) {
	r.confirm.ask("Delete "+a.Name+"?",
		"Its profiles, certificates, keys and passwords are removed from the vault. This can't be undone.",
		"Delete app", func() {
			r.data.RemoveApp(a.ID)
			if r.save() {
				r.selectFirst()
				r.toasts.Show(giode.ToastInfo, a.Name+" deleted")
			}
		})
}

// deleteItem asks, then removes one item from an app.
func (r *Root) deleteItem(a *vault.App, it *vault.Item) {
	r.confirm.ask("Delete "+it.Name+"?", "It's removed from "+a.Name+". This can't be undone.", "Delete", func() {
		giode.AfterLayout(func() {
			a.RemoveItem(it.ID)
			r.save()
		})
	})
}
