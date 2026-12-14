package items

import (
	"coffer/internal/keychain"
	"coffer/internal/vault"
	"coffer/ui/controls"

	"github.com/xmhrnx/giode/v2"
)

type InstallerProps struct {
	Item           *vault.Item
	Steps          []keychain.Step
	Running, Done  bool
	Spin           giode.Element
	Install, Close *controls.Pill
}

func Installer(d InstallerProps) giode.Element {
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
