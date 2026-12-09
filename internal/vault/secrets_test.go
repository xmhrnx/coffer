package vault

import (
	"encoding/base64"
	"encoding/json"
	"errors"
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

	pending := d.PendingProfileSecrets(a)
	if len(pending) != 1 || pending[0].Name != "BUILD_PROVISION_PROFILE_BASE64" {
		t.Fatalf("standard profile mapping must start pending: %v", pending)
	}
	a.SetSecretProfile(pending[0].ID, "p")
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

func TestGlobalProfileRequiresPerAppConfirmation(t *testing.T) {
	d := &Space{}
	d.Normalize()
	d.AddStandardSecrets(d.Globals)
	var secret *CISecret
	for _, s := range d.Globals.Secrets {
		if s.Name == "BUILD_PROVISION_PROFILE_BASE64" {
			secret = s
		}
	}
	if secret == nil || secret.Source != SourceProfile {
		t.Fatalf("missing dynamic global profile: %+v", secret)
	}

	mac := &Item{ID: "mac", Kind: KindProfile, Data: []byte("mac"), Detail: "Developer ID · com.x"}
	ios := &Item{ID: "ios", Kind: KindProfile, Data: []byte("ios"), Detail: "App Store · com.x"}
	adhoc := &Item{ID: "adhoc", Kind: KindProfile, Data: []byte("adhoc"), Detail: "Ad Hoc · com.x"}
	a := &App{ID: "a", BundleID: "com.x", Items: []*Item{mac, ios, adhoc}}
	b := &App{ID: "b", Items: []*Item{{ID: "only", Kind: KindProfile, Data: []byte("only")}}}
	c := &App{ID: "c"}
	d.Apps = []*App{a, b, c}

	for _, app := range []*App{a, b} {
		if _, err := d.Resolve(app, secret); !errors.Is(err, ErrConfirmProfile) {
			t.Fatalf("app %s should need confirmation: %v", app.ID, err)
		}
	}
	if _, err := d.Resolve(c, secret); !errors.Is(err, ErrNoProfile) {
		t.Fatalf("missing profiles: %v", err)
	}
	a.SetSecretProfile(secret.ID, ios.ID)
	b.SetSecretProfile(secret.ID, "only")
	for app, data := range map[*App]string{a: "ios", b: "only"} {
		if got, err := d.Resolve(app, secret); err != nil || got != base64.StdEncoding.EncodeToString([]byte(data)) {
			t.Fatalf("did not resolve selected profile for %s: %q, %v", app.ID, got, err)
		}
	}

	bits, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	var restored App
	if err := json.Unmarshal(bits, &restored); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Resolve(&restored, secret); err != nil {
		t.Fatalf("lost chosen profile on reload: %v", err)
	}

	a.RemoveItem(ios.ID)
	if _, err := d.Resolve(a, secret); !errors.Is(err, ErrProfileRemoved) {
		t.Fatalf("deleting the chosen profile must not fall back: %v", err)
	}
	a.SetSecretProfile(secret.ID, adhoc.ID)
	if p, err := a.SecretProfile(secret.ID); err != nil || p != adhoc {
		t.Fatalf("could not change chosen profile: %v, %v", p, err)
	}

	a.SetSecretProfile(secret.ID, "")
	a.SetSkipsGlobal(secret.ID, true)
	if got := d.PendingProfileSecrets(a); len(got) != 0 {
		t.Fatalf("skipped mapping blocked a push: %v", got)
	}
	a.SetSkipsGlobal(secret.ID, false)
	a.Secrets = append(a.Secrets, &CISecret{ID: "local", Name: secret.Name, Source: SourceText, Value: "override"})
	if got := d.PendingProfileSecrets(a); len(got) != 0 {
		t.Fatalf("overridden mapping blocked a push: %v", got)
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
	if got := d.Issues(a, now); len(got) != 2 || got[0] != "1 expired item" || got[1] != "BUILD_PROVISION_PROFILE_BASE64: "+ErrConfirmProfile.Error() {
		t.Fatalf("app: %q", got)
	}

	a.TeamID = ""
	if got := d.Issues(a, now); len(got) != 3 {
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
