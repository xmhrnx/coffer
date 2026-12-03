// Package platform holds what Coffer needs from the operating system:
// the owner check that unlocks the vault, and the vault itself.
package platform

import "coffer/internal/vault"

// ServiceID names Coffer's entries in the Keychain.
const ServiceID = "com.coffer.vault"

// Vault loads and saves the encrypted vault.
type Vault interface {
	Load() (*vault.Data, error)
	Save(*vault.Data) error
	// Lock forgets the key held since Load.
	Lock()
}
