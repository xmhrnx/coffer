package vault

import "strings"

// AddStandardSecrets adds the secret names Apple CI workflows commonly
// expect (GitHub's "Installing an Apple certificate on macOS runners"
// guide, fastlane and App Store Connect uploads), mapped to a's items,
// skipping names a or the globals already define. It returns how many
// were added.
func (sp *Space) AddStandardSecrets(a *App) int {
	return sp.AddStandardSecretsWithOptions(a, DefaultPasswordOptions())
}

func (sp *Space) AddStandardSecretsWithOptions(a *App, options PasswordOptions) int {
	taken := map[string]bool{}

	for _, e := range sp.EffectiveSecrets(a) {
		if !e.Skipped {
			taken[e.Name] = true
		}
	}

	n := 0

	for _, c := range standardSecrets(a) {
		if taken[c.name] || (c.item == nil && c.source.readsItem()) {
			continue
		}

		s := &CISecret{ID: NewID(), Name: c.name, Source: c.source}
		if c.source == SourceText {
			password, err := GeneratePassword(options)
			if err != nil {
				continue
			}
			s.Value = password
		}
		if c.item != nil {
			s.ItemID = c.item.ID
		}

		a.Secrets = append(a.Secrets, s)
		taken[c.name] = true
		n++
	}

	return n
}

// standardSecret is a secret AddStandardSecrets may add.
type standardSecret struct {
	name   string
	source Source
	item   *Item
}

// standardSecrets lists the secrets AddStandardSecrets offers a, in
// order; of two with the same name, the first that can be added wins.
func standardSecrets(a *App) []standardSecret {
	cert := pick(a.ItemsOf(KindP12), "Distribution", "Developer ID")
	profiles := a.ProvisioningProfiles()
	key := pick(a.ItemsOf(KindAPIKey))

	list := []standardSecret{
		{name: "BUILD_CERTIFICATE_BASE64", source: SourceBase64, item: cert},
		{name: "P12_PASSWORD", source: SourcePassword, item: cert},
	}
	if a.IsGlobals() || len(profiles) > 0 {
		list = append(list, standardSecret{name: "BUILD_PROVISION_PROFILE_BASE64", source: SourceProfile})
	}

	list = append(list,
		standardSecret{name: "KEYCHAIN_PASSWORD", source: SourceText},
		standardSecret{name: "APP_STORE_CONNECT_API_KEY_BASE64", source: SourceBase64, item: key},
	)
	if key != nil && key.KeyID != "" {
		list = append(list, standardSecret{name: "APP_STORE_CONNECT_API_KEY_ID", source: SourceKeyID, item: key})
	}

	if key != nil && key.IssuerID != "" {
		list = append(list, standardSecret{name: "APP_STORE_CONNECT_ISSUER_ID", source: SourceIssuerID, item: key})
	}

	if a.IsGlobals() || a.TeamID != "" {
		list = append(list, standardSecret{name: "APPLE_TEAM_ID", source: SourceTeamID})
	}

	if a.IsGlobals() || a.BundleID != "" {
		list = append(list, standardSecret{name: "APP_BUNDLE_ID", source: SourceBundleID})
	}

	return list
}

// readsItem reports whether s reads one of an app's items, rather than
// the app itself or a typed value.
func (s Source) readsItem() bool {
	switch s {
	case SourceBase64, SourcePassword, SourceKeyID, SourceIssuerID:
		return true
	case SourceText, SourceBundleID, SourceTeamID, SourceProfile:
		return false
	}

	return false
}

// pick returns the first item whose detail or name mentions one of
// prefer, in order, else the first item, else nil.
func pick(items []*Item, prefer ...string) *Item {
	for _, p := range prefer {
		for _, it := range items {
			if strings.Contains(it.Detail, p) || strings.Contains(it.Name, p) {
				return it
			}
		}
	}

	if len(items) > 0 {
		return items[0]
	}

	return nil
}
