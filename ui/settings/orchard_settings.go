package settings

import (
	"coffer/ui/controls"

	"github.com/xmhrnx/giode/v2"
)

type OrchardProps struct {
	Paired, Pending, Writes, Confirming    bool
	Offline                                error
	Err                                    string
	Connect                                *controls.Pill
	Cancel, Copy, Keep, Revoke, Disconnect giode.Element
}

func Orchard(d OrchardProps) giode.Element {
	paired, pending := d.Paired, d.Pending
	label := "Connect Orchard"
	status := "Not connected"
	color := "theme.muted"
	help := "Only connect a trusted copy of Orchard. While Coffer is unlocked, Orchard can find apps and read or add signing credentials."
	if paired {
		label = "Pair again"
		status, color = "Connected", "theme.success"
		help = "While Coffer is unlocked, Orchard automatically finds apps in this vault and can read or add signing credentials."
		if !d.Writes {
			status, color = "Read only", "theme.warning"
			help = "Pair again to let Orchard add signing credentials to apps in this vault."
		}
		if d.Offline != nil {
			status, color = "Offline", "theme.danger"
			help = d.Offline.Error()
		}
	}
	if pending {
		status, color = "Pairing", "theme.warning"
		help = "Paste the code into Orchard. It works once and expires after three minutes."
	} else if d.Confirming {
		help = "Disconnect Orchard now? This stops access to the vault. Credentials already sent to builds stay with them."
	}
	d.Connect.Set(label, "link")
	return d.card(status, color, help)
}
