package ui

import (
	"coffer/ui/controls"

	"github.com/xmhrnx/giode/v2"
)

func (d *repoDialog) rows() giode.Element {
	matches := d.visible()
	if len(matches) > 0 && (len(d.matches) == 0 || d.matches[0].Path != matches[0].Path) {
		d.list.ScrollToKey(matches[0].Path, giode.LazyAlignStart)
	}
	d.matches = matches
	_, loaded := d.repos[d.kind]
	message := ""
	if loaded {
		message = "The token can't see any repositories"
		if d.search.Text() != "" {
			message = "No repositories match"
		}
	}
	return d.repositoryList(d.loading[d.kind], message)
}

func (d *repoDialog) repoCount() int    { return len(d.matches) }
func (d *repoDialog) repoKey(i int) any { return d.matches[i].Path }

func (d *repoDialog) repoRow(i int) giode.Element {
	path := d.matches[i].Path
	kind := d.kind
	return giode.Keyed(d, string(kind)+"/"+path, func() *giode.PressableElement {
		return controls.Choice(func(s giode.PressState) giode.Element { return d.row(path, s) }, func(giode.ClickEvent) {
			if d.picked != nil && d.kind == kind && d.linked(path) == nil {
				d.picked[path] = !d.picked[path]
			}
		})
	})
}
