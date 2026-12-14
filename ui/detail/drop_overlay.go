package detail

import (
	"coffer/internal/vault"
	"coffer/ui/theme"

	"github.com/xmhrnx/giode/v2"
)

func DropOverlay(a *vault.App) giode.Element {
	ac := theme.AccentFor(a.Color)

	return overlay(a, ac)
}
