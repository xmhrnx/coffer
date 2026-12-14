package navigation

import (
	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

type ProfileEditorProps struct {
	Editing                              *vault.Space
	CanDelete                            bool
	Color                                int
	Name, Swatches, Remove, Cancel, Save giode.Element
	Err                                  string
}

func ProfileEditor(d ProfileEditorProps) giode.Element {
	title, sub := "New profile", "Its own apps, globals and connections, kept apart from your other profiles."
	if d.Editing != nil {
		title, sub = "Edit profile", d.Editing.Name
	}

	return d.form(title, sub)
}
