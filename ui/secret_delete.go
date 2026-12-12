package ui

import (
	"slices"

	"coffer/internal/vault"
)

func removeSecret(list []*vault.CISecret, id string) []*vault.CISecret {
	for i, s := range list {
		if s.ID == id {
			return slices.Delete(list, i, i+1)
		}
	}

	return list
}

// deleteSecret removes the mapping and its per-app choices together.
func (r *Root) deleteSecret(owner *vault.App, id string) {
	apps := []*vault.App{owner}
	if owner.IsGlobals() {
		apps = append(apps, r.data.Apps...)
	}
	before := slices.Clone(owner.Secrets)
	owner.Secrets = removeSecret(owner.Secrets, id)
	type choice struct {
		skipped bool
		profile string
	}
	old := make([]choice, len(apps))
	for i, a := range apps {
		old[i] = choice{a.SkipsGlobal(id), a.SecretProfiles[id]}
		a.SetSecretProfile(id, "")
		if owner.IsGlobals() {
			a.SetSkipsGlobal(id, false)
		}
	}
	if !r.save() {
		owner.Secrets = before
		for i, a := range apps {
			a.SetSecretProfile(id, old[i].profile)
			if owner.IsGlobals() {
				a.SetSkipsGlobal(id, old[i].skipped)
			}
		}
	}
}
