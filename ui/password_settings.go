package ui

import (
	"coffer/internal/vault"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
)

type passwordSettingsDialog struct {
	root                   *Root
	isOpen                 bool
	dialog                 *giode.DialogElement
	generator              passwordGenerator
	cancel, defaults, save *pillButton
}

func newPasswordSettingsDialog(r *Root) *passwordSettingsDialog {
	d := &passwordSettingsDialog{root: r}
	d.generator.init(nil)
	d.cancel = newPillButton("Cancel", "", toneQuiet).handle(d.close)
	d.defaults = newPillButton("Reset to default", "", toneQuiet).handle(func() {
		d.generator.reset(vault.DefaultPasswordOptions())
	})
	d.save = newPillButton("Save", "check", tonePrimary).handle(d.commit)
	d.dialog = giode.Dialog(&d.isOpen, d.content, dialogPanel).Padding(giode.UniformInset(24))
	return d
}

func (d *passwordSettingsDialog) open() {
	d.generator.reset(d.root.all.PasswordOptions())
	d.isOpen = true
}

func (d *passwordSettingsDialog) close() { d.isOpen = false }
func (d *passwordSettingsDialog) Layout(gtx layout.Context) layout.Dimensions {
	return d.dialog.Layout(gtx)
}

func (d *passwordSettingsDialog) commit() {
	if !d.isOpen || d.root.all == nil {
		return
	}
	options := d.generator.options()
	if err := options.Validate(); err != nil {
		d.generator.err = err.Error()
		return
	}
	v := d.root.all
	old := v.PasswordDefaults
	v.PasswordDefaults = &options
	if !d.root.save() {
		v.PasswordDefaults = old
		return
	}
	d.close()
}
