package items

import (
	"coffer/internal/vault"
	"coffer/ui/controls"

	"github.com/xmhrnx/giode/v2"
)

type CardProps struct {
	Item                                     *vault.Item
	Subtitle                                 string
	Revealed                                 bool
	Reveal                                   *controls.IconButton
	Password, B64, Install, SaveFile, Remove giode.Element
	KeyID, Issuer                            *controls.Pill
}

func Card(c CardProps) giode.Element {
	it := c.Item
	ks := Kinds[it.Kind]

	if it.KeyID != "" {
		c.KeyID.Set("Key ID  "+it.KeyID, "copy")
	}
	if it.IssuerID != "" {
		c.Issuer.Set("Issuer ID", "copy")
	}
	return c.card(it, ks)
}
