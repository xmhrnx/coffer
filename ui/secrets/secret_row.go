package secrets

import (
	"github.com/xmhrnx/giode/v2"
)

func (r Row) View() giode.Element {
	e := r.Secret
	st := giode.Styles{Width: -1, Align: "center", Gap: 14, Padding: giode.SymmetricInset(0, 10), Wrap: "nowrap"}
	if !e.Applies() {
		st.Opacity = 0.5
	}

	return r.entry(e, st)
}
