package ui

import (
	"fmt"
	"strings"
	"time"

	"coffer/internal/vault"
	"coffer/ui/items"
)

// secretChoice is one entry of the secret dialog's value list.
type secretChoice struct {
	group  string // heading it's listed under
	name   string // what it reads from
	field  string // which part of it, for items
	detail string // what tells it apart from items of the same name
	icon   string
	color  string
	source vault.Source
	itemID string
	random bool
}

func (c secretChoice) key() string {
	return fmt.Sprint(c.source, "/", c.itemID, "/", c.random)
}

// buildChoices lists every value a secret of a can take: typed text,
// the app's IDs, and each field of the app's and the globals' items.
func (d *secretDialog) buildChoices(a *vault.App) []secretChoice {
	const general = "General"

	gray := "#94A3B8"

	idsFrom := "App's"
	if a.IsGlobals() {
		idsFrom = "Each app's"
	}

	out := []secretChoice{
		{group: general, name: "Custom value", icon: "pencil", color: gray, source: vault.SourceText},
		{group: general, name: "Generate a password", icon: "sparkles", color: gray, source: vault.SourceText, random: true},
		{group: general, name: idsFrom + " bundle ID", icon: "package", color: gray, source: vault.SourceBundleID},
		{group: general, name: idsFrom + " team ID", icon: "certificate", color: gray, source: vault.SourceTeamID},
		{
			group: general, name: idsFrom + " provisioning profile", field: "base64", icon: items.Kinds[vault.KindProfile].Icon,
			color: items.Kinds[vault.KindProfile].Color, source: vault.SourceProfile,
		},
	}

	owners := []*vault.App{a}
	if !a.IsGlobals() {
		owners = append(owners, d.root.data.Globals)
	}

	for _, owner := range owners {
		group := owner.Name + " items"
		if owner.IsGlobals() {
			group = "Global items"
		}

		for _, it := range owner.Items {
			ks := items.Kinds[it.Kind]
			detail := itemDetail(it)

			add := func(field string, src vault.Source) {
				out = append(out, secretChoice{group: group, name: it.Name, field: field, detail: detail, icon: ks.Icon, color: ks.Color, source: src, itemID: it.ID})
			}
			if len(it.Data) > 0 {
				add("base64", vault.SourceBase64)
			}

			if it.Password != "" {
				add("password", vault.SourcePassword)
			}

			if it.KeyID != "" {
				add("key ID", vault.SourceKeyID)
			}

			if it.IssuerID != "" {
				add("issuer ID", vault.SourceIssuerID)
			}
		}
	}

	return out
}

// itemDetail is the kind, expiry and file of it, on one line.
func itemDetail(it *vault.Item) string {
	parts := []string{items.Kinds[it.Kind].Label}
	if l := vault.ExpiryLabel(it.Expires, time.Now()); l != "" {
		parts = append(parts, l)
	}

	if it.FileName != "" {
		parts = append(parts, it.FileName)
	}

	return strings.Join(parts, " · ")
}
