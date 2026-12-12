package transfer

import (
	"coffer/internal/vault"
	"coffer/ui/format"
)

func spaceSummary(sp *vault.Space) string {
	items := len(sp.Globals.Items)

	secrets := len(sp.Globals.Secrets)
	for _, a := range sp.Apps {
		items += len(a.Items)
		secrets += len(a.Secrets)
	}

	return format.Count(len(sp.Apps), "app") + " · " + format.Count(items, "item") + " · " + format.Count(secrets, "secret")
}
