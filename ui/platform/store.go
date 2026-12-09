//go:build !demo

package platform

import (
	"coffer/internal/vault"
	"os"
	"path/filepath"

	"github.com/xmhrnx/giode/v2/system/securestore"
)

// OpenVault returns the vault: its file in the user's application
// support folder, its key in the Keychain.
func OpenVault() (Vault, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}

	securestore.Service = ServiceID

	return vault.NewStore(filepath.Join(dir, "Coffer", "vault.coffer"), systemKeyStore{}, securestore.ErrNotFound), nil
}

type systemKeyStore struct{}

func (systemKeyStore) Get(name string) ([]byte, error) {
	return securestore.Get(name)
}

func (systemKeyStore) Set(name string, value []byte) error {
	return securestore.Set(name, value)
}
