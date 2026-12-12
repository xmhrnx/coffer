package ui

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"coffer/internal/apple"
	"coffer/internal/vault"
	"coffer/ui/items"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
)

// openWithPath shows the dialog with a dropped file already read.
func (d *itemDialog) openWithPath(a *vault.App, path string) {
	d.reset(a)
	d.isOpen = true
	_, run := d.fileRun.begin(d.root.session)

	go func() {
		data, err := readLimited(path)

		d.root.app.Post(func() {
			if d.fileRun.current(run) {
				d.setFile(filepath.Base(path), data, err)
			}
		})
	}()
}

func (d *itemDialog) chooseFile() {
	ctx, run := d.fileRun.begin(d.root.session)
	go func() {
		picked, err := files.Pick(ctx, d.root.app, files.PickOptions{})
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
			data, err = io.ReadAll(io.LimitReader(f, maxFileSize+1))
			_ = f.Close()

			if err == nil && len(data) > maxFileSize {
				err = errors.New("the file is larger than 8 MB")
			}
		}

		d.root.app.Post(func() {
			if d.fileRun.current(run) {
				d.setFile(name, data, err)
			}
		})
	}()
}

// setFile takes a chosen file and reads what it can from it.
func (d *itemDialog) setFile(name string, data []byte, err error) {
	if !d.isOpen {
		return
	}

	d.mode = modeFile
	d.tabs.SetSelected(modeFile)
	d.clearFile()

	d.err = ""
	if err != nil {
		d.err = "Couldn't read the file: " + err.Error()
		return
	}

	d.fileName, d.data, d.kind = name, data, vault.KindForFile(name)

	_ = d.describe() // describe shows its own error
	if d.kind == vault.KindP12 && !d.verified {
		d.password.Focus()
	}
}

// describe parses the file, filling in the preview; for a .p12 it
// tries the password typed so far (an empty one first).
func (d *itemDialog) describe() error {
	it := &vault.Item{Kind: d.kind, FileName: d.fileName, Data: d.data, Password: d.password.Text()}

	err := vault.Describe(it)
	switch {
	case err == nil:
		d.preview = it

		d.verified = d.kind == vault.KindP12
		if d.kind == vault.KindAPIKey && d.keyID.Text() == "" {
			d.keyID.SetText(it.KeyID)
		}
	case errors.Is(err, apple.ErrWrongPassword):
		d.preview = nil
	default:
		d.preview = nil
		d.err = fileError(d.kind, err)
	}

	return err
}

// checkPassword tries the .p12 password as it's typed, so the dialog
// can say when it's right.
func (d *itemDialog) checkPassword() {
	d.verified, d.err = false, ""
	if d.kind == vault.KindP12 && d.data != nil {
		_ = d.describe() // describe shows its own error
	}
}

func fileError(k vault.Kind, err error) string {
	switch {
	case errors.Is(err, apple.ErrNotProfile):
		return "This doesn't look like a provisioning profile."
	case errors.Is(err, apple.ErrNotAPIKey):
		return "This .p8 doesn't hold a private key."
	}

	what := strings.ToLower(items.Kinds[k].Label)
	if k == vault.KindCertificate {
		what = "certificate"
	}

	return fmt.Sprintf("Couldn't read this %s: %v", what, err)
}
