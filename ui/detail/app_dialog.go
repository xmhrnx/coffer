package detail

import (
	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

type EditorProps struct {
	Editing                                                               *vault.App
	Color                                                                 int
	Name, BundleID, TeamID, GitHub, GitLab, Notes, Swatches, Cancel, Save giode.Element
	Err                                                                   string
}

func Editor(d EditorProps) giode.Element {
	title, sub := "New app", "Everything you add is kept together under it."
	if d.Editing != nil {
		title, sub = "Edit app", d.Editing.Name
	}

	return d.form(title, sub)
}
