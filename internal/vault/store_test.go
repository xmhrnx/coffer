package vault

import (
	"bytes"
	"encoding/json"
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
	t.Parallel()

	path := filepath.Join(t.TempDir(), "sub", "vault.coffer")
	keys := memKeys{}
	s := NewStore(path, keys, errNotFound)

	d, err := s.Load()
	if err != nil || len(d.Spaces) != 1 || len(d.CurrentSpace().Apps) != 0 {
		t.Fatalf("fresh load: %v, %v", d, err)
	}

	sp := d.CurrentSpace()
	sp.Apps = append(sp.Apps, &App{ID: "a", Name: "Acme", Items: []*Item{{ID: "i", Kind: KindSecret, Password: "hunter2"}}})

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

	if it := got.CurrentSpace().Apps[0].Items[0]; it.Password != "hunter2" {
		t.Fatalf("got %+v", it)
	}
}

func TestStoreKeepsFileWhenKeyIsGone(t *testing.T) {
	t.Parallel()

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
	t.Parallel()

	path := filepath.Join(t.TempDir(), "vault.coffer")
	keys := memKeys{}
	s := NewStore(path, keys, errNotFound)
	mustCreate(t, s)

	keys[keyName] = bytes.Repeat([]byte{1}, 32)

	if _, err := s.Load(); err == nil {
		t.Fatal("loaded with the wrong key")
	}
}

func TestStoreLockForgetsKey(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "vault.coffer")
	keys := memKeys{}
	s := NewStore(path, keys, errNotFound)
	mustCreate(t, s)
	delete(keys, keyName)

	if _, err := s.Load(); !errors.Is(err, ErrKeyMissing) {
		t.Fatalf("err = %v", err)
	}
}

func TestStoreKeepsBackupOfPreviousVersion(t *testing.T) {
	t.Parallel()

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

	d.Spaces[0].Apps = append(d.Spaces[0].Apps, &App{ID: "a", Name: "Acme"})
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
	if err != nil || len(od.Spaces[0].Apps) != 0 {
		t.Fatalf("backup load: %v, %v", od, err)
	}
}

func TestUsualTeamID(t *testing.T) {
	t.Parallel()

	now := time.Now()

	d := &Space{}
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

func TestOldVaultBecomesOneProfile(t *testing.T) {
	t.Parallel()

	var d Data

	old := `{"version":1,"apps":[{"id":"a","name":"Acme"}],"globals":{"id":"globals","name":"Globals","secrets":[{"id":"s","name":"X","source":"text","value":"v"}]},"accounts":{"githubToken":"tok"}}`
	if err := json.Unmarshal([]byte(old), &d); err != nil {
		t.Fatal(err)
	}

	d.Normalize()

	if len(d.Spaces) != 1 || d.Version != DataVersion {
		t.Fatalf("spaces %d version %d", len(d.Spaces), d.Version)
	}

	sp := d.CurrentSpace()
	if sp.Name == "" || len(sp.Apps) != 1 || len(sp.Globals.Secrets) != 1 || sp.Accounts.GitHubToken != "tok" {
		t.Fatalf("migrated %+v", sp)
	}

	b, _ := json.Marshal(&d)

	var top map[string]json.RawMessage
	if err := json.Unmarshal(b, &top); err != nil {
		t.Fatal(err)
	}

	if _, old := top["apps"]; old || top["profiles"] == nil {
		t.Fatalf("still old layout: %s", b)
	}

	var again Data
	if err := json.Unmarshal(b, &again); err != nil {
		t.Fatal(err)
	}

	again.Normalize()

	if len(again.Spaces) != 1 || again.Spaces[0].ID != sp.ID {
		t.Fatalf("second load: %+v", again.Spaces)
	}
}

func TestRemoveSpaceKeepsOne(t *testing.T) {
	t.Parallel()

	d := &Data{}
	d.Normalize()

	if d.RemoveSpace(d.Spaces[0].ID) {
		t.Fatal("removed the last profile")
	}

	work := NewSpace("Work", 1)
	d.Spaces = append(d.Spaces, work)

	d.Current = work.ID
	if !d.RemoveSpace(work.ID) || d.CurrentSpace() != d.Spaces[0] {
		t.Fatal("remove current")
	}
}

// mustCreate makes a vault file holding an empty vault, then locks s.
func mustCreate(t *testing.T, s *Store) {
	t.Helper()

	if _, err := s.Load(); err != nil {
		t.Fatal(err)
	}

	if err := s.Save(&Data{Version: 1}); err != nil {
		t.Fatal(err)
	}

	s.Lock()
}

func TestStoreUnlocksAgainAfterLock(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "vault.coffer")
	keys := memKeys{}
	s := NewStore(path, keys, errNotFound)
	mustCreate(t, s)

	if _, err := s.Load(); err != nil {
		t.Fatalf("load after lock: %v", err)
	}
}

func TestStoreReadsBackupWhenVaultGoesMissing(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "vault.coffer")
	keys := memKeys{}
	s := NewStore(path, keys, errNotFound)

	d, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}

	d.CurrentSpace().Apps = []*App{{ID: "a", Name: "Driftwood"}}
	if err := s.Save(d); err != nil {
		t.Fatal(err)
	}

	if err := s.Save(d); err != nil { // the second save backs up the first
		t.Fatal(err)
	}

	s.Lock()

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	got, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}

	if apps := got.CurrentSpace().Apps; len(apps) != 1 || apps[0].Name != "Driftwood" {
		t.Fatalf("apps = %+v, want the backup's", apps)
	}
}

func TestStoreKeepsKeyMissingWhenOnlyBackupExists(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "vault.coffer")
	keys := memKeys{}
	s := NewStore(path, keys, errNotFound)
	mustCreate(t, s)
	mustCreate(t, s)

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	delete(keys, keyName)

	if _, err := s.Load(); !errors.Is(err, ErrKeyMissing) {
		t.Fatalf("err = %v, want ErrKeyMissing", err)
	}

	if _, ok := keys[keyName]; ok {
		t.Fatal("made a new key while a backup needs the old one")
	}
}

func TestStoreReportsDamagedKey(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "vault.coffer")
	keys := memKeys{}
	s := NewStore(path, keys, errNotFound)
	mustCreate(t, s)

	keys[keyName] = []byte("short")

	if _, err := s.Load(); !errors.Is(err, ErrKeyCorrupt) {
		t.Fatalf("err = %v, want ErrKeyCorrupt", err)
	}
}

func TestNormalizeDropsNullEntries(t *testing.T) {
	t.Parallel()

	var d Data
	if err := json.Unmarshal([]byte(`{"version":2,"profiles":[null,{"id":"p","apps":[null,{"id":"a","items":[null],"secrets":[null]}]}]}`), &d); err != nil {
		t.Fatal(err)
	}

	d.Normalize()

	if len(d.Spaces) != 1 || len(d.Spaces[0].Apps) != 1 {
		t.Fatalf("spaces = %+v", d.Spaces)
	}

	if a := d.Spaces[0].Apps[0]; len(a.Items) != 0 || len(a.Secrets) != 0 {
		t.Fatalf("app = %+v", a)
	}
}
