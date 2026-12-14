package ui

import (
	"errors"
	"strings"
	"time"

	"coffer/internal/apple"
	"coffer/internal/keychain"
	"coffer/internal/vault"
	"coffer/ui/controls"
	"coffer/ui/items"

	"github.com/xmhrnx/giode/v2"
)

const (
	modeFile = iota
	modeSecret
)

// itemDialog adds a file (profile, certificate, key) or a typed-in
// password to an app.
type itemDialog struct {
	root *Root
	controls.Dialog
	app  *vault.App
	mode int
	err  string

	fileName string
	data     []byte
	kind     vault.Kind
	preview  *vault.Item // what the file says about itself, nil until read
	verified bool        // the .p12 password opened the file

	tabs     *giode.SegmentedElement
	pick     *giode.PressableElement
	name     *giode.InputElement
	password *giode.InputElement
	keyID    *giode.InputElement
	issuerID *giode.InputElement
	secret   *giode.InputElement
	install  *giode.CheckboxElement
	cancel   *controls.Pill
	add      *controls.Pill
	fileRun  runGuard // reading a picked or dropped file
}

func newItemDialog(r *Root) *itemDialog {
	d := &itemDialog{root: r}
	d.bindControls()
	return d
}

func (d *itemDialog) onTabsChange(i int) { d.mode = i; d.err = "" }

func (d *itemDialog) onPick(giode.ClickEvent) { d.chooseFile() }

func (d *itemDialog) submitForm(string) { d.commit() }

func (d *itemDialog) onPasswordChange(string) { d.checkPassword() }

// open shows the dialog empty, for adding to a.
func (d *itemDialog) open(a *vault.App) {
	d.reset(a)
	d.Show()
}

func (d *itemDialog) reset(a *vault.App) {
	d.fileRun.stop()
	d.app, d.err = a, ""
	d.mode = modeFile
	d.tabs.SetSelected(modeFile)
	d.clearFile()

	for _, in := range []*giode.InputElement{d.name, d.password, d.keyID, d.issuerID, d.secret} {
		in.SetText("")
	}
}

func (d *itemDialog) clearFile() {
	clear(d.data)
	d.fileName, d.data, d.kind, d.preview, d.verified = "", nil, "", nil, false
}

func (d *itemDialog) close() {
	d.Hide()
	d.app = nil
	d.fileRun.stop()
	d.clearFile()
	d.password.SetText("")
	d.secret.SetText("")
}

func (d *itemDialog) commit() {
	r := d.root

	var it *vault.Item

	switch d.mode {
	case modeSecret:
		name, value := strings.TrimSpace(d.name.Text()), d.secret.Text()
		if name == "" || value == "" {
			d.err = "A password needs a name and a value."
			return
		}

		it = &vault.Item{Kind: vault.KindSecret, Name: name, Password: value}
	default:
		if d.data == nil {
			d.err = "Choose a file first."
			return
		}

		d.err = ""
		if err := d.describe(); err != nil {
			if errors.Is(err, apple.ErrWrongPassword) {
				d.err = "That password doesn't open this .p12."
				if d.password.Text() == "" {
					d.err = "This .p12 needs its password."
				}

				d.password.Focus()
			}

			return
		}

		it = d.preview
		if name := strings.TrimSpace(d.name.Text()); name != "" {
			it.Name = name
		}

		it.KeyID = strings.TrimSpace(d.keyID.Text())

		it.IssuerID = strings.TrimSpace(d.issuerID.Text())
		if it.Kind != vault.KindP12 {
			it.Password = ""
		}
	}

	it.ID, it.Added = vault.NewID(), time.Now()

	d.app.Items = append(d.app.Items, it)
	if !r.save() {
		d.app.RemoveItem(it.ID)
		return
	}

	r.toasts.Show(giode.ToastSuccess, "Added "+it.Name)

	app := d.app
	d.data = nil // now owned by the vault
	d.close()

	if it.Kind == vault.KindProfile {
		r.promptForProfile(app)
	}

	if keychain.Supported() && d.mode == modeFile && (it.Kind == vault.KindP12 || it.Kind == vault.KindCertificate) && d.install.Checked() {
		r.installDlg.open(it, true)
	}
}

func (d *itemDialog) dropZone(s giode.PressState) giode.Element {
	return items.FilePicker{
		Hovered:  s.Hovered,
		Picked:   d.data != nil,
		Verified: d.verified,
		Kind:     d.kind,
		FileName: d.fileName,
		Preview:  d.preview,
	}.View()
}

func (d *itemDialog) content() giode.Element {
	return items.Editor{
		App:      d.app,
		Kind:     d.kind,
		IsSecret: d.mode == modeSecret,
		Tabs:     d.tabs,
		Pick:     d.pick,
		Secret:   d.secret,
		Password: d.password,
		KeyID:    d.keyID,
		IssuerID: d.issuerID,
		Install:  d.install,
		Cancel:   d.cancel,
		Add:      d.add,
		Name:     d.name,
		Err:      d.err,
	}.View()
}
