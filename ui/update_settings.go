package ui

import (
	"strings"

	"coffer/internal/selfupdate"

	"github.com/xmhrnx/giode/autoupdate"
	"github.com/xmhrnx/giode/v2"
)

// onUpdateStep starts the step on the button. Checks belong to the unlocked
// session; downloading and installing each need their own click.
func (d *settingsDialog) onUpdateStep() {
	if d.updateStep == autoupdate.Check {
		d.root.checkUpdates(true)
		return
	}
	selfupdate.Updates.Begin(d.updateStep)
}

func (d *settingsDialog) updateOptions() giode.Element {
	u := &d.root.updates
	title := "Coffer " + strings.TrimPrefix(u.installed, "v")
	state := selfupdate.Updates.Status()
	status := u.status
	if state.Busy || state.Action != autoupdate.Check {
		status = state.Message
	}
	if u.installed == "" {
		title = "Coffer development build"
		status = "Install a versioned build to check for updates."
	}
	checking := u.run.cancel != nil
	if checking {
		status = "Checking for updates…"
	}
	if status == "" {
		status = "Stable releases from GitHub"
	}
	d.updateStep = state.Action
	d.nextUpdate.Set(state.Action.Label(), "")
	d.nextUpdate.SetDisabled(u.installed == "" || checking || state.Busy || state.Action == autoupdate.Done)
	return d.updateRow(title, status)
}
