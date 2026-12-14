package repository

import (
	"coffer/ui/format"

	"github.com/xmhrnx/giode/v2"
)

func (d Picker) View() giode.Element {
	label := "Add apps"
	if d.Count > 0 {
		label = "Add " + format.Count(d.Count, "app")
	}
	d.Add.Set(label, "plus")
	d.Add.SetDisabled(d.Count == 0)

	return d.form()
}
