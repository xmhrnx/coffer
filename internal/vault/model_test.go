package vault

import (
	"encoding/json"
	"testing"
	"time"
)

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
