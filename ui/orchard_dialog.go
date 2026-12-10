package ui

import (
	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
)

type orchardDialog struct {
	root          *Root
	isOpen        bool
	dialog        *giode.DialogElement
	done, connect *pillButton
	copy, cancel  *pillButton
	disconnect    *pillButton
	message, err  string
}

func newOrchardDialog(r *Root) *orchardDialog {
	d := &orchardDialog{root: r}
	d.done = newPillButton("Done", "", toneQuiet).handle(d.close)
	d.connect = newPillButton("Pair Orchard", "link", tonePrimary).handle(d.create)
	d.copy = newPillButton("Copy pairing code", "copy", tonePrimary).handle(d.copyInvitation)
	d.cancel = newPillButton("Cancel pairing", "", toneQuiet).handle(d.cancelPairing)
	d.disconnect = newPillButton("Disconnect", "", toneDanger).handle(d.askDisconnect)
	d.dialog = giode.Dialog(&d.isOpen, d.content, dialogPanel).Padding(giode.UniformInset(24))
	return d
}

func (d *orchardDialog) open() {
	d.message, d.err = "", ""
	d.isOpen = true
}

func (d *orchardDialog) close() { d.isOpen = false }

func (d *orchardDialog) Layout(gtx layout.Context) layout.Dimensions { return d.dialog.Layout(gtx) }

func (d *orchardDialog) create() {
	if !d.isOpen {
		return
	}
	d.message, d.err = "", ""
	invite, err := d.root.orchard.begin()
	if err != nil {
		d.err = err.Error()
		return
	}
	d.root.clip.copy(invite.Encode(), "Orchard pairing code")
}

func (d *orchardDialog) copyInvitation() {
	code := d.root.orchard.activeInvite()
	if code == "" {
		d.err = "This pairing code expired. Create a new one."
		return
	}
	d.root.clip.copy(code, "Orchard pairing code")
}

func (d *orchardDialog) cancelPairing() {
	o := &d.root.orchard
	o.cancelInvite()
	if !o.paired() {
		o.stop()
	}
	d.message, d.err = "Pairing cancelled.", ""
}

func (d *orchardDialog) askDisconnect() {
	d.root.confirm.ask("Disconnect Orchard?", "Orchard will no longer be able to fetch credentials from Coffer. This won't remove credentials already delivered to a build.", "Disconnect", func() {
		if d.root.orchard.revoke() {
			d.message, d.err = "Orchard disconnected.", ""
		}
	})
}
