package ui

import (
	"errors"
	"io"
	"path/filepath"

	"coffer/internal/vault"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
)

// maxExportSize caps what an import reads.
const maxExportSize = 256 << 20

// importDialog reads an export file: choose it, enter its passphrase,
// see what it adds and replaces, then import.
type importDialog struct {
	root   *Root
	isOpen bool
	dialog *giode.DialogElement
	busy   bool
	err    string

	fileName string
	file     []byte
	spaces   []*vault.Space // once opened

	pick   *giode.PressableElement
	pass   *giode.InputElement
	cancel *pillButton
	next   *pillButton
	run    runGuard // the export, decrypt or file read under way
}

func newImportDialog(r *Root) *importDialog {
	d := &importDialog{root: r}
	d.pick = giode.Pressable(d.fileZone).Label("Choose an export file").OnPrimaryClick(func(giode.ClickEvent) { d.chooseFile() })
	d.pass = giode.Input.Text("The passphrase it was exported with", fieldStyles).Password(true).Submit(func(string) { d.commit() })
	d.cancel = newPillButton("Cancel", "", toneQuiet).large().handle(d.close)
	d.next = newPillButton("Open", "lock", tonePrimary).large().handle(d.commit)
	d.dialog = giode.Dialog(&d.isOpen, d.content, dialogPanel.With(giode.Styles{Width: 480})).Padding(giode.UniformInset(24))

	return d
}

func (d *importDialog) open() {
	d.reset()
	d.isOpen = true
}

// openPath opens the dialog with a dropped file.
func (d *importDialog) openPath(path string) {
	d.open()
	_, run := d.run.begin(d.root.session)

	go func() {
		data, err := readCapped(path, maxExportSize)

		d.root.app.Post(func() {
			if d.run.current(run) {
				d.setFile(filepath.Base(path), data, err)
			}
		})
	}()
}

func (d *importDialog) reset() {
	d.run.stop()
	d.err, d.busy = "", false
	d.fileName, d.file, d.spaces = "", nil, nil
	d.pass.SetText("")
	d.next.set("Open", "lock").setDisabled(false)
}

func (d *importDialog) close() {
	d.isOpen = false
	d.reset()
}

// Layout lays the dialog out; it paints over the window while open.
func (d *importDialog) Layout(gtx layout.Context) layout.Dimensions { return d.dialog.Layout(gtx) }

func (d *importDialog) chooseFile() {
	if d.busy {
		return
	}

	ctx, run := d.run.begin(d.root.session)
	go func() {
		picked, err := files.Pick(ctx, d.root.app, files.PickOptions{Types: []string{vault.ExportExt}})
		if errors.Is(err, giode.ErrCanceled) || (err == nil && len(picked) == 0) {
			return
		}

		var (
			name string
			data []byte
		)

		if err == nil {
			f := picked[0]
			name = f.Name
			data, err = io.ReadAll(io.LimitReader(f, maxExportSize+1))
			_ = f.Close()

			if err == nil && len(data) > maxExportSize {
				err = errors.New("the file is too large to be a Coffer export")
			}
		}

		d.root.app.Post(func() {
			if d.run.current(run) {
				d.setFile(name, data, err)
			}
		})
	}()
}

func (d *importDialog) setFile(name string, data []byte, err error) {
	d.reset()

	if err != nil {
		d.err = err.Error()
		return
	}

	d.fileName, d.file = name, data
	d.pass.Focus()
}

func (d *importDialog) commit() {
	r := d.root
	switch {
	case d.busy:
	case d.file == nil:
		d.err = "Choose an export file first."
	case d.spaces == nil:
		file, pass := d.file, d.pass.Text()
		d.busy, d.err = true, ""
		d.next.set("Decrypting…", "lock").setDisabled(true)
		_, run := d.run.begin(r.session)

		go func() {
			spaces, err := vault.OpenExport(file, pass)

			releaseMemory()
			r.app.Post(func() {
				if !d.run.current(run) {
					return // closed, locked or another file chosen: drop what was decrypted
				}

				d.busy = false
				d.next.setDisabled(false)

				if err != nil {
					d.next.set("Open", "lock")
					d.err = sentence(err.Error())

					return
				}

				d.spaces = spaces
				d.pass.SetText("")
				d.next.set("Import "+plural(len(spaces), "profile"), "upload")
			})
		}()
	default:
		spaces := d.spaces
		if r.updateProfiles(func(data *vault.Data) { data.Import(spaces) }) {
			d.close()
			r.toasts.Show(giode.ToastSuccess, "Imported "+plural(len(spaces), "profile"))
		}
	}
}
