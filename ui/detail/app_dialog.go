package detail

import (
	"github.com/xmhrnx/giode/v2"
)

func (d Editor) View() giode.Element {
	title, sub := "New app", "Everything you add is kept together under it."
	if d.Editing != nil {
		title, sub = "Edit app", d.Editing.Name
	}

	return d.form(title, sub)
}
