package ui

import (
	"coffer/internal/apple"
	"coffer/internal/vault"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
)

// maxFileSize caps what an item may hold; signing files are kilobytes.
const maxFileSize = 8 << 20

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
	cancel   *pillButton
	add      *pillButton
	fileRun  runGuard // reading a picked or dropped file
}

func newItemDialog(r *Root) *itemDialog {
	d := &itemDialog{root: r}
	mono := fieldStyles.With(giode.Styles{FontFamily: monoFont})
	d.tabs = giode.Input.Segmented("File", "Password").OnChange(func(i int) { d.mode = i; d.err = "" })
	d.tabs.Styles(giode.Styles{Width: -1, FontSize: 13})
	d.pick = giode.Pressable(d.dropZone).Label("Choose a file").OnPrimaryClick(func(giode.ClickEvent) { d.chooseFile() })
	d.name = giode.Input.Text("Taken from the file", fieldStyles).Submit(func(string) { d.commit() })
	d.password = giode.Input.Text("The password the .p12 was exported with", mono).Password(true).
		OnChange(func(string) { d.checkPassword() }).Submit(func(string) { d.commit() })
	d.keyID = giode.Input.Text("ABCDE12345", mono)
	d.issuerID = giode.Input.Text("xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx", mono)
	d.install = giode.Input.Checkbox("Also install on this Mac and fix its trust", giode.Styles{Color: "theme.text", FontSize: 13})
	d.install.SetChecked(true)
	d.secret = giode.Input.Text("Paste or type the secret", mono).Password(true).Submit(func(string) { d.commit() })
	d.cancel = newPillButton("Cancel", "", toneQuiet).large().handle(d.close)
	d.add = newPillButton("Add to vault", "lock", tonePrimary).large().handle(d.commit)
	d.dialog = giode.Dialog(&d.isOpen, d.content, dialogPanel.With(giode.Styles{Width: 520})).Padding(giode.UniformInset(24))

	return d
}

// open shows the dialog empty, for adding to a.
func (d *itemDialog) open(a *vault.App) {
	d.reset(a)
	d.isOpen = true
}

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

func readLimited(path string) ([]byte, error) { return readCapped(path, maxFileSize) }

// readCapped reads the file at path, refusing folders and files over limit
// bytes.
func readCapped(path string, limit int64) ([]byte, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	if fi.IsDir() {
		return nil, errors.New("folders can't be added, only files")
	}

	if !fi.Mode().IsRegular() {
		return nil, errors.New("only regular files can be added")
	}
	if fi.Size() > limit {
		return nil, fmt.Errorf("the file is larger than %d MB", limit>>20)
	}

	f, err := os.Open(path) //nolint:gosec // G304: path is a file the user picked or dropped
	if err != nil {
		return nil, err
	}

	defer func() { _ = f.Close() }()

	data, err := io.ReadAll(io.LimitReader(f, limit+1)) // it may have grown since Stat
	if err == nil && int64(len(data)) > limit {
		err = fmt.Errorf("the file is larger than %d MB", limit>>20)
	}

	return data, err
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

	what := strings.ToLower(kindStyles[k].label)
	if k == vault.KindCertificate {
		what = "certificate"
	}

	return fmt.Sprintf("Couldn't read this %s: %v", what, err)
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

	d.data = nil // now owned by the vault
	d.close()

	if it.Kind == vault.KindProfile {
		r.promptForProfile(d.app)
	}

	if d.mode == modeFile && (it.Kind == vault.KindP12 || it.Kind == vault.KindCertificate) && d.install.Checked() {
		r.installDlg.open(it, true)
	}
}

