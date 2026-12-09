package ui

import (
	"coffer/internal/vault"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
)

// kindStyle is how an item kind is labelled and colored.
type kindStyle struct {
	label string
	icon  string
	color string
}

var kindStyles = map[vault.Kind]kindStyle{
	vault.KindProfile:     {"Provisioning profile", "profile", "#818CF8"},
	vault.KindP12:         {"Certificate + private key", "certificate", "#F5B544"},
	vault.KindCertificate: {"Certificate only, no private key", "certificate", "#2DD4BF"},
	vault.KindAPIKey:      {"App Store Connect key", "key", "#F472B6"},
	vault.KindSecret:      {"Password", "secret", "#38BDF8"},
	vault.KindFile:        {"File", "file", "#94A3B8"},
}

// itemCard shows one stored item with buttons to copy what CI and
// build scripts need from it.
type itemCard struct {
	root     *Root
	app      *vault.App
	item     *vault.Item
	revealed bool

	b64      *pillButton
	password *pillButton
	keyID    *pillButton
	issuer   *pillButton
	install  *pillButton
	saveFile *iconButton
	reveal   *iconButton
	remove   *iconButton
}

func newItemCard(r *Root) *itemCard {
	c := &itemCard{root: r}
	c.b64 = newPillButton("Copy base64", "braces", toneQuiet).handle(func() {
		c.root.clip.copy(base64.StdEncoding.EncodeToString(c.item.Data), "base64 of "+c.fileLabel())
	})
	c.password = newPillButton("Copy password", "copy", toneQuiet).handle(func() {
		c.root.clip.copy(c.item.Password, "password")
	})
	c.keyID = newPillButton("Key ID", "copy", toneQuiet).handle(func() { c.root.clip.copy(c.item.KeyID, "key ID") })
	c.issuer = newPillButton("Issuer ID", "copy", toneQuiet).handle(func() { c.root.clip.copy(c.item.IssuerID, "issuer ID") })
	c.install = newPillButton("Install on this Mac", "shield", toneQuiet).handle(func() { r.installDlg.open(c.item, false) })
	c.saveFile = newIconButton("download", "Save a copy…").handle(c.export)
	c.reveal = newIconButton("eye", "Show password").handle(func() { c.revealed = !c.revealed })
	c.remove = newIconButton("trash", "Delete").dangerous().handle(func() { r.deleteItem(c.app, c.item) })

	return c
}

// with points the card at it, for this frame.
func (c *itemCard) with(a *vault.App, it *vault.Item) giode.Element {
	c.app, c.item = a, it
	ks := kindStyles[it.Kind]

	head := []giode.Element{
		giode.Box(giode.Styles{
			Width: 40, Height: 40, BorderRadius: 11, Background: giode.Mix(ks.color, "theme.surface", 0.16),
			Align: giode.AlignCenter, Justify: giode.JustifyCenter,
		}, icon(ks.icon, 19, ks.color)),
		giode.Stack(giode.Styles{FlexGrow: 1, Gap: 3},
			giode.Text(it.Name, giode.Styles{Color: "theme.text", FontSize: 14, FontWeight: giode.FontWeightSemiBold}),
			giode.Text(c.subtitle(), giode.Styles{Color: "theme.muted", FontSize: 12}),
		),
	}
	if !it.Expires.IsZero() {
		head = append(head, expiryBadge(it.Expires))
	}

	kids := []giode.Element{giode.Row(giode.Styles{Width: -1, Gap: 14, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap}, head...)}
	if it.Password != "" {
		kids = append(kids, c.passwordRow())
	}

	kids = append(kids, c.actions())

	return giode.Stack(card.With(giode.Styles{Width: -1, Padding: giode.UniformInset(16), Gap: 14}), kids...)
}

func (c *itemCard) subtitle() string {
	it := c.item

	parts := []string{kindStyles[it.Kind].label}
	if it.Detail != "" {
		parts = append(parts, it.Detail)
	}

	if it.FileName != "" && it.Kind != vault.KindProfile {
		parts = append(parts, it.FileName)
	}

	return strings.Join(parts, " · ")
}

func (c *itemCard) fileLabel() string {
	if c.item.FileName != "" {
		return c.item.FileName
	}

	return c.item.Name
}

func (c *itemCard) passwordRow() giode.Element {
	shown := strings.Repeat("•", min(len([]rune(c.item.Password)), 18))

	eye, tip := "eye", "Show password"
	if c.revealed {
		shown, eye, tip = c.item.Password, "eye-off", "Hide password"
	}

	c.reveal.setIcon(eye).SetContent(tip)

	label := "Password"
	if c.item.Kind == vault.KindP12 {
		label = ".p12 password"
	}

	return giode.Row(giode.Styles{
		Width: -1, Align: giode.AlignCenter, Gap: 12, Wrap: giode.WrapNoWrap,
		Background: "theme.field", BorderRadius: 9, BorderWidth: 1, BorderColor: "theme.border",
		Padding: giode.Inset{Left: 14, Right: 6, Top: 6, Bottom: 6},
	},
		giode.Text(label, labelText),
		giode.Box(giode.Styles{FlexGrow: 1},
			giode.Text(shown, giode.Styles{Color: "theme.text", FontSize: 13, FontFamily: monoFont, TextOverflow: giode.TextOverflowEllipsis})),
		c.reveal,
		c.password,
	)
}

func (c *itemCard) actions() giode.Element {
	it := c.item

	var left []giode.Element
	if len(it.Data) > 0 {
		left = append(left, c.b64)
	}

	if it.Kind == vault.KindP12 || it.Kind == vault.KindCertificate {
		left = append(left, c.install)
	}

	if it.KeyID != "" {
		left = append(left, c.keyID.set("Key ID  "+it.KeyID, "copy"))
	}

	if it.IssuerID != "" {
		left = append(left, c.issuer.set("Issuer ID", "copy"))
	}

	right := []giode.Element{}
	if len(it.Data) > 0 {
		right = append(right, c.saveFile)
	}

	right = append(right, c.remove)

	return giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Justify: giode.JustifySpaceBetween, Wrap: giode.WrapNoWrap},
		giode.Row(giode.Styles{Gap: 8, Align: giode.AlignCenter}, left...),
		giode.Row(giode.Styles{Gap: 2, Align: giode.AlignCenter}, right...),
	)
}

// export writes the item's file where the user picks.
func (c *itemCard) export() {
	it, r := c.item, c.root

	name := it.FileName
	if name == "" {
		name = it.Name
	}

	session := r.session
	go func() {
		w, err := files.Save(session, r.app, name)
		if errors.Is(err, giode.ErrCanceled) {
			return
		}

		if err == nil {
			_, err = w.Write(it.Data)
			if cerr := w.Close(); err == nil {
				err = cerr
			}
		}

		if err != nil {
			r.toasts.Show(giode.ToastError, "Couldn't save "+name+": "+err.Error())
			return
		}

		r.toasts.Show(giode.ToastSuccess, "Saved "+name)
	}()
}

func expiryBadge(t time.Time) giode.Element {
	now := time.Now()
	color := expiryColor(t, now)

	return giode.Row(giode.Styles{
		Gap: 6, Align: giode.AlignCenter, Padding: giode.SymmetricInset(10, 4), BorderRadius: 99,
		Background: giode.Mix(color, "theme.surface", 0.13),
	},
		giode.Box(giode.Styles{Width: 6, Height: 6, BorderRadius: 3, Background: color}),
		giode.Text(vault.ExpiryLabel(t, now), giode.Styles{Color: color, FontSize: 11.5, FontWeight: giode.FontWeightMedium}),
	)
}
