package controls

import (
	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
)

// Dialog routes Giode's Escape and outside-click dismissals through the
// controller's cleanup, just like the dialog's own Cancel button.
type Dialog struct {
	panel   *giode.DialogElement
	open    bool
	shown   bool
	dismiss func()
}

func (d *Dialog) Bind(content func() giode.Element, style giode.Styles, dismiss func()) *giode.DialogElement {
	d.dismiss = dismiss
	d.panel = giode.Dialog(&d.open, content, style)
	return d.panel
}

func (d *Dialog) SetDismissible(enabled bool) { d.panel.Dismissible(enabled) }

func (d *Dialog) Show() { d.open = true }

func (d *Dialog) Hide() { d.open, d.shown = false, false }

func (d *Dialog) Opened() bool { return d.open }

func (d *Dialog) Layout(gtx layout.Context) layout.Dimensions {
	// Giode updates open when it handles overlay input after the main layout.
	if d.shown && !d.open {
		d.dismiss()
	}
	d.shown = d.open
	return d.panel.Layout(gtx)
}
