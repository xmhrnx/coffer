package vault

// ProvisioningProfiles lists this app's own profiles that have a file.
func (a *App) ProvisioningProfiles() []*Item {
	var out []*Item
	for _, it := range a.ItemsOf(KindProfile) {
		if len(it.Data) != 0 {
			out = append(out, it)
		}
	}
	return out
}

// SecretProfile looks up a confirmed profile without sorting or copying
// the app's items. Previewing a row and checking push status both call it.
func (a *App) SecretProfile(secretID string) (*Item, error) {
	id := a.SecretProfiles[secretID]
	hasProfile := false
	for _, item := range a.Items {
		if item.Kind != KindProfile || len(item.Data) == 0 {
			continue
		}
		hasProfile = true
		if id != "" && item.ID == id {
			return item, nil
		}
	}
	if !hasProfile {
		return nil, ErrNoProfile
	}
	if id == "" {
		return nil, ErrConfirmProfile
	}
	return nil, ErrProfileRemoved
}

func (a *App) SetSecretProfile(secretID, profileID string) {
	if profileID == "" {
		delete(a.SecretProfiles, secretID)
		return
	}
	if a.SecretProfiles == nil {
		a.SecretProfiles = make(map[string]string)
	}
	a.SecretProfiles[secretID] = profileID
}

// NeedsProfile reports whether this mapping blocks pushes for the app.
func (e Effective) NeedsProfile(a *App) bool {
	if !e.Applies() || e.Source != SourceProfile || a.IsGlobals() {
		return false
	}
	_, err := a.SecretProfile(e.ID)
	return err != nil
}

// PendingProfileSecrets lists the applicable profile mappings that block a push.
func (sp *Space) PendingProfileSecrets(a *App) []Effective {
	if a.IsGlobals() {
		return nil
	}
	var pending []Effective
	for _, e := range sp.EffectiveSecrets(a) {
		if e.NeedsProfile(a) {
			pending = append(pending, e)
		}
	}
	return pending
}
