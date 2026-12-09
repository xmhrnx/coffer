package ui

import (
	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
)

// confirmDialog asks before something is deleted.
type confirmDialog struct {
	isOpen    bool
	dialog    *giode.DialogElement
	title     string
	message   string
	icon      string
	color     string
	cancel    *pillButton
	confirm   *pillButton
	onConfirm func()
}

func newConfirmDialog() *confirmDialog {
	c := &confirmDialog{}
	c.cancel = newPillButton("Cancel", "", toneQuiet).large().handle(c.close)
	c.confirm = newPillButton("Delete", "trash", toneDanger).large().handle(func() {
		c.close()

		if c.onConfirm != nil {
			c.onConfirm()
		}
	})
	c.dialog = giode.Dialog(&c.isOpen, c.content, dialogPanel.With(giode.Styles{Width: 420})).Padding(giode.UniformInset(24))

	return c
}

// ask shows the dialog for deleting something; fn runs if the user
// confirms.
func (c *confirmDialog) ask(title, message, action string, fn func()) {
	c.title, c.message, c.onConfirm = title, message, fn
	c.icon, c.color = "alert", "#F26B6B"
	c.confirm.tone = toneDanger
	c.confirm.set(action, "trash")
	c.isOpen = true
}

// askAction shows the dialog for something that isn't destructive.
func (c *confirmDialog) askAction(title, message, action, iconName string, fn func()) {
	c.title, c.message, c.onConfirm = title, message, fn
	c.icon, c.color = iconName, "#7C83FF"
	c.confirm.tone = tonePrimary
	c.confirm.set(action, iconName)
	c.isOpen = true
}

func (c *confirmDialog) close() { c.isOpen = false }

// Layout lays the dialog out; it paints over the window while open.
func (c *confirmDialog) Layout(gtx layout.Context) layout.Dimensions { return c.dialog.Layout(gtx) }

func (c *confirmDialog) content() giode.Element {
	return giode.Stack(giode.Styles{Gap: 20, Width: -1},
		dialogHeader(c.icon, c.color, c.title, ""),
		giode.Text(c.message, giode.Styles{Color: "theme.muted", FontSize: 13.5, LineHeight: 20}),
		giode.Row(giode.Styles{Width: -1, Justify: giode.JustifyEnd, Gap: 8}, c.cancel, c.confirm),
	)
}
