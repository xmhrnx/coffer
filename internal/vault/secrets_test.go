package vault

import (
	"encoding/base64"
	"testing"
	"time"
)

func TestSecretsInheritAndResolve(t *testing.T) {
	t.Parallel()

	d := &Space{}
	d.Normalize()

	key := &Item{ID: "k", Kind: KindAPIKey, Data: []byte("pem"), KeyID: "AB12CD34EF"}
	d.Globals.Items = []*Item{key}
	d.Globals.Secrets = []*CISecret{
		{ID: "g1", Name: "APPLE_TEAM_ID", Source: SourceTeamID},
		{ID: "g2", Name: "ASC_KEY", Source: SourceBase64, ItemID: "k"},
		{ID: "g3", Name: "SHARED", Source: SourceText, Value: "global"},
	}
	cert := &Item{ID: "c", Kind: KindP12, Data: []byte("p12"), Password: "pw", Detail: "Apple Distribution"}
	a := &App{
		ID: "a", TeamID: "TEAM1", Items: []*Item{cert},
		Secrets: []*CISecret{{ID: "s1", Name: "SHARED", Source: SourcePassword, ItemID: "c"}},
	}
	d.Apps = []*App{a}

	vals, missing := d.ResolveAll(a)
	if len(missing) != 0 {
		t.Fatalf("missing %v", missing)
	}

	want := map[string]string{"APPLE_TEAM_ID": "TEAM1", "ASC_KEY": base64.StdEncoding.EncodeToString([]byte("pem")), "SHARED": "pw"}
	for k, v := range want {
		if vals[k] != v {
			t.Errorf("%s = %q, want %q", k, vals[k], v)
		}
	}

	eff := d.EffectiveSecrets(a)
	if last := eff[len(eff)-1]; !last.Overridden || last.Name != "SHARED" {
		t.Fatalf("overridden global not last: %+v", last)
	}

	a.RemoveItem("c")

	if _, missing := d.ResolveAll(a); len(missing) != 1 {
		t.Fatalf("missing %v", missing)
	}
}

func TestAddStandardSecrets(t *testing.T) {
	t.Parallel()

	d := &Space{}
	d.Normalize()

	a := &App{
		ID: "a", TeamID: "T", BundleID: "com.x",
		Items: []*Item{{ID: "c", Kind: KindP12, Password: "pw", Data: []byte{1}}, {ID: "p", Kind: KindProfile, Data: []byte{2}}},
	}

	d.Apps = []*App{a}
	if n := d.AddStandardSecrets(a); n != 6 {
		t.Fatalf("added %d: %+v", n, a.Secrets)
	}

	if n := d.AddStandardSecrets(a); n != 0 {
		t.Fatalf("added %d again", n)
	}

	vals, missing := d.ResolveAll(a)
	if len(missing) != 0 || vals["P12_PASSWORD"] != "pw" || len(vals["KEYCHAIN_PASSWORD"]) < 20 {
		t.Fatalf("vals %v missing %v", vals, missing)
	}
}

