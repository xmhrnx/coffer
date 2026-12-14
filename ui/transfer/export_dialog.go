package transfer

import (
	"coffer/ui/format"

	"github.com/xmhrnx/giode/v2"
)

type ExportProps struct {
	Count                       int
	Profile                     string
	Scope                       *giode.SegmentedElement
	Pass, Confirm, Cancel, Save giode.Element
	Err                         string
}

func Export(d ExportProps) giode.Element {
	several := d.Count > 1
	sub := "All " + format.Count(d.Count, "profile")

	switch {
	case !several:
		sub = d.Profile
	case d.Scope.Selected() == 1:
		sub = "Only " + d.Profile
	}

	return d.form(several, sub)
}