func (d *itemDialog) content() giode.Element {
	var title string
	if d.app != nil {
		title = "Add to " + d.app.Name
	}

	color := accents[0].from
	if d.app != nil {
		color = accentFor(d.app.Color).from
	}

	kids := []giode.Element{
		dialogHeader("lock", color, title, "Encrypted in your vault the moment you add it"),
		d.tabs,
	}
	if d.mode == modeSecret {
		kids = append(kids,
			formField("Name", d.name.Placeholder("App-specific password for notarytool")),
			formField("Value", d.secret),
		)
	} else {
		kids = append(kids, d.pick, formField("Name", d.name.Placeholder("Taken from the file")))
		switch d.kind {
		case vault.KindP12:
			kids = append(kids, formField("Password", d.password), d.install)
		case vault.KindCertificate:
			kids = append(kids, d.install)
		case vault.KindAPIKey:
			kids = append(kids, giode.Row(giode.Styles{Width: -1, Gap: 12, Wrap: giode.WrapNoWrap},
				giode.Box(giode.Styles{FlexGrow: 2}, formField("Key ID", d.keyID)),
				giode.Box(giode.Styles{FlexGrow: 3}, formField("Issuer ID", d.issuerID)),
			))
		}
	}

	if d.err != "" {
		kids = append(kids, giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter},
			icon("alert", 14, "theme.danger"), giode.Text(d.err, giode.Styles{Color: "theme.danger", FontSize: 12.5})))
	}

	kids = append(kids, giode.Row(giode.Styles{Width: -1, Justify: giode.JustifyEnd, Gap: 8, Margin: giode.Inset{Top: 4}}, d.cancel, d.add))

	return giode.Stack(giode.Styles{Gap: 16, Width: -1}, kids...)
}

// dropZone is the file picker: an invitation before a file is chosen,
// what the file says about itself after.
func (d *itemDialog) dropZone(s giode.PressState) giode.Element {
	border := "theme.border"
	if s.Hovered {
		border = "theme.primary"
	}

	st := giode.Styles{
		Width: -1, BorderRadius: 12, BorderWidth: 1, BorderColor: border, Background: "theme.field",
		Cursor: giode.CursorPointer, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap,
	}
	if d.data == nil {
		return giode.Stack(st.With(giode.Styles{Padding: giode.UniformInset(22), Gap: 8}),
			icon("upload", 24, "theme.primary"),
			giode.Text("Choose a file…", giode.Styles{Color: "theme.text", FontSize: 14, FontWeight: giode.FontWeightSemiBold}),
			giode.Text(".mobileprovision  .provisionprofile  .p12  .cer  .p8 — or drop it on the window", mutedText),
		)
	}

	ks := kindStyles[d.kind]

	detail := ks.label
	if d.preview != nil && d.preview.Detail != "" {
		detail = d.preview.Detail
	}

	var status giode.Element = giode.Text("Change", giode.Styles{Color: "theme.primary", FontSize: 12.5, FontWeight: giode.FontWeightMedium})

	if d.kind == vault.KindP12 {
		if d.verified {
			status = giode.Row(giode.Styles{Gap: 4, Align: giode.AlignCenter}, icon("check", 14, "theme.success"),
				giode.Text("Password verified", giode.Styles{Color: "theme.success", FontSize: 12}))
		} else {
			status = giode.Row(giode.Styles{Gap: 4, Align: giode.AlignCenter}, icon("lock", 13, "theme.warning"),
				giode.Text("Needs password", giode.Styles{Color: "theme.warning", FontSize: 12}))
		}
	}

	return giode.Row(st.With(giode.Styles{Padding: giode.UniformInset(14), Gap: 12}),
		giode.Box(giode.Styles{
			Width: 40, Height: 40, BorderRadius: 11, Background: giode.Mix(ks.color, "theme.surface", 0.16),
			Align: giode.AlignCenter, Justify: giode.JustifyCenter,
		}, icon(ks.icon, 19, ks.color)),
		giode.Stack(giode.Styles{FlexGrow: 1, Gap: 3},
			giode.Text(d.fileName, giode.Styles{Color: "theme.text", FontSize: 13.5, FontWeight: giode.FontWeightSemiBold, TextOverflow: giode.TextOverflowEllipsis}),
			giode.Text(detail, giode.Styles{Color: "theme.muted", FontSize: 12, TextOverflow: giode.TextOverflowEllipsis}),
		),
		status,
	)
}
