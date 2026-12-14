package secrets

import (
	"github.com/xmhrnx/giode/v2"
)

func (d ProfilePicker) View() giode.Element {
	title := "Choose a provisioning profile"
	if d.Count == 1 {
		title = "Use this profile for this variable?"
	}
	return d.form(title)
}
