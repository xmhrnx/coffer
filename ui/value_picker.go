package ui

import (
	"github.com/xmhrnx/giode/v2"
)

// valuePicker lists the values a CI secret can take inside the secret
// dialog, grouped and filterable, one line per value: it scrolls with
// the dialog's own scroll rather than as a popup over the window.
type valuePicker struct {
	choices  []secretChoice
	matches  []int
	selected int
	onChange func(i int)

	filter *giode.InputElement
	list   *giode.LazyListElement
}

func newValuePicker(onChange func(int)) *valuePicker {
	p := &valuePicker{onChange: onChange}
	p.bindControls()
	return p
}

// set replaces the choices and selects one, clearing the filter.
func (p *valuePicker) set(choices []secretChoice, selected int) {
	p.choices, p.selected = choices, selected
	p.filter.SetText("")
	p.matches = nil
	p.list.ScrollToKey(0, giode.LazyAlignStart)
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
	return p.option(i, s, c)
}
