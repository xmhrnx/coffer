package ui

import (
	"coffer/ui/controls"
	"coffer/ui/settings"

	"github.com/xmhrnx/giode/v2"
)

type orchardSettings struct {
	root                     *Root
	connect, copy, cancel    *controls.Pill
	disconnect, keep, revoke *controls.Pill
	confirming               bool
	err                      string
}

func newOrchardSettings(r *Root) *orchardSettings {
	d := &orchardSettings{root: r}
	d.connect = controls.NewPill("Connect Orchard", "link", controls.Quiet).Handle(d.create)
	d.copy = controls.NewPill("Copy pairing code", "copy", controls.Quiet).Handle(d.copyInvitation)
	d.cancel = controls.NewPill("Cancel pairing", "", controls.Quiet).Handle(d.cancelPairing)
	d.disconnect = controls.NewPill("Disconnect", "", controls.Danger).Handle(func() { d.confirming = true })
	d.keep = controls.NewPill("Keep connected", "", controls.Quiet).Handle(func() { d.confirming = false })
	d.revoke = controls.NewPill("Disconnect Orchard", "", controls.Danger).Handle(func() {
		if d.root.orchard.revoke() {
			d.confirming = false
			d.err = ""
		}
	})
	return d
}

func (d *orchardSettings) create() {
	d.err = ""
	invite, err := d.root.orchard.begin()
	if err != nil {
		d.err = err.Error()
		return
	}
	d.root.clip.copy(invite.Encode(), "Orchard pairing code")
}

func (d *orchardSettings) copyInvitation() {
	code := d.root.orchard.activeInvite()
	if code == "" {
		d.err = "This pairing code expired. Create a new one."
		return
	}
	d.root.clip.copy(code, "Orchard pairing code")
}

func (d *orchardSettings) cancelPairing() {
	o := &d.root.orchard
	o.cancelInvite()
	if !o.paired() {
		o.stop()
	}
	d.err = ""
}

func (d *orchardSettings) view() giode.Element {
	link := &d.root.orchard
	return settings.Orchard{
		Paired:     link.paired(),
		Pending:    link.activeInvite() != "",
		Writes:     link.paired() && d.root.all.Orchard.Writes,
		Confirming: d.confirming,
		Offline:    link.err,
		Err:        d.err,
		Connect:    d.connect,
		Cancel:     d.cancel,
		Copy:       d.copy,
		Keep:       d.keep,
		Revoke:     d.revoke,
		Disconnect: d.disconnect,
	}.View()
}
