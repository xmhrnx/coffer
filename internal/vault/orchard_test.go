package vault

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestOrchardFindsAppWithoutAnOrchardGrant(t *testing.T) {
	t.Parallel()
	profile := &CISecret{ID: "profile", Name: "BUILD_PROFILE", Source: SourceProfile}
	a := &App{ID: "app-a", Name: "First", BundleID: "com.example.first", GitHubRepo: "Example/First", Items: []*Item{
		{ID: "mac", Kind: KindProfile, Data: []byte("mac")}, {ID: "ios", Kind: KindProfile, Data: []byte("ios")}}}
	b := &App{ID: "app-b", Name: "Second", BundleID: "com.example.second", GitLabProject: "group/sub/Second", Items: []*Item{
		{ID: "key", Kind: KindFile, Data: []byte("keystore"), Password: "fixture password"}}}
	c := &App{ID: "app-c", Name: "Unlinked", BundleID: "com.example.unlinked"}
	sp := &Space{ID: "space", Apps: []*App{a, b, c}, Accounts: Accounts{GitLabURL: "https://code.example.com:8443", GitLabToken: "account token"},
		Globals: &App{ID: GlobalsID, Secrets: []*CISecret{profile}}}
	data := &Data{Spaces: []*Space{sp}}

	for _, tc := range []struct {
		p    OrchardProject
		name string
	}{
		{OrchardProject{Repository: "github.com/example/first"}, "First"},
		{OrchardProject{Repository: "code.example.com:8443/group/sub/Second"}, "Second"},
		{OrchardProject{Repository: "github.com/example/unknown", BundleID: "com.example.unlinked"}, "Unlinked"},
	} {
		got, err := data.LookupOrchard(tc.p)
		if err != nil || got.App != tc.name {
			t.Fatalf("LookupOrchard(%+v) got %q, %v", tc.p, got.App, err)
		}
	}
	for _, p := range []OrchardProject{
		{Repository: "github.com/example/wrong", BundleID: a.BundleID},
		{Repository: "github.com/example/first", BundleID: c.BundleID},
		{BundleID: a.BundleID},
		{Repository: "code.example.com/group/sub/Second"},
	} {
		if _, err := data.LookupOrchard(p); !errors.Is(err, ErrOrchardNotFound) {
			t.Fatalf("lookup unexpectedly matched %+v: %v", p, err)
		}
	}

	apple := OrchardProject{Repository: "github.com/example/first"}
	if _, err := data.OrchardValues(apple, []string{profile.Name}, nil); !errors.Is(err, ErrOrchardUnavailable) {
		t.Fatal("automatically chose an unconfirmed profile")
	}
	a.SetSecretProfile(profile.ID, "ios")
	v, err := data.OrchardValues(apple, []string{profile.Name}, nil)
	if err != nil || v.Values[profile.Name] != base64.StdEncoding.EncodeToString([]byte("ios")) {
		t.Fatal("did not use the explicitly configured profile")
	}
	if _, err := data.OrchardValues(apple, nil, []string{"key"}); !errors.Is(err, ErrOrchardUnavailable) {
		t.Fatal("could read another app's keystore")
	}
	other := OrchardProject{Repository: "code.example.com:8443/group/sub/Second"}
	v, err = data.OrchardValues(other, nil, []string{"key"})
	if err != nil || string(v.Assets["key"].Data) != "keystore" || v.Assets["key"].Password != "fixture password" {
		t.Fatal("could not read a keystore without defining a CI secret")
	}
	data.OrchardDisabled = true
	if _, err := data.LookupOrchard(apple); !errors.Is(err, ErrOrchardDenied) {
		t.Fatal("disabled connection could look up an app")
	}

	data.OrchardDisabled = false
	// A shared repo may contain two apps, but Coffer will not guess.
	data.Spaces = append(data.Spaces, &Space{ID: "other", Apps: []*App{{ID: "dup", GitHubRepo: a.GitHubRepo, BundleID: "com.example.dup"}}})
	if _, err := data.LookupOrchard(apple); !errors.Is(err, ErrOrchardAmbiguous) {
		t.Fatal("duplicate repository was resolved without disambiguation")
	}
	apple.BundleID = a.BundleID
	if got, err := data.LookupOrchard(apple); err != nil || got.App != a.Name {
		t.Fatal("bundle ID did not disambiguate a shared repository")
	}
}

func TestObsoleteOrchardCredentialsAreDiscarded(t *testing.T) {
	var d Data
	if err := json.Unmarshal([]byte(`{"orchard":{"privateKey":"secret","pairingDigest":[1],"allowWrites":true}}`), &d); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(d)
	if err != nil || strings.Contains(string(raw), "orchard") {
		t.Fatalf("legacy connection was retained: %v", err)
	}
}
