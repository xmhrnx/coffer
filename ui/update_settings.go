package ui

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
)

func (d *settingsDialog) onCheckUpdates() { d.root.checkUpdates(true) }

func (d *settingsDialog) updateOptions() giode.Element {
	u := &d.root.updates
	title := "Coffer " + strings.TrimPrefix(u.installed, "v")
	status := u.status
	if u.installed == "" {
		title = "Coffer development build"
		d.checkUpdates.Set("View releases", "download")
	}
	if u.run.cancel != nil {
		status = "Checking for updates…"
	}
	if status == "" {
		status = "Stable releases from GitHub"
	}
	d.checkUpdates.SetDisabled(u.run.cancel != nil)
	return d.updateRow(title, status, u.available != "")
}
