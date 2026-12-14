package ui

import (
	"github.com/xmhrnx/giode/v2"
)

func (d *repoDialog) rows() giode.Element {
	repos := d.visible()
	_, loaded := d.repos[d.kind]
	message := ""
	if loaded {
		message = "The token can't see any repositories"
		if d.search.Text() != "" {
			message = "No repositories match"
		}
	}
	kids := make([]giode.Element, 0, len(repos))
	if !d.loading[d.kind] {
		for _, repo := range repos {
			path := repo.Path
			row := giode.Keyed(d, string(d.kind)+"/"+path, func() *giode.PressableElement {
				return giode.Pressable(func(s giode.PressState) giode.Element { return d.row(path, s) }).
					OnPrimaryClick(func(giode.ClickEvent) {
						if d.linked(path) == nil {
							d.picked[path] = !d.picked[path]
						}
					})
			})
			kids = append(kids, row)
		}

	}
	return d.repositoryList(d.loading[d.kind], kids, message)
}
