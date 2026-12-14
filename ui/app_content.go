package ui

import (
	"github.com/xmhrnx/giode/v2"
)

func (v *appView) content() giode.Element {
	a := v.root.selected()
	var groups []giode.Element
	if a != nil {
		for _, s := range sections {
			items := a.ItemsOf(s.kinds...)
			if len(items) > 0 {
				groups = append(groups, v.section(a, s.title, items))
			}
		}
	}
	return v.details(a, groups)
}
