package items

import (
	"github.com/xmhrnx/giode/v2"
)

func (c Card) View() giode.Element {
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
