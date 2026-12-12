package ui

import (
	"coffer/ui/controls"
	"coffer/ui/secrets"

	"github.com/xmhrnx/giode/v2"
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

	if len(p.choices) == 0 {
		return secretChoice{}
	}
	return p.choices[0]
}

func (p *valuePicker) view() giode.Element {
	return controls.SearchableList(p.filter, p.list, 300)
}

func (p *valuePicker) pick(i int) {
	p.selected = i
	if p.onChange != nil {
		p.onChange(i)
	}
}

func (p *valuePicker) row(i int, s giode.PressState) giode.Element {
	if i < 0 || i >= len(p.choices) {
		return nil
	}
	c := p.choices[i]
	return secrets.ChoiceRow{
		Hovered:  s.Hovered,
		Selected: i == p.selected,
		Name:     c.name,
		Field:    c.field,
		Detail:   c.detail,
		Icon:     c.icon,
		Color:    c.color,
	}.View()
}