func TestSecretNames(t *testing.T) {
	t.Parallel()

	if got := CleanSecretName(" p12-password.dev "); got != "P12_PASSWORD_DEV" {
		t.Fatal(got)
	}

	for _, bad := range []string{"", "1ABC", "GITHUB_TOKEN", "A B"} {
		if ValidateSecretName(bad) == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestGlobalProfileSecretReadsEachAppsProfile(t *testing.T) {
	t.Parallel()

	now := time.Now()
	d := &Space{}
	d.Normalize()

	if n := d.AddStandardSecrets(d.Globals); n == 0 {
		t.Fatal("no standard globals")
	}

	var src Source

	for _, s := range d.Globals.Secrets {
		if s.Name == "BUILD_PROVISION_PROFILE_BASE64" {
			src = s.Source
		}
	}

	if src != SourceProfile {
		t.Fatalf("global profile secret source %q", src)
	}

	day := 24 * time.Hour
	a := &App{ID: "a", BundleID: "com.x", Items: []*Item{
		{ID: "dev", Kind: KindProfile, Data: []byte("dev"), Detail: "Development · com.x", Expires: now.Add(day)},
		{ID: "old", Kind: KindProfile, Data: []byte("old"), Detail: "App Store · com.x", Expires: now.Add(-day)},
		{ID: "other", Kind: KindProfile, Data: []byte("other"), Detail: "App Store · com.y", Expires: now.Add(day)},
		{ID: "adhoc", Kind: KindProfile, Data: []byte("adhoc"), Detail: "Ad Hoc · com.x", Expires: now.Add(day)},
	}}
	b := &App{ID: "b"}
	d.Apps = []*App{a, b}

	vals, _ := d.ResolveAll(a)
	if got := vals["BUILD_PROVISION_PROFILE_BASE64"]; got != base64.StdEncoding.EncodeToString([]byte("adhoc")) {
		t.Fatalf("picked %q", got)
	}

	if _, missing := d.ResolveAll(b); len(missing) == 0 {
		t.Fatal("app without a profile resolved one")
	}
}

func TestIssues(t *testing.T) {
	t.Parallel()

	now := time.Now()
	d := &Space{}
	d.Normalize()

	d.Globals.Secrets = []*CISecret{
		{ID: "g1", Name: "APPLE_TEAM_ID", Source: SourceTeamID},
		{ID: "g2", Name: "BUILD_PROVISION_PROFILE_BASE64", Source: SourceProfile},
		{ID: "g3", Name: "GONE", Source: SourceBase64, ItemID: "deleted"},
	}
	if got := d.Issues(d.Globals, now); len(got) != 1 || got[0] != "GONE: its item was deleted" {
		t.Fatalf("globals: %q", got)
	}

	a := &App{
		ID: "a", TeamID: "T", Items: []*Item{{ID: "old", Kind: KindProfile, Data: []byte("p"), Expires: now.Add(-time.Hour)}},
		Secrets: []*CISecret{{ID: "s", Name: "GONE", Source: SourceText, Value: "v"}},
	}

	d.Apps = []*App{a}
	if got := d.Issues(a, now); len(got) != 1 || got[0] != "1 expired item" {
		t.Fatalf("app: %q", got)
	}

	a.TeamID = ""
	if got := d.Issues(a, now); len(got) != 2 {
		t.Fatalf("app without team: %q", got)
	}
}

func TestAppLeavesOutGlobals(t *testing.T) {
	t.Parallel()

	d := &Space{}
	d.Normalize()

	a := &App{ID: "a", TeamID: "TA"}
	d.Apps = []*App{a}

	d.Globals.Secrets = []*CISecret{
		{ID: "team", Name: "APPLE_TEAM_ID", Source: SourceTeamID},
		{ID: "gone", Name: "BROKEN", Source: SourceBase64, ItemID: "deleted"},
	}
	if got := d.Issues(a, time.Now()); len(got) != 1 {
		t.Fatalf("issues before: %q", got)
	}

	a.SetSkipsGlobal("gone", true)
	a.SetSkipsGlobal("gone", true)

	if len(a.SkipGlobals) != 1 {
		t.Fatalf("skip list %v", a.SkipGlobals)
	}

	vals, missing := d.ResolveAll(a)
	if len(vals) != 1 || len(missing) != 0 || len(d.Issues(a, time.Now())) != 0 {
		t.Fatalf("vals %v missing %v", vals, missing)
	}

	eff := d.EffectiveSecrets(a)
	if last := eff[len(eff)-1]; !last.Skipped || last.Name != "BROKEN" {
		t.Fatalf("skipped not last: %+v", last)
	}

	a.SetSkipsGlobal("gone", false)

	if a.SkipsGlobal("gone") {
		t.Fatal("still skipped")
	}
}
