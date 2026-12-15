package ui

import (
	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

// The rows hold pointers into decrypted apps, including their files. Giode's
// global keyed state expires after 60 unused frames, which may never happen
// while locked. Keep these caches only for the current unlock.
type vaultRows struct {
	apps    *giode.KeyedCache[string, *appRow]
	items   *giode.KeyedCache[string, *itemCard]
	secrets *giode.KeyedCache[string, *secretRow]
}

func newVaultRows() *vaultRows {
	return &vaultRows{
		apps:    giode.NewKeyedCache[string, *appRow]().Retain(3),
		items:   giode.NewKeyedCache[string, *itemCard]().Retain(3),
		secrets: giode.NewKeyedCache[string, *secretRow]().Retain(3),
	}
}

// Input handlers can outlive their last layout. Detach their models even
// if the renderer still holds a reference to a button or its callback.
func (v *vaultRows) detach() {
	v.apps.Range(func(_ string, row *appRow) bool {
		row.app = nil
		return true
	})
	v.items.Range(func(_ string, card *itemCard) bool {
		card.app, card.item, card.revealed = nil, nil, false
		return true
	})
	v.secrets.Range(func(_ string, row *secretRow) bool {
		row.app, row.secret = nil, vault.Effective{}
		return true
	})
}
