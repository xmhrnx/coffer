package ui

import (
	"fmt"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// valuePicker lists the values a CI secret can take inside the secret
// dialog, grouped and filterable, one line per value: it scrolls with
// the dialog's own scroll rather than as a popup over the window.
type valuePicker struct {
	choices  []secretChoice
	selected int
	onChange func(i int)

	filter *giode.InputElement
	list   *giode.ScrollElement
}

func newValuePicker(onChange func(int)) *valuePicker {
	p := &valuePicker{onChange: onChange}
	p.filter = giode.Input.Text("Filter values", giode.Styles{
		Background: "transparent", BorderColor: "transparent", Color: "theme.text", FontSize: 13,
		Padding: giode.SymmetricInset(4, 7),
	})
	p.list = giode.Scroll(p.rows, giode.Styles{ScrollBar: giode.ScrollBar{Width: 5, ThumbColor: "theme.border"}})

	return p
}

// set replaces the choices and selects one, clearing the filter.
func (p *valuePicker) set(choices []secretChoice, selected int) {
	p.choices, p.selected = choices, selected
	p.filter.SetText("")
	p.list.ScrollTo(0)
}

func (p *valuePicker) choice() secretChoice {
	if p.selected >= 0 && p.selected < len(p.choices) {
		return p.choices[p.selected]
	}

	return p.choices[0]
}

func (p *valuePicker) view() giode.Element {
	return searchableList(p.filter, p.list, 300)
}

// searchableList is a list under a search field, in one bordered box.
func searchableList(search, list giode.Element, height properties.Height) giode.Element {
	return giode.Stack(giode.Styles{
		Width: -1, BorderRadius: 10, BorderWidth: 1, BorderColor: "theme.border", Background: "theme.field", Overflow: giode.OverflowHidden,
	},
		giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Gap: 6, Wrap: giode.WrapNoWrap, Padding: giode.Inset{Left: 10, Right: 4}},
			icon("search", 14, "theme.faint"), giode.Box(giode.Styles{FlexGrow: 1}, search)),
		giode.Box(giode.Styles{Width: -1, Height: 1, Background: "theme.border"}),
		giode.Box(giode.Styles{Width: -1, Height: height}, list),
	)
}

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
			kids = append(kids, giode.Box(giode.Styles{Padding: giode.Inset{Left: 10, Top: 10, Bottom: 4}}, giode.Text(group, labelText)))
		}

		row := giode.Keyed(p, fmt.Sprint(i, "/", c.key()), func() *giode.PressableElement {
			idx := i

			return giode.Pressable(func(s giode.PressState) giode.Element { return p.row(idx, s) }).
				OnPrimaryClick(func(giode.ClickEvent) { p.pick(idx) })
		})
		kids = append(kids, row)
	}

	if len(kids) == 0 {
		kids = append(kids, giode.Box(giode.Styles{Padding: giode.UniformInset(14)}, giode.Text("Nothing matches", mutedText)))
	}

	return giode.Stack(giode.Styles{Width: -1, Gap: 1, Padding: giode.Inset{Left: 4, Right: 10, Bottom: 6}}, kids...)
}

func (p *valuePicker) pick(i int) {
	p.selected = i
	if p.onChange != nil {
		p.onChange(i)
	}
}

func (p *valuePicker) row(i int, s giode.PressState) giode.Element {
	if i >= len(p.choices) {
		return giode.Box(giode.Styles{})
	}

	c := p.choices[i]
	bg := ""

	switch {
	case i == p.selected:
		bg = "theme.selected"
	case s.Hovered:
		bg = "theme.hover"
	}

	mark := giode.Box(giode.Styles{Width: 14})
	if i == p.selected {
		mark = giode.Box(giode.Styles{Width: 14}, icon("check", 14, "theme.primary"))
	}

	kids := []giode.Element{
		mark,
		icon(c.icon, 15, c.color),
	}

	text := []giode.Element{giode.Text(c.name, giode.Styles{Color: "theme.text", FontSize: 13})}
	if c.detail != "" {
		text = append(text, giode.Text(c.detail, giode.Styles{Color: "theme.muted", FontSize: 11.5}))
	}

	kids = append(kids, giode.Stack(giode.Styles{FlexGrow: 1, Width: -1, Gap: 2}, text...))
	if c.field != "" {
		kids = append(kids, tag(c.field, c.color))
	}

	return giode.Row(giode.Styles{
		Width: -1, Align: giode.AlignCenter, Gap: 9, Wrap: giode.WrapNoWrap, Padding: giode.SymmetricInset(8, 7),
		BorderRadius: 7, Background: bg, Cursor: giode.CursorPointer,
	}, kids...)
}
