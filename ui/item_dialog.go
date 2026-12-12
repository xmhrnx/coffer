package ui

import (
	"errors"
	"strings"
	"time"

	"coffer/internal/apple"
	"coffer/internal/vault"
	"coffer/ui/controls"
	"coffer/ui/items"
	"coffer/ui/theme"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
)

const (
	modeFile = iota
	modeSecret
)

// itemDialog adds a file (profile, certificate, key) or a typed-in
// password to an app.
type itemDialog struct {
	root   *Root
	isOpen bool
	dialog *giode.DialogElement
	app    *vault.App
	mode   int
	err    string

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
	mono := theme.Field.With(giode.Styles{FontFamily: theme.MonoFont})
	d.tabs = giode.Input.Segmented("File", "Password").OnChange(func(i int) { d.mode = i; d.err = "" })
	d.tabs.Styles(giode.Styles{Width: -1, FontSize: 13})
	d.pick = giode.Pressable(d.dropZone).Label("Choose a file").OnPrimaryClick(func(giode.ClickEvent) { d.chooseFile() })
	d.name = giode.Input.Text("Taken from the file", theme.Field).Submit(func(string) { d.commit() })
	d.password = giode.Input.Text("The password the .p12 was exported with", mono).Password(true).
		OnChange(func(string) { d.checkPassword() }).Submit(func(string) { d.commit() })
	d.keyID = giode.Input.Text("ABCDE12345", mono)
	d.issuerID = giode.Input.Text("xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx", mono)
	d.install = giode.Input.Checkbox("Also install on this Mac and fix its trust", giode.Styles{Color: "theme.text", FontSize: 13})
	d.install.SetChecked(true)
	d.secret = giode.Input.Text("Paste or type the secret", mono).Password(true).Submit(func(string) { d.commit() })
	d.cancel = controls.NewPill("Cancel", "", controls.Quiet).Large().Handle(d.close)
	d.add = controls.NewPill("Add to vault", "lock", controls.Primary).Large().Handle(d.commit)
	d.dialog = giode.Dialog(&d.isOpen, d.content, theme.DialogPanel.With(giode.Styles{Width: 520})).Padding(giode.UniformInset(24))

	return d
}

// open shows the dialog empty, for adding to a.
func (d *itemDialog) open(a *vault.App) {
	d.reset(a)
	d.isOpen = true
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
	d.isOpen = false
	d.fileRun.stop()
	d.clearFile()
	d.password.SetText("")
	d.secret.SetText("")
}

// Layout lays the dialog out; it paints over the window while open.
func (d *itemDialog) Layout(gtx layout.Context) layout.Dimensions { return d.dialog.Layout(gtx) }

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

	d.data = nil // now owned by the vault
	d.close()

	if it.Kind == vault.KindProfile {
		r.promptForProfile(d.app)
	}

	if d.mode == modeFile && (it.Kind == vault.KindP12 || it.Kind == vault.KindCertificate) && d.install.Checked() {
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
