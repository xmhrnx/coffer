package vault

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

var errNotFound = errors.New("not found")

type memKeys map[string][]byte

func (m memKeys) Get(name string) ([]byte, error) {
	v, ok := m[name]
	if !ok {
		return nil, errNotFound
	}
	return v, nil
}

func (m memKeys) Set(name string, v []byte) error {
	m[name] = v
	return nil
}

func TestStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "vault.coffer")
	keys := memKeys{}
	s := NewStore(path, keys, errNotFound)

	d, err := s.Load()
	if err != nil || len(d.Apps) != 0 {
		t.Fatalf("fresh load: %v, %v", d, err)
	}
	d.Apps = append(d.Apps, &App{ID: "a", Name: "Acme", Items: []*Item{{ID: "i", Kind: KindSecret, Password: "hunter2"}}})
	if err := s.Save(d); err != nil {
		t.Fatal(err)
	}

	raw, _ := os.ReadFile(path)
	if bytes.Contains(raw, []byte("hunter2")) || bytes.Contains(raw, []byte("Acme")) {
		t.Fatal("vault file holds plain text")
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm()&0o077 != 0 {
		t.Fatalf("vault file mode %v", fi.Mode())
	}

	got, err := NewStore(path, keys, errNotFound).Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.Apps[0].Items[0].Password != "hunter2" {
		t.Fatalf("got %+v", got.Apps[0].Items[0])
	}
}

func TestStoreKeepsFileWhenKeyIsGone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vault.coffer")
	s := NewStore(path, memKeys{}, errNotFound)
	if _, err := s.Load(); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(&Data{Version: 1}); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(path)

	other := NewStore(path, memKeys{}, errNotFound)
	if _, err := other.Load(); !errors.Is(err, ErrKeyMissing) {
		t.Fatalf("err = %v", err)
	}
	if err := other.Save(&Data{}); !errors.Is(err, ErrKeyMissing) {
		t.Fatalf("save err = %v", err)
	}
	after, _ := os.ReadFile(path)
	if !bytes.Equal(before, after) {
		t.Fatal("vault file changed")
	}
}

func TestStoreRejectsWrongKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vault.coffer")
	keys := memKeys{}
	s := NewStore(path, keys, errNotFound)
	s.Load()
	s.Save(&Data{Version: 1})
	s.Lock()
	keys[keyName] = bytes.Repeat([]byte{1}, 32)
	if _, err := s.Load(); err == nil {
		t.Fatal("loaded with the wrong key")
	}
}

func TestStoreLockForgetsKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vault.coffer")
	keys := memKeys{}
	s := NewStore(path, keys, errNotFound)
	s.Load()
	s.Save(&Data{Version: 1})
	s.Lock()
	delete(keys, keyName)
	if _, err := s.Load(); !errors.Is(err, ErrKeyMissing) {
		t.Fatalf("err = %v", err)
	}
}

func TestStoreKeepsBackupOfPreviousVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vault.coffer")
	keys := memKeys{}
	s := NewStore(path, keys, errNotFound)
	d, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Save(d); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(s.BackupPath()); !os.IsNotExist(err) {
		t.Fatalf("first save made a backup: %v", err)
	}
	first, _ := os.ReadFile(path)
	d.Apps = append(d.Apps, &App{ID: "a", Name: "Acme"})
	if err := s.Save(d); err != nil {
		t.Fatal(err)
	}
	bak, err := os.ReadFile(s.BackupPath())
	if err != nil || !bytes.Equal(bak, first) {
		t.Fatalf("backup is not the previous file: %v", err)
	}
	info, _ := os.Stat(s.BackupPath())
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("backup mode %v", info.Mode().Perm())
	}
	old := NewStore(s.BackupPath(), keys, errNotFound)
	od, err := old.Load()
	if err != nil || len(od.Apps) != 0 {
		t.Fatalf("backup load: %v, %v", od, err)
	}
}

func TestUsualTeamID(t *testing.T) {
	now := time.Now()
	d := &Data{}
	if got := d.UsualTeamID(); got != "" {
		t.Fatalf("empty vault: %q", got)
	}
	d.Apps = []*App{
		{TeamID: "AAA", Created: now},
		{TeamID: "BBB", Created: now.Add(time.Hour)},
		{Created: now.Add(2 * time.Hour)},
	}
	if got := d.UsualTeamID(); got != "BBB" {
		t.Fatalf("tie: %q", got)
	}
	d.Apps = append(d.Apps, &App{TeamID: "AAA", Created: now.Add(-time.Hour)})
	if got := d.UsualTeamID(); got != "AAA" {
		t.Fatalf("most used: %q", got)
	}
}
