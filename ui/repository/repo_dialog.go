package repository

import (
	"coffer/ui/controls"
	"coffer/ui/format"

	"github.com/xmhrnx/giode/v2"
)

type PickerProps struct {
	ShowTabs                   bool
	Count                      int
	Tabs, Search, List, Cancel giode.Element
	Add                        *controls.Pill
	Err                        string
}

func Picker(d PickerProps) giode.Element {
	label := "Add apps"
	if d.Count > 0 {
		label = "Add " + format.Count(d.Count, "app")
	}
	d.Add.Set(label, "plus")
	d.Add.SetDisabled(d.Count == 0)

	return d.form()
}
