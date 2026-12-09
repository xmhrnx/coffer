package ui

import (
	"coffer/internal/vault"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
)

// maxExportSize caps what an import reads.
const maxExportSize = 256 << 20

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
	case len(pass) < vault.MinPassphrase:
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

func (d *exportDialog) content() giode.Element {
	r := d.root
	several := len(r.all.Spaces) > 1
	sub := "All " + plural(len(r.all.Spaces), "profile")

	switch {
	case !several:
		sub = r.data.Name
	case d.scope.Selected() == 1:
		sub = "Only " + r.data.Name
	}

	kids := []giode.Element{dialogHeader("download", "#34D399", "Export", sub)}
	if several {
		kids = append(kids, d.scope)
	}

	kids = append(kids,
		giode.Text("Apps, items, passwords, CI secrets and GitHub and GitLab tokens go into one file, encrypted with a passphrase. "+
			"Coffer asks for it when you import the file on another Mac, and can't recover it if it's forgotten.",
			giode.Styles{Color: "theme.muted", FontSize: 12.5, LineHeight: 18}),
		formField("Passphrase", d.pass),
		formField("Confirm passphrase", d.confirm),
	)
	if d.err != "" {
		kids = append(kids, errorLine(d.err))
	}

	kids = append(kids, giode.Row(giode.Styles{Width: -1, Justify: giode.JustifyEnd, Gap: 8, Margin: giode.Inset{Top: 4}}, d.cancel, d.save))

	return giode.Stack(giode.Styles{Gap: 16, Width: -1}, kids...)
}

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
		r.all.Import(spaces)
		r.data = r.all.CurrentSpace()
		r.sidebar.search.SetText("")
		r.selectFirst()
		r.detail.reset()

		if r.save() {
			d.close()
			r.toasts.Show(giode.ToastSuccess, "Imported "+plural(len(spaces), "profile"))
		}
	}
}

func (d *importDialog) content() giode.Element {
	kids := []giode.Element{dialogHeader("upload", "#7C83FF", "Import", "Profiles exported from Coffer on another Mac")}
	if d.spaces == nil {
		kids = append(kids, d.pick)
		if d.file != nil {
			kids = append(kids, formField("Passphrase", d.pass))
		}
	} else {
		kids = append(kids, d.plan())
	}

	if d.err != "" {
		kids = append(kids, errorLine(d.err))
	}

	kids = append(kids, giode.Row(giode.Styles{Width: -1, Justify: giode.JustifyEnd, Gap: 8, Margin: giode.Inset{Top: 4}}, d.cancel, d.next))

	return giode.Stack(giode.Styles{Gap: 16, Width: -1}, kids...)
}

// plan lists what importing adds and replaces.
func (d *importDialog) plan() giode.Element {
	all := d.root.all
	rows := []giode.Element{}
	replacing := 0

	for _, sp := range d.spaces {
		tagText, tagColor := "new", "theme.success"
		if all.Replaces(sp) != nil {
			tagText, tagColor = "replaces yours", "theme.warning"
			replacing++
		}

		rows = append(rows, giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Gap: 11, Wrap: giode.WrapNoWrap, Padding: giode.SymmetricInset(12, 9)},
			avatar(sp.Name, sp.Color, 30),
			giode.Stack(giode.Styles{FlexGrow: 1, Gap: 2},
				giode.Text(sp.Name, giode.Styles{Color: "theme.text", FontSize: 13.5, FontWeight: giode.FontWeightSemiBold, MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis}),
				giode.Text(spaceSummary(sp), giode.Styles{Color: "theme.muted", FontSize: 11.5}),
			),
			tag(tagText, tagColor),
		))
	}

	note := "Your profiles stay as they are; these are added next to them."

	switch {
	case len(all.Spaces) == 1 && all.Spaces[0].IsEmpty() && all.Replaces(all.Spaces[0]) == nil:
		note = "This vault's empty " + all.Spaces[0].Name + " profile is replaced."
	case replacing > 0:
		note = "A profile marked “replaces yours” was exported from this one; importing overwrites it with the file's copy. Other profiles stay as they are."
	}

	return giode.Stack(giode.Styles{Width: -1, Gap: 12},
		giode.Stack(giode.Styles{Width: -1, Gap: 1, BorderRadius: 12, BorderWidth: 1, BorderColor: "theme.border", Background: "theme.field", Overflow: giode.OverflowHidden}, rows...),
		giode.Text(note, giode.Styles{Color: "theme.muted", FontSize: 12.5, LineHeight: 18}),
	)
}

func spaceSummary(sp *vault.Space) string {
	items := len(sp.Globals.Items)

	secrets := len(sp.Globals.Secrets)
	for _, a := range sp.Apps {
		items += len(a.Items)
		secrets += len(a.Secrets)
	}

	return plural(len(sp.Apps), "app") + " · " + plural(items, "item") + " · " + plural(secrets, "secret")
}

func (d *importDialog) fileZone(s giode.PressState) giode.Element {
	border := "theme.border"
	if s.Hovered {
		border = "theme.primary"
	}

	st := giode.Styles{
		Width: -1, BorderRadius: 12, BorderWidth: 1, BorderColor: border, Background: "theme.field",
		Cursor: giode.CursorPointer, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap,
	}
	if d.file == nil {
		return giode.Stack(st.With(giode.Styles{Padding: giode.UniformInset(22), Gap: 8}),
			icon("upload", 24, "theme.primary"),
			giode.Text("Choose an export file…", giode.Styles{Color: "theme.text", FontSize: 14, FontWeight: giode.FontWeightSemiBold}),
			giode.Text(vault.ExportExt+" — or drop it on the window", mutedText),
		)
	}

	return giode.Row(st.With(giode.Styles{Padding: giode.UniformInset(14), Gap: 12}),
		giode.Box(giode.Styles{
			Width: 40, Height: 40, BorderRadius: 11, Background: giode.Mix("#7C83FF", "theme.surface", 0.16),
			Align: giode.AlignCenter, Justify: giode.JustifyCenter,
		}, icon("archive", 19, "#7C83FF")),
		giode.Stack(giode.Styles{FlexGrow: 1, Gap: 3},
			giode.Text(d.fileName, giode.Styles{Color: "theme.text", FontSize: 13.5, FontWeight: giode.FontWeightSemiBold, TextOverflow: giode.TextOverflowEllipsis}),
			giode.Text(fmt.Sprintf("Encrypted · %.1f KB", float64(len(d.file))/1024), giode.Styles{Color: "theme.muted", FontSize: 12}),
		),
		giode.Text("Change", giode.Styles{Color: "theme.primary", FontSize: 12.5, FontWeight: giode.FontWeightMedium}),
	)
}

// releaseMemory hands the passphrase hash's working memory (scrypt
// takes 128 MB) back to the system at once, rather than leaving it in
// the heap of an app that may sit idle for hours.
func releaseMemory() { debug.FreeOSMemory() }

// sentence capitalizes msg's first letter.
func sentence(msg string) string {
	if msg == "" {
		return msg
	}

	return strings.ToUpper(msg[:1]) + msg[1:]
}

func errorLine(msg string) giode.Element {
	return giode.Row(giode.Styles{Width: -1, Gap: 6, Align: giode.AlignStart, Wrap: giode.WrapNoWrap},
		giode.Box(giode.Styles{Padding: giode.Inset{Top: 2}}, icon("alert", 14, "theme.danger")),
		giode.Box(giode.Styles{FlexGrow: 1}, giode.Text(msg, giode.Styles{Color: "theme.danger", FontSize: 12.5, LineHeight: 18})))
}
