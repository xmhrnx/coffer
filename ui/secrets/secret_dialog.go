package secrets

import (
	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

type EditorProps struct {
	App                                         *vault.App
	Editing, Override                           *vault.CISecret
	IsText, Random                              bool
	Name, Picker, Password, Value, Cancel, Save giode.Element
	Err                                         string
}

func Editor(d EditorProps) giode.Element {
	title := "New CI secret"
	if d.Editing != nil {
		title = "Edit " + d.Editing.Name
	}

	where := ""
	if d.App != nil {
		where = "For " + d.App.Name
		if d.App.IsGlobals() {
			where = "Shared by every app"
		}
	}

	if d.Override != nil {
		title = "Override " + d.Override.Name
		where = "Only for " + d.App.Name + " · the global value stays unchanged"
	}

	return d.form(title, where)
}
