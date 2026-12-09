package ui

import (
	"coffer/internal/keychain"
	"coffer/internal/vault"
	"context"
	"time"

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
	close   *pillButton
	install *pillButton
}

func newInstallDialog(r *Root) *installDialog {
	d := &installDialog{root: r}
	d.spin = giode.Spinner(giode.Styles{Width: 16, Height: 16, Color: "theme.primary"})
	d.close = newPillButton("Close", "", toneQuiet).large().handle(d.hide)
	d.install = newPillButton("Install & fix trust", "shield", tonePrimary).large().handle(d.start)
	d.dialog = giode.Dialog(&d.isOpen, d.content, dialogPanel.With(giode.Styles{Width: 540})).Padding(giode.UniformInset(24))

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
	name := ""
	if d.item != nil {
		name = d.item.Name
	}

	kids := []giode.Element{dialogHeader("shield", "#F5B544", "Install on this Mac", name)}
	if len(d.steps) == 0 && !d.running {
		kids = append(kids, giode.Text(
			"Certificates brought over from another Mac show as “not trusted” when this Mac lacks the Apple intermediate "+
				"certificate that issued them, or when someone set a manual trust override. Coffer imports the certificate "+
				"into your login keychain with access for codesign, adds the matching Apple intermediate (checked against the "+
				"certificate's signature), clears manual overrides and confirms codesign accepts it.",
			giode.Styles{Color: "theme.muted", FontSize: 13, LineHeight: 19}))
	}

	if len(d.steps) > 0 || d.running {
		rows := make([]giode.Element, 0, len(d.steps)+1)
		for _, s := range d.steps {
			rows = append(rows, stepRow(s))
		}

		if d.running {
			rows = append(rows, giode.Row(giode.Styles{Gap: 10, Align: giode.AlignCenter}, d.spin,
				giode.Text("Working…", giode.Styles{Color: "theme.muted", FontSize: 13})))
		}

		kids = append(kids, giode.Stack(giode.Styles{
			Width: -1, Gap: 12, Padding: giode.UniformInset(14), BorderRadius: 12,
			Background: "theme.field", BorderWidth: 1, BorderColor: "theme.border",
		}, rows...))
	}

	label := "Install & fix trust"
	if d.done {
		label = "Run again"
	}

	d.install.set(label, "shield").setDisabled(d.running)
	d.close.setDisabled(d.running)
	kids = append(kids, giode.Row(giode.Styles{Width: -1, Justify: giode.JustifyEnd, Gap: 8, Margin: giode.Inset{Top: 4}}, d.close, d.install))

	return giode.Stack(giode.Styles{Gap: 16, Width: -1}, kids...)
}

func stepRow(s keychain.Step) giode.Element {
	mark, color, detail := "check", "theme.success", s.Detail
	if s.Err != nil {
		mark, color, detail = "x", "theme.danger", s.Err.Error()
	}

	text := []giode.Element{giode.Text(s.Title, giode.Styles{Color: "theme.text", FontSize: 13, FontWeight: giode.FontWeightMedium})}
	if detail != "" {
		text = append(text, giode.Text(detail, giode.Styles{Color: "theme.muted", FontSize: 12}))
	}

	return giode.Row(giode.Styles{Gap: 10, Align: giode.AlignStart, Wrap: giode.WrapNoWrap, Width: -1},
		giode.Box(giode.Styles{
			Width: 20, Height: 20, BorderRadius: 10, Background: giode.Mix(color, "theme.field", 0.18),
			Align: giode.AlignCenter, Justify: giode.JustifyCenter,
		}, icon(mark, 12, color)),
		giode.Stack(giode.Styles{Gap: 2, FlexGrow: 1}, text...),
	)
}
