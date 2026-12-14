package ui

import (
	"github.com/xmhrnx/giode/v2"
)

func (s *sidebar) rows() giode.Element {
	r := s.root
	apps := r.data.SortedApps(s.search.Text())

	rows := make([]giode.Element, 0, len(apps)+1)
	for _, a := range apps {
		row := r.rows.apps.Get(a.ID, func() *appRow { return newAppRow(r) })
		rows = append(rows, row.with(a, a.ID == r.selectedID))
	}

	empty := "No apps yet"
	if s.search.Text() != "" {
		empty = "No apps match"
	}
	return s.appList(rows, empty)
}
