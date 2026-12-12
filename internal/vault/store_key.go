package vault

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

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
