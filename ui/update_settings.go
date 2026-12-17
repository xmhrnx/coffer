package ui

import (
	"strings"

	"coffer/internal/updates"

	"github.com/xmhrnx/giode/v2"
)

func (d *settingsDialog) onCheckUpdates() {
	if d.root.updates.ready != nil {
		d.root.updates.discard()
		d.root.scheduleUpdates()
		return
	}
	d.root.checkUpdates(true)
}

func (d *settingsDialog) onUpdate() {
	u := &d.root.updates
	switch {
	case u.transfer != nil:
		u.discard()
		d.root.scheduleUpdates()
	case u.ready != nil:
		giode.AfterLayout(d.root.installUpdate)
	default:
		d.root.downloadUpdate()
	}
}

func (d *settingsDialog) hasChanges() bool {
	acc := d.root.data.Accounts
	return d.githubToken.Text() != acc.GitHubToken || d.gitlabToken.Text() != acc.GitLabToken ||
		d.gitlabURL.Text() != acc.GitLabURL || d.generator.options() != d.root.all.PasswordOptions() ||
		d.autoUpdates.Checked() == d.root.all.UpdateChecksDisabled
}

func (d *settingsDialog) updateOptions() giode.Element {
	u := &d.root.updates
	title := "Coffer " + strings.TrimPrefix(u.installed, "v")
	status := u.status
	if u.installed == "" {
		title = "Coffer development build"
		status = "Install a versioned build to check for updates."
	}
	if u.run.cancel != nil {
		status = "Checking for updates…"
	}
	if status == "" {
		status = "Stable releases from GitHub"
	}
	d.checkUpdates.Set("Check for updates", "").SetDisabled(u.installed == "" || u.run.cancel != nil || u.transfer != nil)
	d.update.SetDisabled(u.run.cancel != nil)
	switch {
	case u.ready != nil:
		d.checkUpdates.Set("Discard", "")
		d.update.Set(updates.InstallLabel, "download")
	case u.transfer != nil:
		d.update.Set("Cancel download", "")
	default:
		d.update.Set("Update now", "download")
	}
	return d.updateRow(title, status, u.available.Tag != "")
}
