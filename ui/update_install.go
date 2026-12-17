package ui

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"coffer/internal/updates"

	"github.com/xmhrnx/giode/v2"
)

// The UI owns the staged package until the user chooses to install. The
// worker owns it during installation, independently of the locked vault.
type updateInstall struct {
	cleanup    sync.WaitGroup
	transfer   *updateTransfer
	ready      *updates.Package
	installing bool
	relaunch   updates.Relaunch
}

type updateTransfer struct {
	cancel context.CancelFunc
	result chan updateResult
}

type updateResult struct {
	pkg *updates.Package
	err error
}

func (u *updateInstall) active() bool {
	return u.transfer != nil || u.ready != nil || u.installing
}

// A single consumer takes the worker's result, even if locking the vault
// or shutting down races with the UI callback.
func (u *updateChecks) discard() {
	if t := u.transfer; t != nil {
		u.transfer = nil
		t.cancel()
		// Never wait for the network on the UI thread, especially when locking.
		u.cleanup.Go(func() {
			if p := (<-t.result).pkg; p != nil {
				p.Discard()
			}
		})
		u.status = "Download canceled."
	}
	if u.ready != nil {
		u.ready.Discard()
		u.ready = nil
		u.status = u.versionLabel() + " is available."
	}
}

// Sidebar and notification actions open the update controls. Installing
// always requires a separate click in Settings after verification.
func (r *Root) showUpdate() {
	if r.all == nil || r.updates.available.Tag == "" {
		return
	}
	if !r.settingsDlg.Opened() {
		r.settingsDlg.open("")
	}
	r.downloadUpdate()
}

func (r *Root) downloadUpdate() {
	u := &r.updates
	if r.all == nil || u.active() || u.run.cancel != nil || !u.available.NewerThan(u.installed) {
		return
	}
	u.stopChecks()
	ctx, cancel := context.WithCancel(r.session)
	t := &updateTransfer{cancel: cancel, result: make(chan updateResult, 1)}
	u.transfer = t
	rel, current := u.available, u.installed
	u.status = "Downloading " + rel.Tag + "…"
	go func() {
		defer cancel()
		pkg, err := rel.Download(ctx, current, func(percent int) {
			r.app.Post(func() {
				if u.transfer == t {
					u.status = fmt.Sprintf("Downloading %s · %d%%", rel.Tag, percent)
				}
			})
		})
		t.result <- updateResult{pkg, err}
		r.app.Post(func() {
			if u.transfer != t {
				return
			}
			u.transfer = nil
			result := <-t.result
			if result.err != nil {
				u.status = result.err.Error()
				r.toasts.Show(giode.ToastError, u.status)
				r.scheduleUpdates()
				return
			}
			u.ready = result.pkg
			u.status = rel.Tag + " verified. Installing locks the vault."
			if !r.settingsDlg.Opened() {
				r.toasts.ShowAction(giode.ToastInfo, "Coffer "+rel.Tag+" is ready to install", "Settings", func() {
					if u.ready == result.pkg && !r.settingsDlg.Opened() {
						r.settingsDlg.open("")
					}
				})
			}
		})
	}()
}

func (r *Root) installUpdate() {
	u := &r.updates
	if r.all == nil || !r.settingsDlg.Opened() || u.ready == nil || u.installing {
		return
	}
	if len(r.pushing)+len(r.pushingSecret)+len(r.orchard.imports) > 0 || r.installDlg.running || r.importDlg.busy || r.exportDlg.busy {
		r.toasts.Show(giode.ToastWarning, "Wait for active vault operations to finish before updating.")
		return
	}
	if r.settingsDlg.hasChanges() {
		r.toasts.Show(giode.ToastInfo, "Save or cancel your Settings changes before installing.")
		return
	}
	pkg := u.ready
	u.ready = nil
	u.installing = true
	r.lockNow()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		relaunch, err := pkg.Install(ctx)
		pkg.Discard()
		r.app.Post(func() {
			if err != nil {
				u.installing = false
				u.status = "Installation failed. Try again."
				r.lockErr = err.Error()
				return
			}
			u.relaunch = relaunch
			r.clip.clearThen(r.app.Quit)
		})
	}()
}

// Shutdown runs after Giode releases the single-instance lock.
func (r *Root) Shutdown() {
	r.updates.stop()
	r.updates.cleanup.Wait()
	if restart := r.updates.relaunch; restart != nil {
		if err := restart(); err != nil {
			log.Printf("Restarting Coffer: %v", err)
		}
	}
}
