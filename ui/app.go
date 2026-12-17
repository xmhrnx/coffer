// Package ui coordinates the Coffer window, vault session and user actions.
package ui

import (
	"context"
	"time"

	"coffer/internal/vault"
	"coffer/ui/controls"
	"coffer/ui/platform"

	"github.com/xmhrnx/giode/v2"
)

// Root owns Coffer's state and builds its view.
type Root struct {
	app   *giode.App
	store platform.Vault

	all          *vault.Data  // the whole vault; nil while locked
	data         *vault.Space // the profile shown; nil while locked
	rows         *vaultRows
	selectedID   string
	cancelUnlock context.CancelFunc
	lockErr      string
	lockTimer    *time.Timer
	trimTimer    *time.Timer
	lockGen      int // counts auto-lock timers, so a stopped one that already fired does nothing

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
	confirm *controls.Confirm

	spaceDlg      *spaceDialog
	exportDlg     *exportDialog
	importDlg     *importDialog
	repoDlg       *repoDialog
	secretDlg     *secretDialog
	profileDlg    *profileDialog
	updates       updateChecks
	settingsDlg   *settingsDialog
	orchard       orchardLink
	installDlg    *installDialog
	pushing       map[pushTarget]bool
	pushProgress  map[pushTarget]string
	pushingSecret map[string]bool // single secrets being pushed, by secretKey
}

// New creates the interface for app, reading and writing store.
func New(app *giode.App, store platform.Vault) (*Root, error) {
	if err := setupTheme(); err != nil {
		return nil, err
	}

	r := &Root{app: app, store: store, pushing: map[pushTarget]bool{}, pushProgress: map[pushTarget]string{}, pushingSecret: map[string]bool{}}
	r.updates.installed = giode.AppVersion
	r.startSession()
	r.bindControls()
	r.clip = newClipboardGuard(app, r.toasts)
	r.frame = newWindowFrame(r)
	r.lock = newLockScreen(r)
	r.sidebar = newSidebar(r)
	r.detail = newAppView(r)
	r.appDlg = newAppDialog(r)
	r.itemDlg = newItemDialog(r)
	r.confirm = controls.NewConfirm()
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
	r.trimWhenIdle()
	giode.Shortcuts(
		giode.Shortcut("Mod+L", r.lockSoon),
		giode.Shortcut("Mod+N", func() {
			if r.data != nil {
				r.appDlg.openNew()
			}
		}),
	)

	return r.window()
}
