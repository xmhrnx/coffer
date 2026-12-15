package vault

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestStoreFailedLoadForgetsKey(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "vault.coffer")
	keys := memKeys{}
	s := NewStore(path, keys, errNotFound)
	mustCreate(t, s)
	good := keys[keyName]
	keys[keyName] = bytes.Repeat([]byte{1}, 32)
	if _, err := s.Load(); err == nil {
		t.Fatal("wrong key opened the vault")
	}
	if s.held != nil {
		t.Error("failed load retained the rejected key")
	}
	keys[keyName] = good
	if _, err := s.Load(); err != nil {
		t.Fatalf("retry after restoring the key: %v", err)
	}
}

func TestStoreRejectsUnsupportedData(t *testing.T) {
	t.Parallel()
	for name, data := range map[string]string{
		"newer":     `{"version":999,"profiles":[{"id":"new","extra":"future data"}]}`,
		"null":      "null",
		"malformed": "{",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "vault.coffer")
			keys := memKeys{keyName: make([]byte, 32)}
			s := NewStore(path, keys, errNotFound)
			payload, err := seal(keys[keyName], []byte(data))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, payload, 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Load(); err == nil {
				t.Error("unsupported vault opened")
			}
			if s.held != nil {
				t.Error("failed load kept a cached key")
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, payload) {
				t.Fatal("load changed the vault file")
			}
		})
	}
}

func TestStoreRejectedSaveKeepsVault(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "vault.coffer")
	s := NewStore(path, memKeys{}, errNotFound)
	mustCreate(t, s)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range []*Data{nil, {Version: DataVersion + 1}} {
		if err := s.Save(d); err == nil {
			t.Error("unsupported contents saved")
		}
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, before) {
		t.Fatal("unsupported save changed vault file")
	}
}

func TestStoreDoesNotCreateKeyWhenVaultPathIsUnreadable(t *testing.T) {
	t.Parallel()

	root := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(root, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	keys := memKeys{}
	s := NewStore(filepath.Join(root, "vault.coffer"), keys, errNotFound)
	if err := s.Save(&Data{}); err == nil {
		t.Fatal("saved into a file")
	}
	if _, ok := keys[keyName]; ok {
		t.Fatal("created a key without establishing that the vault is absent")
	}
}

func TestOpenInPlace(t *testing.T) {
	t.Parallel()
	key := make([]byte, 32)
	want := bytes.Repeat([]byte("sample"), 1<<16)
	buf, err := seal(key, want)
	if err != nil {
		t.Fatal(err)
	}
	damaged := bytes.Clone(buf)
	damaged[len(damaged)-1] ^= 1
	if _, err := openInPlace(key, damaged); err == nil {
		t.Fatal("accepted a damaged vault")
	}
	plain, err := openInPlace(key, buf)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(plain, want) {
		t.Fatal("decrypted data changed")
	}
	if i := bytes.Index(buf, want); i < 0 || &buf[i] != &plain[0] {
		t.Fatal("plaintext did not reuse the file buffer")
	}
}
