package ui

import (
	"coffer/internal/vault"
	"testing"
)

func TestProfileDialogDoesNotConfirmUntilSaved(t *testing.T) {
	app := &vault.App{ID: "app", Items: []*vault.Item{{ID: "first", Kind: vault.KindProfile, Data: []byte("first")}}}
	secret := &vault.CISecret{ID: "global", Name: "PROFILE", Source: vault.SourceProfile}
	r := &Root{store: &profileTestVault{}}
	dialog := newProfileDialog(r)
	dialog.open(app, secret)
	if dialog.picker.selected != 0 || app.SecretProfiles[secret.ID] != "" {
		t.Fatal("the only option should be suggested but not confirmed")
	}
	dialog.close()
	app.Items = append(app.Items, &vault.Item{ID: "second", Kind: vault.KindProfile, Data: []byte("second")})
	dialog.open(app, secret)
	if dialog.picker.selected != -1 {
		t.Fatal("multiple profiles should require a selection")
	}
	dialog.picker.pick(1)
	dialog.commit()
	if app.SecretProfiles[secret.ID] != "second" {
		t.Fatal("Save did not confirm the selected profile")
	}
	dialog.open(app, secret)
	if dialog.picker.selected != 1 {
		t.Fatal("editing did not show the confirmed profile")
	}
}

func TestGlobalPushBlockedWhileAnyTargetNeedsProfileConfirmation(t *testing.T) {
	profile := &vault.CISecret{ID: "profile", Name: "PROFILE", Source: vault.SourceProfile}
	shared := &vault.CISecret{ID: "shared", Name: "SHARED", Source: vault.SourceText, Value: "value"}
	newApp := func(id string) *vault.App {
		return &vault.App{ID: id, Name: id, GitHubRepo: "owner/" + id,
			Items: []*vault.Item{{ID: id, Kind: vault.KindProfile, Data: []byte(id)}}}
	}
	a, b := newApp("a"), newApp("b")
	a.SetSecretProfile(profile.ID, "a")
	globals := &vault.App{ID: vault.GlobalsID, Secrets: []*vault.CISecret{profile, shared}}
	r := &Root{data: &vault.Space{Globals: globals, Apps: []*vault.App{a, b}, Accounts: vault.Accounts{GitHubToken: "test"}}}

	if targets, _, blocked := r.secretTargets(globals, shared); len(targets) != 0 || len(blocked) != 1 {
		t.Fatalf("global push should not partially push: %d targets, %v blocked", len(targets), blocked)
	}
	if targets, _, blocked := r.secretTargets(b, profile); len(targets) != 0 || len(blocked) != 1 {
		t.Fatalf("single push should be blocked: %d targets, %v blocked", len(targets), blocked)
	}
	b.SetSecretProfile(profile.ID, "b")
	targets, _, blocked := r.secretTargets(globals, profile)
	if len(targets) != 2 || len(blocked) != 0 || targets[0].value == targets[1].value {
		t.Fatal("both apps should push their own confirmed profile")
	}
}

type profileTestVault struct{}

func (*profileTestVault) Load() (*vault.Data, error) { return nil, nil }
func (*profileTestVault) Save(*vault.Data) error     { return nil }
func (*profileTestVault) Lock()                      {}

func TestEditingInheritedValueOnlyChangesOneApp(t *testing.T) {
	shared := &vault.CISecret{ID: "global", Name: "BUILD_VALUE", Source: vault.SourceText, Value: "shared"}
	globals := &vault.App{ID: vault.GlobalsID, Secrets: []*vault.CISecret{shared}}
	a, b := &vault.App{ID: "a", Name: "a"}, &vault.App{ID: "b"}
	sp := &vault.Space{Globals: globals, Apps: []*vault.App{a, b}}
	r := &Root{data: sp, store: &profileTestVault{}}
	dialog := newSecretDialog(r)
	dialog.openOverride(a, shared)
	dialog.value.SetText("local")
	dialog.commit()

	one, _ := sp.ResolveAll(a)
	two, _ := sp.ResolveAll(b)
	if one[shared.Name] != "local" || two[shared.Name] != "shared" || shared.Value != "shared" {
		t.Fatal("the override did not stay local to the app")
	}
}
