package secrets

import (
	"github.com/xmhrnx/giode/v2"
)

type ProfilePickerProps struct {
	Count                  int
	Name, Detail, Subtitle string
	List, Cancel, Save     giode.Element
}

func ProfilePicker(d ProfilePickerProps) giode.Element {
	title := "Choose a provisioning profile"
	if d.Count == 1 {
		title = "Use this profile for this variable?"
	}
	return d.form(title)
}
