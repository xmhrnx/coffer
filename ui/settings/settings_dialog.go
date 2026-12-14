package settings

import (
	"github.com/xmhrnx/giode/v2"
)

func (d Page) View() giode.Element {
	sub := "GitHub and GitLab tokens apply to this profile. Orchard and password defaults apply to the whole vault."
	if d.Reason != "" {
		sub = d.Reason
	}
	return d.page(sub)
}
