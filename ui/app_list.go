package ui

import "github.com/xmhrnx/giode/v2"

func (s *sidebar) rows() giode.Element {
	q := s.search.Text()
	s.apps = s.root.data.SortedApps(q)
	empty := "No apps yet"
	if q != "" {
		empty = "No apps match"
	}
	return s.appList(empty)
}

func (s *sidebar) appCount() int    { return len(s.apps) }
func (s *sidebar) appKey(i int) any { return s.apps[i].ID }

func (s *sidebar) appRow(i int) giode.Element {
	a := s.apps[i]
	r := s.root
	row := r.rows.apps.Get(a.ID, func() *appRow { return newAppRow(r) })
	return row.with(a, a.ID == r.selectedID)
}
