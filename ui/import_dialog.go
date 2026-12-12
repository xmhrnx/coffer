package ui

import (
	"errors"
	"io"
	"path/filepath"

	"coffer/internal/vault"
	"coffer/ui/controls"
	"coffer/ui/format"
	"coffer/ui/theme"
	"coffer/ui/transfer"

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
	cancel *controls.Pill
	next   *controls.Pill
	run    runGuard // the export, decrypt or file read under way
}

func newImportDialog(r *Root) *importDialog {
	d := &importDialog{root: r}
	d.pick = giode.Pressable(d.fileZone).Label("Choose an export file").OnPrimaryClick(func(giode.ClickEvent) { d.chooseFile() })
	d.pass = giode.Input.Text("The passphrase it was exported with", theme.Field).Password(true).Submit(func(string) { d.commit() })
	d.cancel = controls.NewPill("Cancel", "", controls.Quiet).Large().Handle(d.close)
	d.next = controls.NewPill("Open", "lock", controls.Primary).Large().Handle(d.commit)
	d.dialog = giode.Dialog(&d.isOpen, d.content, theme.DialogPanel.With(giode.Styles{Width: 480})).Padding(giode.UniformInset(24))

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
	d.next.Set("Open", "lock").SetDisabled(false)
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
		d.next.Set("Decrypting…", "lock").SetDisabled(true)
		_, run := d.run.begin(r.session)

		go func() {
			spaces, err := vault.OpenExport(file, pass)

			releaseMemory()
			r.app.Post(func() {
				if !d.run.current(run) {
					return // closed, locked or another file chosen: drop what was decrypted
				}

				d.busy = false
				d.next.SetDisabled(false)

				if err != nil {
					d.next.Set("Open", "lock")
					d.err = format.Sentence(err.Error())

					return
				}

				d.spaces = spaces
				d.pass.SetText("")
				d.next.Set("Import "+format.Count(len(spaces), "profile"), "upload")
			})
		}()
	default:
		spaces := d.spaces
		if r.updateProfiles(func(data *vault.Data) { data.Import(spaces) }) {
			d.close()
			r.toasts.Show(giode.ToastSuccess, "Imported "+format.Count(len(spaces), "profile"))
		}
	}
}

func (d *importDialog) fileZone(s giode.PressState) giode.Element {
	return transfer.FilePicker(s, d.fileName, len(d.file), d.file != nil)
}

func (d *importDialog) content() giode.Element {

	return transfer.Import{
		Vault:  d.root.all,
		Spaces: d.spaces,
		Picked: d.file != nil,
		Pick:   d.pick,
		Pass:   d.pass,
		Cancel: d.cancel,
		Next:   d.next,
		Err:    d.err,
	}.View()
}
