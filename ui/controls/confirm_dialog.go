package controls

// Confirm asks before something is deleted.
type Confirm struct {
	Dialog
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
	c.bindControls()
	return c
}

func (c *Confirm) accept() {
	run := c.onConfirm
	c.Close()
	if run != nil {
		run()
	}
}

// Ask shows the dialog for deleting something; fn runs if the user
// confirms.
func (c *Confirm) Ask(title, message, action string, fn func()) {
	c.title, c.message, c.onConfirm = title, message, fn
	c.icon, c.color = "alert", "#F26B6B"
	c.confirm.tone = Danger
	c.confirm.Set(action, "trash")
	c.Show()
}

// AskAction shows the dialog for something that isn't destructive.
func (c *Confirm) AskAction(title, message, action, iconName string, fn func()) {
	c.title, c.message, c.onConfirm = title, message, fn
	c.icon, c.color = iconName, "#7C83FF"
	c.confirm.tone = Primary
	c.confirm.Set(action, iconName)
	c.Show()
}

func (c *Confirm) Close() {
	c.Hide()
	c.title, c.message = "", ""
	c.onConfirm = nil
}
