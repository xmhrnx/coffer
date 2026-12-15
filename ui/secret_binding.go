package ui

import (
	"errors"

	"coffer/internal/vault"
	"coffer/ui/secrets"

	"github.com/xmhrnx/giode/v2"
)

// with points the row at e, for this frame.
func (s *secretRow) with(a *vault.App, e vault.Effective, blocked bool) giode.Element {
	s.app, s.secret = a, e
	r := s.root
	value, encodedSize, err := r.data.ResolvePreview(a, e.CISecret)
	source := r.data.DescribeSource(a, e.CISecret)
	sourceColor := "theme.muted"

	var perApp string
	switch e.Source {
	case vault.SourceBundleID:
		perApp = "bundle ID"
	case vault.SourceTeamID:
		perApp = "team ID"
	case vault.SourceProfile:
		perApp = "provisioning profile → base64"
	}
	switch {
	case e.Skipped:
	// The original description still applies to an excluded global.
	case a.IsGlobals() && perApp != "":
		source = "Each app's own " + perApp
	case errors.Is(err, vault.ErrNoProfile):
		source, sourceColor = "No provisioning profile in this app", "theme.danger"
	case err != nil:
		source += " — " + err.Error()
		sourceColor = "theme.danger"
	}

	row := secrets.RowProps{
		Secret: e, Source: source, SourceColor: sourceColor,
		Preview:  preview(e.Source, value, encodedSize),
		CopyName: s.copyName, CopyValue: s.copyValue.SetDisabled(err != nil),
	}
	if !a.IsGlobals() && e.Applies() && e.Source == vault.SourceProfile {
		label := "Change profile"
		if err != nil {
			label = "Choose profile"
			if len(a.ProvisioningProfiles()) == 1 {
				label = "Confirm profile"
			}
		}
		row.Profile = s.profile.Set(label, "profile")
	}
	if tip := s.pushTip(a, e, err, blocked); tip != "" {
		row.Push = s.push
	}

	switch {
	case !e.Inherited:
		s.edit.SetContent("Edit secret")
		row.Edit, row.Remove = s.edit, s.remove
	case !e.Overridden:
		if e.Applies() {
			s.edit.SetContent("Edit value for this app only")
			row.Edit = s.edit
		}
		s.include.SetChecked(!e.Skipped)

		tip := "Leave out of " + a.Name
		if e.Skipped {
			tip = "Give " + a.Name + " this global"
		}

		s.includeTip.SetContent(tip)
		row.Include = s.includeTip
	}
	return secrets.SecretRow(row)
}
