package ui

import (
	"fmt"
	"strings"

	"coffer/ui/secrets"

	"github.com/xmhrnx/giode/v2"
)

func (p *valuePicker) rows() giode.Element {
	q := strings.ToLower(strings.TrimSpace(p.filter.Text()))

	var kids []giode.Element

	group := ""
	for i, c := range p.choices {
		if q != "" && !strings.Contains(strings.ToLower(c.group+" "+c.name+" "+c.field+" "+c.detail), q) {
			continue
		}

		if c.group != group {
			group = c.group
			kids = append(kids, secrets.Group(group))
		}

		row := giode.Keyed(p, fmt.Sprint(i, "/", c.key()), func() *giode.PressableElement {
			idx := i

			return giode.Pressable(func(s giode.PressState) giode.Element { return p.row(idx, s) }).
				OnPrimaryClick(func(giode.ClickEvent) { p.pick(idx) })
		})
		kids = append(kids, row)
	}

	return p.options(kids)
}
