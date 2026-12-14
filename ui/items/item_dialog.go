package items

import (
	"coffer/ui/theme"

	"github.com/xmhrnx/giode/v2"
)

func (d Editor) View() giode.Element {
	var title string
	if d.App != nil {
		title = "Add to " + d.App.Name
	}

	color := theme.Accents[0].From
	if d.App != nil {
		color = theme.AccentFor(d.App.Color).From
	}

	if d.IsSecret {
		d.Name.Placeholder("App-specific password for notarytool")
	} else {
		d.Name.Placeholder("Taken from the file")
	}
	return d.form(color, title)
}
