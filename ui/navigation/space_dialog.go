package navigation

import (
	"github.com/xmhrnx/giode/v2"
)

func (d ProfileEditor) View() giode.Element {
	title, sub := "New profile", "Its own apps, globals and connections, kept apart from your other profiles."
	if d.Editing != nil {
		title, sub = "Edit profile", d.Editing.Name
	}

	return d.form(title, sub)
}
