package controls

import (
	"coffer/ui/theme"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
)

// Confirm asks before something is deleted.
type Confirm struct {
	isOpen    bool
	dialog    *giode.DialogElement
	title     string
	message   string
	icon      string
	color     string
	cancel    *Pill
	confirm   *Pill
	onConfirm func()
}

func NewConfirm() *Confirm {
	c := &Confirm{}
	c.cancel = NewPill("Cancel", "", Quiet).Large().Handle(c.Close)
	c.confirm = NewPill("Delete", "trash", Danger).Large().Handle(func() {
		run := c.onConfirm
		c.Close()
		if run != nil {
			run()
		}
	})
	c.dialog = giode.Dialog(&c.isOpen, c.content, theme.DialogPanel.With(giode.Styles{Width: 420})).Padding(giode.UniformInset(24))

	return c
}

// ask shows the dialog for deleting something; fn runs if the user
// confirms.
func (c *Confirm) Ask(title, message, action string, fn func()) {
	c.title, c.message, c.onConfirm = title, message, fn
	c.icon, c.color = "alert", "#F26B6B"
	c.confirm.tone = Danger
	c.confirm.Set(action, "trash")
	c.isOpen = true
}

// askAction shows the dialog for something that isn't destructive.
func (c *Confirm) AskAction(title, message, action, iconName string, fn func()) {
	c.title, c.message, c.onConfirm = title, message, fn
	c.icon, c.color = iconName, "#7C83FF"
	c.confirm.tone = Primary
	c.confirm.Set(action, iconName)
	c.isOpen = true
}

func (c *Confirm) Close() { c.isOpen = false; c.onConfirm = nil }

// Layout lays the dialog out; it paints over the window while open.
func (c *Confirm) Layout(gtx layout.Context) layout.Dimensions { return c.dialog.Layout(gtx) }
