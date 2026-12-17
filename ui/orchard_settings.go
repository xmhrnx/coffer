package ui

import (
	"coffer/ui/controls"

	"github.com/xmhrnx/giode/v2"
)

type orchardSettings struct {
	root                   *Root
	enable, disable, retry *controls.Pill
}

func newOrchardSettings(r *Root) *orchardSettings {
	d := &orchardSettings{root: r}
	d.bindControls()
	return d
}

func (d *orchardSettings) toggle() {
	r := d.root
	if r.all == nil {
		return
	}
	r.all.OrchardDisabled = !r.all.OrchardDisabled
	if !r.save() {
		r.all.OrchardDisabled = !r.all.OrchardDisabled
		return
	}
	if r.all.OrchardDisabled {
		r.orchard.stop()
	} else {
		d.start()
	}
}

func (d *orchardSettings) start() { _ = d.root.orchard.start() }

func (d *orchardSettings) view() giode.Element {
	return d.connection(d.root.all != nil && d.root.all.OrchardDisabled, d.root.orchard.err)
}
