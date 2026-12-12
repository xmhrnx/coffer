// Package ui is Coffer's interface: the lock screen, the app list and
// the vault's contents.
package ui

import (
	"coffer/internal/vault"
	"coffer/ui/platform"
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/xmhrnx/giode/v2"
)

// autoLockAfter is how long the window may stay in the background before
// the vault locks itself.
const autoLockAfter = 5 * time.Minute

// Root owns Coffer's state and builds its view.
type Root struct {
	app   *giode.App
	store platform.Vault

	all        *vault.Data  // the whole vault; nil while locked
	data       *vault.Space // the profile shown; nil while locked
	rows       *vaultRows
	selectedID string
	unlocking  bool
	lockErr    string
	lockTimer  *time.Timer
	lockGen    int // counts auto-lock timers, so a stopped one that already fired does nothing

	session    context.Context //nolint:containedctx // the unlocked session's lifetime, which locking ends
	endSession context.CancelFunc

	toasts  *giode.ToasterElement
	clip    *clipboardGuard
	frame   *windowFrame
	lock    *lockScreen
	sidebar *sidebar
	detail  *appView
	appDlg  *appDialog
	itemDlg *itemDialog
	confirm *confirmDialog

	spaceDlg      *spaceDialog
	exportDlg     *exportDialog
	importDlg     *importDialog
	repoDlg       *repoDialog
	secretDlg     *secretDialog
	profileDlg    *profileDialog
	settingsDlg   *settingsDialog
	orchard       orchardLink
	installDlg    *installDialog
	pushing       map[pushTarget]bool
	pushProgress  map[pushTarget]string
	pushingSecret map[string]bool // single secrets being pushed, by secretKey
}

// The rows hold pointers into decrypted apps, including their files. Giode's
// global keyed state expires after 60 unused frames, which may never happen
// while locked. Keep these caches only for the current unlock.
type vaultRows struct {
	apps    *giode.KeyedCache[string, *appRow]
	items   *giode.KeyedCache[string, *itemCard]
	secrets *giode.KeyedCache[string, *secretRow]
}

func newVaultRows() *vaultRows {
	return &vaultRows{
		apps:    giode.NewKeyedCache[string, *appRow](),
		items:   giode.NewKeyedCache[string, *itemCard](),
		secrets: giode.NewKeyedCache[string, *secretRow](),
	}
}

// Input handlers can outlive their last layout. Detach their models even
// if the renderer still holds a reference to a button or its callback.
func (v *vaultRows) detach() {
	v.apps.Range(func(_ string, row *appRow) bool {
		row.app = nil
		return true
	})
	v.items.Range(func(_ string, card *itemCard) bool {
		card.app, card.item, card.revealed = nil, nil, false
		return true
	})
	v.secrets.Range(func(_ string, row *secretRow) bool {
		row.app, row.secret = nil, vault.Effective{}
		return true
	})
}

// New creates the interface for app, reading and writing store.
func New(app *giode.App, store platform.Vault) (*Root, error) {
	if err := setupTheme(); err != nil {
		return nil, err
	}

	r := &Root{app: app, store: store, pushing: map[pushTarget]bool{}, pushProgress: map[pushTarget]string{}, pushingSecret: map[string]bool{}}
	r.startSession()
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
	r.profileDlg = newProfileDialog(r)
	r.settingsDlg = newSettingsDialog(r)
	r.orchard.root = r
	r.installDlg = newInstallDialog(r)
	r.spaceDlg = newSpaceDialog(r)
	r.exportDlg = newExportDialog(r)
	r.importDlg = newImportDialog(r)
	r.repoDlg = newRepoDialog(r)

	return r, nil
}

// View builds the window's contents for the current frame.
func (r *Root) View() giode.Element {
	giode.Shortcuts(
		giode.Shortcut("Mod+L", r.lockSoon),
		giode.Shortcut("Mod+N", func() {
			if r.data != nil {
				r.appDlg.openNew()
			}
		}),
	)

	var body giode.Element
	if r.data == nil {
		body = giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, r.lock.screen())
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
		r.profileDlg,
		r.settingsDlg,
		r.installDlg,
		r.spaceDlg,
		r.exportDlg,
		r.importDlg,
		r.repoDlg,
		r.sidebar.spaces.menu,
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

// FilesDropped opens a dropped export for importing, or adds a dropped
// file to the selected app.
func (r *Root) FilesDropped(paths []string) {
	if r.data == nil || len(paths) == 0 {
		return
	}

	if strings.EqualFold(filepath.Ext(paths[0]), vault.ExportExt) {
		r.importDlg.openPath(paths[0])
		return
	}

	if a := r.selected(); a != nil {
		r.itemDlg.openWithPath(a, paths[0])
	}
}

// switchSpace shows the profile with id.
func (r *Root) switchSpace(id string) {
	sp := r.all.FindSpace(id)
	if sp == nil || sp == r.data {
		return
	}

	r.updateProfiles(func(data *vault.Data) { data.Current = sp.ID })
}

// updateProfiles stages changes to the profile list and selection. The callback
// may replace profiles, but must not edit the contents of existing ones.
func (r *Root) updateProfiles(change func(*vault.Data)) bool {
	before := *r.all
	r.all.Spaces = slices.Clone(before.Spaces)
	change(r.all)
	if !r.save() {
		*r.all = before
		return false
	}
	r.data = r.all.CurrentSpace()
	r.sidebar.search.SetText("")
	r.selectFirst()
	r.detail.reset()
	return true
}

// save writes the vault, reporting a failure.
func (r *Root) save() bool {
	if err := r.store.Save(r.all); err != nil {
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
			apps := slices.Clone(r.data.Apps)
			r.data.RemoveApp(a.ID)
			if !r.save() {
				r.data.Apps = apps
				return
			}

			r.selectFirst()
			r.toasts.Show(giode.ToastInfo, a.Name+" deleted")
		})
}

// deleteItem asks, then removes one item from an app.
func (r *Root) deleteItem(a *vault.App, it *vault.Item) {
	r.confirm.ask("Delete "+it.Name+"?", "It's removed from "+a.Name+". This can't be undone.", "Delete", func() {
		giode.AfterLayout(func() {
			items := slices.Clone(a.Items)
			a.RemoveItem(it.ID)
			if !r.save() {
				a.Items = items
			}
		})
	})
}
