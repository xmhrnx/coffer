package ui

type orchardSettings struct {
	root                     *Root
	connect, copy, cancel    *pillButton
	disconnect, keep, revoke *pillButton
	confirming               bool
	err                      string
}

func newOrchardSettings(r *Root) *orchardSettings {
	d := &orchardSettings{root: r}
	d.connect = newPillButton("Connect Orchard", "link", toneQuiet).handle(d.create)
	d.copy = newPillButton("Copy pairing code", "copy", toneQuiet).handle(d.copyInvitation)
	d.cancel = newPillButton("Cancel pairing", "", toneQuiet).handle(d.cancelPairing)
	d.disconnect = newPillButton("Disconnect", "", toneDanger).handle(func() { d.confirming = true })
	d.keep = newPillButton("Keep connected", "", toneQuiet).handle(func() { d.confirming = false })
	d.revoke = newPillButton("Disconnect Orchard", "", toneDanger).handle(func() {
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
