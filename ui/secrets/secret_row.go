package secrets

import (
	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

type RowProps struct {
	Secret                             vault.Effective
	Source, SourceColor, Preview       string
	CopyName, CopyValue, Profile, Push giode.Element
	Edit, Remove, Include              giode.Element
}

func SecretRow(r RowProps) giode.Element {
	e := r.Secret
	st := giode.Styles{Width: -1, Align: "center", Gap: 14, Padding: giode.SymmetricInset(0, 10), Wrap: "nowrap"}
	if !e.Applies() {
		st.Opacity = 0.5
	}

	return r.entry(e, st)
}
