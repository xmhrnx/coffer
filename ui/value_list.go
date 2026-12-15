package ui

import (
	"strings"

	"coffer/ui/controls"

	"github.com/xmhrnx/giode/v2"
)

func (p *valuePicker) rows() giode.Element {
	q := strings.ToLower(strings.TrimSpace(p.filter.Text()))
	p.matches = p.matches[:0]
	for i, c := range p.choices {
		if q == "" || strings.Contains(strings.ToLower(c.group+" "+c.name+" "+c.field+" "+c.detail), q) {
			p.matches = append(p.matches, i)
		}
	}
	return p.options()
}

func (p *valuePicker) choiceCount() int    { return len(p.matches) }
func (p *valuePicker) choiceKey(i int) any { return p.matches[i] }

func (p *valuePicker) choiceRow(i int) giode.Element {
	index := p.matches[i]
	c := p.choices[index]
	heading := ""
	if i == 0 || c.group != p.choices[p.matches[i-1]].group {
		heading = c.group
	}
	row := giode.Keyed(p, struct {
		Index int
		Key   string
	}{index, c.key()}, func() *giode.PressableElement {
		return controls.Choice(func(s giode.PressState) giode.Element { return p.row(index, s) }, func(giode.ClickEvent) { p.pick(index) })
	})
	return choiceWithHeading(heading, row)
}
