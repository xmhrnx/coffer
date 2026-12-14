package ui

import (
	"coffer/ui/controls"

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
			return controls.Choice(func(s giode.PressState) giode.Element { return p.row(i, s) }, func(giode.ClickEvent) { p.pick(i) })
		})
		kids = append(kids, row)
	}

	return p.options(kids)
}
