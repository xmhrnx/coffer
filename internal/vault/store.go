package vault

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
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

	plain, err := open(key, sealed)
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

// exists reports whether there is a vault file or a backup of one.
func (s *Store) exists() (bool, error) {
	for _, p := range []string{s.path, s.BackupPath()} {
		_, err := os.Lstat(p)
		if err == nil {
			return true, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return false, fmt.Errorf("check vault file: %w", err)
		}
	}
	return false, nil
}

// BackupPath is where Save keeps the vault as it was before its last
// write, sealed with the same key.
func (s *Store) BackupPath() string { return s.path + ".bak" }

// backup copies the current vault file, if any, to BackupPath.
func (s *Store) backup() error {
	prev, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("back up vault: %w", err)
	}

	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".vault-bak-*")
	if err != nil {
		return fmt.Errorf("back up vault: %w", err)
	}

	defer func() { _ = os.Remove(tmp.Name()) }() // gone already once renamed

	_, err = tmp.Write(prev)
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

// Lock forgets the key held since Load; the next Load or Save reads it
// from the credential store again.
func (s *Store) Lock() {
	clear(s.held)
	s.held = nil
}

// key returns the vault key, creating it only when there's no vault
// file yet: a missing key next to an existing file is an error, never
// a reason to start over.
func (s *Store) key() ([]byte, error) {
	if s.held != nil {
		return s.held, nil
	}

	key, err := s.keys.Get(keyName)
	switch {
	case err == nil && len(key) == 32:
		s.held = bytes.Clone(key) // Lock clears it, and the caller may own key
		return s.held, nil
	case err != nil && !errors.Is(err, s.notFound):
		return nil, fmt.Errorf("read the vault key: %w", err)
	}

	exists, statErr := s.exists()
	if statErr != nil {
		return nil, statErr
	}
	if exists {
		if err == nil {
			return nil, ErrKeyCorrupt
		}
		return nil, ErrKeyMissing
	}

	key = make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}

	if err := s.keys.Set(keyName, key); err != nil {
		return nil, fmt.Errorf("save the vault key: %w", err)
	}

	s.held = bytes.Clone(key)

	return s.held, nil
}

func seal(key, plain []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}

	out := append([]byte(magic), nonce...)

	return gcm.Seal(out, nonce, plain, []byte(magic)), nil
}

func open(key, sealed []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}

	if len(sealed) < len(magic)+gcm.NonceSize() || string(sealed[:len(magic)]) != magic {
		return nil, errors.New("the vault file is damaged")
	}

	body := sealed[len(magic):]

	plain, err := gcm.Open(nil, body[:gcm.NonceSize()], body[gcm.NonceSize():], []byte(magic))
	if err != nil {
		return nil, errors.New("the vault can't be decrypted with the key in the Keychain")
	}

	return plain, nil
}

func newGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	return cipher.NewGCM(block)
}
