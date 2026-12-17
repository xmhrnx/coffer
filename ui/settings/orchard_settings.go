package settings

import "github.com/xmhrnx/giode/v2"

type OrchardProps struct {
	Disabled               bool
	Offline                error
	Enable, Disable, Retry giode.Element
}

func Orchard(d OrchardProps) giode.Element {
	status, color := "Automatic", "theme.success"
	help := "While Coffer is unlocked, the installed Orchard app can find projects and read or add signing credentials on this computer."
	if d.Disabled {
		status, color = "Disabled", "theme.muted"
		help = "Orchard access is off for every profile in this vault."
	} else if d.Offline != nil {
		status, color = "Offline", "theme.danger"
		help = d.Offline.Error()
	}
	return d.card(status, color, help)
}
