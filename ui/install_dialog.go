package ui

import (
	"context"
	"time"

	"coffer/internal/keychain"
	"coffer/internal/vault"
	"coffer/ui/controls"
	"coffer/ui/items"
	"coffer/ui/theme"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
)

// installDialog installs a certificate into this Mac's login keychain
// and fixes its trust, showing each step as it runs.
type installDialog struct {
	root    *Root
	isOpen  bool
	dialog  *giode.DialogElement
	item    *vault.Item
	steps   []keychain.Step
	running bool
	run     runGuard
	failed  bool
	done    bool

	spin    giode.Element
	close   *controls.Pill
	install *controls.Pill
}

func newInstallDialog(r *Root) *installDialog {
	d := &installDialog{root: r}
	d.spin = giode.Spinner(giode.Styles{Width: 16, Height: 16, Color: "theme.primary"})
	d.close = controls.NewPill("Close", "", controls.Quiet).Large().Handle(d.hide)
	d.install = controls.NewPill("Install & fix trust", "shield", controls.Primary).Large().Handle(d.start)
	d.dialog = giode.Dialog(&d.isOpen, d.content, theme.DialogPanel.With(giode.Styles{Width: 540})).Padding(giode.UniformInset(24))

	return d
}

// open shows the dialog for it; with run set the install starts at once.
func (d *installDialog) open(it *vault.Item, run bool) {
	d.run.stop()
	d.item, d.steps, d.running, d.failed, d.done = it, nil, false, false, false

	d.isOpen = true
	if run {
		d.start()
	}
}

// stop closes the dialog, cancelling an install under way; locking the
// vault calls it.
func (d *installDialog) stop() {
	d.run.stop()
	d.running, d.isOpen = false, false
}

func (d *installDialog) hide() {
	if !d.running {
		d.isOpen = false
	}
}

// Layout lays the dialog out; it paints over the window while open.
func (d *installDialog) Layout(gtx layout.Context) layout.Dimensions { return d.dialog.Layout(gtx) }

func (d *installDialog) start() {
	if d.running || d.item == nil {
		return
	}

	it := d.item
	req := keychain.Request{FileName: it.FileName, Data: it.Data, Password: it.Password, IsP12: it.Kind == vault.KindP12}
	d.steps, d.running, d.failed, d.done = nil, true, false, false
	app := d.root.app

	ctx, run := d.run.begin(d.root.session)
	go func() {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()

		err := keychain.Install(ctx, req, func(s keychain.Step) {
			app.Post(func() {
				if d.run.current(run) {
					d.steps = append(d.steps, s)
				}
			})
		})

		app.Post(func() {
			if !d.run.current(run) {
				return
			}

			d.running, d.done, d.failed = false, true, err != nil
			if err == nil {
				d.root.toasts.Show(giode.ToastSuccess, it.Name+" is installed and trusted")
			}
		})
	}()
}

func (d *installDialog) content() giode.Element {

	return items.Installer{
		Item:    d.item,
		Steps:   d.steps,
		Running: d.running,
		Done:    d.done,
		Spin:    d.spin,
		Install: d.install,
		Close:   d.close,
	}.View()
}
