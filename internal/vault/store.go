package vault

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// KeyStore holds the vault's key: the system's credential store.
type KeyStore interface {
	Get(name string) ([]byte, error)
	Set(name string, value []byte) error
}

// Store reads and writes the encrypted vault file.
type Store struct {
	path     string
	keys     KeyStore
	notFound error  // what keys.Get returns for a missing key
	held     []byte // the key, between Load and Lock
}

const (
	keyName = "vault.key"
	magic   = "COFFER1\n"
)

// ErrKeyMissing is returned when the vault file exists but its key is
// gone from the credential store: the file can't be read, and is left
// as it is.
var ErrKeyMissing = errors.New("the vault's key is missing from the Keychain")

// NewStore returns a store for the file at path, its key kept in keys
// under a fixed name; notFound is the error keys.Get returns for a
// name it doesn't hold.
func NewStore(path string, keys KeyStore, notFound error) *Store {
	return &Store{path: path, keys: keys, notFound: notFound}
}

// ErrKeyCorrupt is returned when the credential store holds something
// that isn't a vault key.
var ErrKeyCorrupt = errors.New("the vault's key in the Keychain is damaged")

// Load decrypts the vault, or returns an empty one the first time,
// creating its key. A vault file that went missing while its backup is
// still there is read from the backup.
func (s *Store) Load() (_ *Data, err error) {
	// Only cache a key for an unlocked vault. A retry must be able to pick
	// up a corrected key even when authentication itself succeeded.
	defer func() {
		if err != nil {
			s.Lock()
		}
	}()

	sealed, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		sealed, err = os.ReadFile(s.BackupPath())
	}

	fresh := errors.Is(err, fs.ErrNotExist)
	if err != nil && !fresh {
		return nil, fmt.Errorf("read vault: %w", err)
	}

	key, err := s.key()
	if err != nil {
		return nil, err
	}

	if fresh {
		d := &Data{}
		d.Normalize()

		return d, nil
	}

	plain, err := openInPlace(key, sealed)
	if err != nil {
		return nil, err
	}

	defer clear(plain)

	var d *Data
	if err := json.Unmarshal(plain, &d); err != nil {
		return nil, fmt.Errorf("decode vault: %w", err)
	}

	if err := checkVault(d); err != nil {
		return nil, err
	}
	d.Normalize()

	return d, nil
}

// Check before Normalize replaces the version and before Save can discard
// fields written by a newer release.
func checkVault(d *Data) error {
	switch {
	case d == nil:
		return errors.New("vault data is missing")
	case d.Version > DataVersion:
		return errors.New("this vault comes from a newer Coffer; update Coffer to open it")
	default:
		return nil
	}
}

// Save encrypts d and replaces the vault file atomically.
func (s *Store) Save(d *Data) error {
	if err := checkVault(d); err != nil {
		return err
	}

	key, err := s.key()
	if err != nil {
		return err
	}

	plain, err := json.Marshal(d)
	if err != nil {
		return fmt.Errorf("encode vault: %w", err)
	}

	defer clear(plain)

	sealed, err := seal(key, plain)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return fmt.Errorf("create vault folder: %w", err)
	}

	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".vault-*")
	if err != nil {
		return fmt.Errorf("write vault: %w", err)
	}

	defer func() { _ = os.Remove(tmp.Name()) }() // gone already once renamed

	if _, err := tmp.Write(sealed); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write vault: %w", err)
	}

	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write vault: %w", err)
	}

	if err := tmp.Close(); err != nil {
		return fmt.Errorf("write vault: %w", err)
	}

	if err := s.backup(); err != nil {
		return err
	}

	if err := os.Rename(tmp.Name(), s.path); err != nil {
		return fmt.Errorf("write vault: %w", err)
	}

	syncDir(filepath.Dir(s.path))

	return nil
}

// syncDir flushes a folder's entries, so a rename in it survives a
// crash. It's best effort: not every system can sync a folder.
func syncDir(dir string) {
	if f, err := os.Open(dir); err == nil { //nolint:gosec // G304: the vault's own folder
		_ = f.Sync()
		_ = f.Close()
	}
}

// BackupPath is where Save keeps the vault as it was before its last
// write, sealed with the same key.
func (s *Store) BackupPath() string { return s.path + ".bak" }

// backup copies the current vault file, if any, to BackupPath.
func (s *Store) backup() error {
	prev, err := os.Open(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("back up vault: %w", err)
	}

	defer prev.Close()

	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".vault-bak-*")
	if err != nil {
		return fmt.Errorf("back up vault: %w", err)
	}

	defer func() { _ = os.Remove(tmp.Name()) }() // gone already once renamed

	_, err = io.Copy(tmp, prev)
	if err == nil {
		err = tmp.Sync()
	}

	if cerr := tmp.Close(); err == nil {
		err = cerr
	}

	if err == nil {
		err = os.Rename(tmp.Name(), s.BackupPath())
	}

	if err != nil {
		return fmt.Errorf("back up vault: %w", err)
	}

	return nil
}
