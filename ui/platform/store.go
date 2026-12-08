//go:build !demo

package platform

import (
	"coffer/internal/vault"
	"os"
	"path/filepath"

	"github.com/xmhrnx/giode"
)

// OpenVault returns the vault: its file in the user's application
// support folder, its key in the Keychain.
func OpenVault() (Vault, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}

	giode.SecureStore.Service = ServiceID

	return vault.NewStore(filepath.Join(dir, "Coffer", "vault.coffer"), giode.SecureStore, giode.ErrNotFound), nil
}
