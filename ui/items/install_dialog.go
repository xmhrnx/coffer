package items

import (
	"github.com/xmhrnx/giode/v2"
)

func (d Installer) View() giode.Element {
	name := ""
	if d.Item != nil {
		name = d.Item.Name
	}

	rows := make([]giode.Element, 0, len(d.Steps))
	for _, step := range d.Steps {
		rows = append(rows, stepRow(step))
	}

	label := "Install & fix trust"
	if d.Done {
		label = "Run again"
	}

	d.Install.Set(label, "shield")
	d.Install.SetDisabled(d.Running)
	d.Close.SetDisabled(d.Running)
	return d.installation(name, rows)
}
