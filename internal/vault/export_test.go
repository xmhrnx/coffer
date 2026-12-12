package vault

import (
	"bytes"
	"errors"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	exportLogN = 10 // keep scrypt fast; tests only read it after this

	os.Exit(m.Run())
}

func TestExportRoundTrip(t *testing.T) {
	t.Parallel()

	sp := NewSpace("Work", 2)
	sp.Apps = []*App{{ID: "a", Name: "Acme", Items: []*Item{{ID: "i", Kind: KindP12, Data: []byte("p12"), Password: "hunter2"}}}}
	sp.Globals.Secrets = []*CISecret{{ID: "s", Name: "APPLE_TEAM_ID", Source: SourceTeamID}}
	sp.Accounts.GitHubToken = "ghp_x"

	plain, err := EncodeExport([]*Space{sp})
	if err != nil {
		t.Fatal(err)
	}

	file, err := SealExport(plain, "correct horse")
	if err != nil {
		t.Fatal(err)
	}

	for _, s := range []string{"hunter2", "Acme", "ghp_x", "APPLE_TEAM_ID"} {
		if bytes.Contains(file, []byte(s)) {
			t.Fatalf("export holds %q in plain text", s)
		}
	}

	if _, err := OpenExport(file, "wrong horse"); !errors.Is(err, ErrWrongPassphrase) {
		t.Fatalf("wrong passphrase: %v", err)
	}

	if _, err := OpenExport([]byte("hello"), "x"); !errors.Is(err, ErrNotExport) {
		t.Fatalf("not an export: %v", err)
	}

	tampered := bytes.Clone(file)

	tampered[len(exportMagic)+3] ^= 1
	if _, err := OpenExport(tampered, "correct horse"); !errors.Is(err, ErrWrongPassphrase) {
		t.Fatalf("tampered salt: %v", err)
	}

	got, err := OpenExport(file, "correct horse")
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got[0].ID != sp.ID || got[0].Apps[0].Items[0].Password != "hunter2" ||
		got[0].Accounts.GitHubToken != "ghp_x" || len(got[0].Globals.Secrets) != 1 {
		t.Fatalf("got %+v", got[0])
	}

	if _, err := SealExport(plain, "short"); err == nil {
		t.Fatal("took a short passphrase")
	}
}

func TestImportIntoFreshVaultReplacesEmptyProfile(t *testing.T) {
	t.Parallel()

	d := &Data{}
	d.Normalize()

	a, b := NewSpace("Personal", 0), NewSpace("Client", 1)
	a.Apps = []*App{{ID: "x", Name: "X"}}
	d.Import([]*Space{a, b})

	if len(d.Spaces) != 2 || d.Spaces[0] != a || d.CurrentSpace() != a {
		t.Fatalf("spaces %+v", d.Spaces)
	}
}

func TestImportReplacesSameProfileAndAddsOthers(t *testing.T) {
	t.Parallel()

	d := &Data{}
	d.Normalize()
	mine := d.Spaces[0]
	mine.Apps = []*App{{ID: "keep", Name: "Keep"}}
	work := NewSpace("Work", 1)
	d.Spaces = append(d.Spaces, work)

	newer := &Space{ID: work.ID, Name: "Work", Apps: []*App{{ID: "n", Name: "New"}}}
	other := NewSpace("Other", 2)
	d.Import([]*Space{newer, other})

	if len(d.Spaces) != 3 || d.Spaces[0] != mine || d.Spaces[1] != newer || d.Spaces[2] != other {
		t.Fatalf("spaces %+v", d.Spaces)
	}

	if d.Replaces(newer) != newer || d.Current != newer.ID || newer.Globals == nil {
		t.Fatal("import state")
	}
}

func TestOpenExportRefusesCostlyFiles(t *testing.T) {
	t.Parallel()

	file, err := SealExport([]byte(`{"version":2,"profiles":[{"id":"p"}]}`), "long enough")
	if err != nil {
		t.Fatal(err)
	}

	file[len(exportMagic)] = maxExportLogN + 4 // would need 4 GiB before checking the passphrase
	if _, err := OpenExport(file, "long enough"); !errors.Is(err, ErrNotExport) {
		t.Fatalf("err = %v, want ErrNotExport", err)
	}
}

func TestOpenExportDropsNullProfiles(t *testing.T) {
	t.Parallel()

	for plain, wantErr := range map[string]bool{
		`{"version":2,"profiles":[null,{"id":"p","apps":[null]}]}`: false,
		`{"version":2,"profiles":[null]}`:                          true,
		`{"version":99,"profiles":[{"id":"p"}]}`:                   true,
	} {
		file, err := SealExport([]byte(plain), "long enough")
		if err != nil {
			t.Fatal(err)
		}

		spaces, err := OpenExport(file, "long enough")
		if (err != nil) != wantErr {
			t.Fatalf("%s: err = %v", plain, err)
		}

		if err == nil && (len(spaces) != 1 || len(spaces[0].Apps) != 0) {
			t.Fatalf("%s: spaces = %+v", plain, spaces)
		}
	}
}

func TestOpenExportRejectsDamage(t *testing.T) {
	t.Parallel()

	file, err := SealExport([]byte(`{"version":2,"profiles":[{"id":"p"}]}`), "long enough")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := OpenExport(file[:len(file)-1], "long enough"); !errors.Is(err, ErrWrongPassphrase) {
		t.Fatalf("truncated: err = %v", err)
	}

	if _, err := OpenExport(append([]byte("X"), file[1:]...), "long enough"); !errors.Is(err, ErrNotExport) {
		t.Fatalf("bad magic: err = %v", err)
	}
}

func TestExportMinimumPassphraseCharacters(t *testing.T) {
	t.Parallel()

	if _, err := SealExport([]byte("sample"), "éééé"); err == nil {
		t.Fatal("accepted four characters as an eight-character passphrase")
	}
	if _, err := SealExport([]byte("sample"), "éééééééé"); err != nil {
		t.Fatalf("rejected eight characters: %v", err)
	}
}

func TestExportRejectsRepeatedProfileIDs(t *testing.T) {
	t.Parallel()

	plain := []byte(`{"version":2,"profiles":[{"id":"p","name":"First"},{"id":"p","name":"Second"}]}`)
	file, err := SealExport(plain, "long enough")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := OpenExport(file, "long enough"); err == nil {
		t.Fatal("accepted two profiles that would overwrite one another on import")
	}
}
