package ui

import (
	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2"
)

// unlockedOnly lays out el only while the vault is open.
type unlockedOnly struct {
	root *Root
	el   giode.Element
}

func (u unlockedOnly) Layout(gtx layout.Context) layout.Dimensions {
	if u.root.data == nil {
		return layout.Dimensions{}
	}

	return u.el.Layout(gtx)
}
