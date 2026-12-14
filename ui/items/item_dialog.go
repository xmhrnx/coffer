package items

import (
	"coffer/internal/vault"
	"coffer/ui/theme"

	"github.com/xmhrnx/giode/v2"
)

type EditorProps struct {
	App                                                                 *vault.App
	Kind                                                                vault.Kind
	IsSecret                                                            bool
	Tabs, Pick, Secret, Password, KeyID, IssuerID, Install, Cancel, Add giode.Element
	Name                                                                *giode.InputElement
	Err                                                                 string
}

func Editor(d EditorProps) giode.Element {
	var title string
	if d.App != nil {
		title = "Add to " + d.App.Name
	}

	color := theme.Accents[0].From
	if d.App != nil {
		color = theme.AccentColor(d.App.Color)
	}

	if d.IsSecret {
		d.Name.Placeholder("App-specific password for notarytool")
	} else {
		d.Name.Placeholder("Taken from the file")
	}
	return d.form(color, title)
}
