package items

import (
	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

type FilePickerProps struct {
	Hovered, Picked, Verified bool
	Kind                      vault.Kind
	FileName                  string
	Preview                   *vault.Item
}

func FilePicker(d FilePickerProps) giode.Element {
	border := "theme.border"
	if d.Hovered {
		border = "theme.primary"
	}

	ks := Kinds[d.Kind]

	detail := ks.Label
	if d.Preview != nil && d.Preview.Detail != "" {
		detail = d.Preview.Detail
	}

	return d.picker(border, ks, detail)
}
