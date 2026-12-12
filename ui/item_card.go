package ui

import (
	"encoding/base64"
	"errors"
	"strings"

	"coffer/internal/vault"
	"coffer/ui/controls"
	"coffer/ui/items"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
)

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

	parts := []string{items.Kinds[it.Kind].Label}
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

func (c *itemCard) with(a *vault.App, it *vault.Item) giode.Element {
	c.app, c.item = a, it
	return items.Card{
		Item:     c.item,
		Subtitle: c.subtitle(),
		Revealed: c.revealed,
		Reveal:   c.reveal,
		Password: c.password,
		B64:      c.b64,
		Install:  c.install,
		SaveFile: c.saveFile,
		Remove:   c.remove,
		KeyID:    c.keyID,
		Issuer:   c.issuer,
	}.View()
}
