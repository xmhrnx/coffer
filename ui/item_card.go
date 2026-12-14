package ui

import (
	"errors"
	"strings"

	"coffer/internal/vault"
	"coffer/ui/controls"
	"coffer/ui/items"

	"encoding/base64"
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
	c.bindControls()
	return c
}

func (c *itemCard) onB64() {
	c.root.clip.copy(base64.StdEncoding.EncodeToString(c.item.Data), "base64 of "+c.fileLabel())
}

func (c *itemCard) onPassword() {
	c.root.clip.copy(c.item.Password, "password")
}

func (c *itemCard) onKeyID() { c.root.clip.copy(c.item.KeyID, "key ID") }

func (c *itemCard) onIssuer() { c.root.clip.copy(c.item.IssuerID, "issuer ID") }

func (c *itemCard) onInstall() { c.root.installDlg.open(c.item, false) }

func (c *itemCard) onReveal() { c.revealed = !c.revealed }

func (c *itemCard) onRemove() { c.root.deleteItem(c.app, c.item) }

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
