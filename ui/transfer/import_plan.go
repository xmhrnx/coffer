package transfer

import (
	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

// plan lists what importing adds and replaces.
func plan(all *vault.Data, spaces []*vault.Space) giode.Element {
	rows := []giode.Element{}
	replacing := 0

	for _, sp := range spaces {
		replace := all.Replaces(sp) != nil
		if replace {
			replacing++
		}
		rows = append(rows, importRow(sp, replace))
	}

	note := "These profiles will be added alongside your existing profiles."

	switch {
	case len(all.Spaces) == 1 && all.Spaces[0].IsEmpty() && all.Replaces(all.Spaces[0]) == nil:
		note = "This vault's empty " + all.Spaces[0].Name + " profile is replaced."
	case replacing > 0:
		note = "Importing overwrites each profile marked “replaces yours” with the copy from the file. Other profiles stay as they are."
	}

	return summary(rows, note)
}
