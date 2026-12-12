package ui

import (
	"encoding/base64"
	"errors"
	"strings"

	"coffer/internal/vault"
	"coffer/ui/controls"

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

	b64      *controls.Pill
	password *controls.Pill
	keyID    *controls.Pill
	issuer   *controls.Pill
	install  *controls.Pill
	saveFile *controls.IconButton
	reveal   *controls.IconButton
	remove   *controls.IconButton
}

func newItemCard(r *Root) *itemCard {
	c := &itemCard{root: r}
	c.b64 = controls.NewPill("Copy base64", "braces", controls.Quiet).Handle(func() {
		c.root.clip.copy(base64.StdEncoding.EncodeToString(c.item.Data), "base64 of "+c.fileLabel())
	})
	c.password = controls.NewPill("Copy password", "copy", controls.Quiet).Handle(func() {
		c.root.clip.copy(c.item.Password, "password")
	})
	c.keyID = controls.NewPill("Key ID", "copy", controls.Quiet).Handle(func() { c.root.clip.copy(c.item.KeyID, "key ID") })
	c.issuer = controls.NewPill("Issuer ID", "copy", controls.Quiet).Handle(func() { c.root.clip.copy(c.item.IssuerID, "issuer ID") })
	c.install = controls.NewPill("Install on this Mac", "shield", controls.Quiet).Handle(func() { r.installDlg.open(c.item, false) })
	c.saveFile = controls.NewIconButton("download", "Save a copy…").Handle(c.export)
	c.reveal = controls.NewIconButton("eye", "Show password").Handle(func() { c.revealed = !c.revealed })
	c.remove = controls.NewIconButton("trash", "Delete").Dangerous().Handle(func() { r.deleteItem(c.app, c.item) })

	return c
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
