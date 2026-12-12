package ui

import (
	"errors"
	"fmt"
	"io"
	"time"
	"unicode/utf8"

	"coffer/internal/vault"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
)

// exportDialog writes profiles to a passphrase-sealed file another
// Coffer can import.
type exportDialog struct {
	root   *Root
	isOpen bool
	dialog *giode.DialogElement
	busy   bool
	err    string

	scope   *giode.SegmentedElement
	pass    *giode.InputElement
	confirm *giode.InputElement
	cancel  *pillButton
	save    *pillButton
	run     runGuard // the export, decrypt or file read under way
}

func newExportDialog(r *Root) *exportDialog {
	d := &exportDialog{root: r}
	d.scope = giode.Input.Segmented("Every profile", "Only this profile")
	d.scope.Styles(giode.Styles{Width: -1, FontSize: 13})
	d.pass = giode.Input.Text("At least 8 characters", fieldStyles).Password(true).Submit(func(string) { d.commit() })
	d.confirm = giode.Input.Text("The same again", fieldStyles).Password(true).Submit(func(string) { d.commit() })
	d.cancel = newPillButton("Cancel", "", toneQuiet).large().handle(d.close)
	d.save = newPillButton("Export…", "download", tonePrimary).large().handle(d.commit)
	d.dialog = giode.Dialog(&d.isOpen, d.content, dialogPanel.With(giode.Styles{Width: 470})).Padding(giode.UniformInset(24))

	return d
}

func (d *exportDialog) open() {
	d.run.stop()
	d.err, d.busy = "", false
	d.scope.SetSelected(0)
	d.pass.SetText("")
	d.confirm.SetText("")
	d.save.set("Export…", "download").setDisabled(false)
	d.isOpen = true
	d.pass.Focus()
}

func (d *exportDialog) close() {
	d.isOpen = false
	d.run.stop()
	d.busy = false
	d.pass.SetText("")
	d.confirm.SetText("")
}

// Layout lays the dialog out; it paints over the window while open.
func (d *exportDialog) Layout(gtx layout.Context) layout.Dimensions { return d.dialog.Layout(gtx) }

func (d *exportDialog) spaces() []*vault.Space {
	if d.scope.Selected() == 1 {
		return []*vault.Space{d.root.data}
	}

	return d.root.all.Spaces
}

func (d *exportDialog) commit() {
	r := d.root
	if d.busy {
		return
	}

	pass := d.pass.Text()
	switch {
	case utf8.RuneCountInString(pass) < vault.MinPassphrase:
		d.err = fmt.Sprintf("Use a passphrase of at least %d characters.", vault.MinPassphrase)
		return
	case pass != d.confirm.Text():
		d.err = "The passphrases don't match."
		return
	}

	spaces := d.spaces()

	plain, err := vault.EncodeExport(spaces)
	if err != nil {
		d.err = err.Error()
		return
	}

	name := "Coffer " + time.Now().Format("2006-01-02") + vault.ExportExt
	if len(spaces) == 1 {
		name = "Coffer " + spaces[0].Name + " " + time.Now().Format("2006-01-02") + vault.ExportExt
	}

	what := plural(len(spaces), "profile")
	d.busy, d.err = true, ""
	d.save.set("Encrypting…", "lock").setDisabled(true)
	ctx, run := d.run.begin(r.session)

	go func() {
		sealed, err := vault.SealExport(plain, pass)
		clear(plain)
		releaseMemory()

		if err == nil {
			err = ctx.Err() // closed or locked while encrypting: don't ask where to save
		}

		if err == nil {
			var w io.WriteCloser

			w, err = files.Save(ctx, r.app, name)
			if err == nil {
				_, err = w.Write(sealed)
				if cerr := w.Close(); err == nil {
					err = cerr
				}
			}
		}

		r.app.Post(func() {
			if !d.run.current(run) {
				return
			}

			d.busy = false
			d.save.set("Export…", "download").setDisabled(false)

			switch {
			case errors.Is(err, giode.ErrCanceled):
			case err != nil:
				d.err = "Couldn't export: " + err.Error()
			default:
				d.close()
				r.toasts.Show(giode.ToastSuccess, "Exported "+what+". Import the file in Coffer on the other Mac.")
			}
		})
	}()
}
