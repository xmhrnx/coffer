package vault

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"testing"
)

func TestOrchardFindsAppWithoutAnOrchardGrant(t *testing.T) {
	t.Parallel()
	const token = "fixture token"
	digest := sha256.Sum256([]byte(token))
	profile := &CISecret{ID: "profile", Name: "BUILD_PROFILE", Source: SourceProfile}
	a := &App{ID: "app-a", Name: "First", BundleID: "com.example.first", GitHubRepo: "Example/First", Items: []*Item{
		{ID: "mac", Kind: KindProfile, Data: []byte("mac")}, {ID: "ios", Kind: KindProfile, Data: []byte("ios")}}}
	b := &App{ID: "app-b", Name: "Second", BundleID: "com.example.second", GitLabProject: "group/sub/Second", Items: []*Item{
		{ID: "key", Kind: KindFile, Data: []byte("keystore"), Password: "fixture password"}}}
	c := &App{ID: "app-c", Name: "Unlinked", BundleID: "com.example.unlinked"}
	sp := &Space{ID: "space", Apps: []*App{a, b, c}, Accounts: Accounts{GitLabURL: "https://code.example.com:8443", GitLabToken: "account token"},
		Globals: &App{ID: GlobalsID, Secrets: []*CISecret{profile}}}
	data := &Data{Spaces: []*Space{sp}, Orchard: &OrchardSettings{Digest: &digest}}

	for _, tc := range []struct {
		p    OrchardProject
		name string
	}{
		{OrchardProject{Repository: "github.com/example/first"}, "First"},
		{OrchardProject{Repository: "code.example.com:8443/group/sub/Second"}, "Second"},
		{OrchardProject{Repository: "github.com/example/unknown", BundleID: "com.example.unlinked"}, "Unlinked"},
	} {
		got, err := data.LookupOrchard(token, tc.p)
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
		if _, err := data.LookupOrchard(token, p); !errors.Is(err, ErrOrchardNotFound) {
			t.Fatalf("lookup unexpectedly matched %+v: %v", p, err)
		}
	}

	apple := OrchardProject{Repository: "github.com/example/first"}
	if _, err := data.OrchardValues(token, apple, []string{profile.Name}, nil); !errors.Is(err, ErrOrchardUnavailable) {
		t.Fatal("automatically chose an unconfirmed profile")
	}
	a.SetSecretProfile(profile.ID, "ios")
	v, err := data.OrchardValues(token, apple, []string{profile.Name}, nil)
	if err != nil || v.Values[profile.Name] != base64.StdEncoding.EncodeToString([]byte("ios")) {
		t.Fatal("did not use the explicitly configured profile")
	}
	if _, err := data.OrchardValues(token, apple, nil, []string{"key"}); !errors.Is(err, ErrOrchardUnavailable) {
		t.Fatal("could read another app's keystore")
	}
	other := OrchardProject{Repository: "code.example.com:8443/group/sub/Second"}
	v, err = data.OrchardValues(token, other, nil, []string{"key"})
	if err != nil || string(v.Assets["key"].Data) != "keystore" || v.Assets["key"].Password != "fixture password" {
		t.Fatal("could not read a keystore without defining a CI secret")
	}
	if _, err := data.LookupOrchard("wrong token", apple); !errors.Is(err, ErrOrchardDenied) {
		t.Fatal("unpaired client could look up an app")
	}

	// A shared repo may contain two apps, but Coffer will not guess.
	data.Spaces = append(data.Spaces, &Space{ID: "other", Apps: []*App{{ID: "dup", GitHubRepo: a.GitHubRepo, BundleID: "com.example.dup"}}})
	if _, err := data.LookupOrchard(token, apple); !errors.Is(err, ErrOrchardAmbiguous) {
		t.Fatal("duplicate repository was resolved without disambiguation")
	}
	apple.BundleID = a.BundleID
	if got, err := data.LookupOrchard(token, apple); err != nil || got.App != a.Name {
		t.Fatal("bundle ID did not disambiguate a shared repository")
	}
}

func TestLegacyOrchardGrantIsNotUpgraded(t *testing.T) {
	t.Parallel()
	var s OrchardSettings
	if err := json.Unmarshal([]byte(`{"grants":{"github.com/example/app":{"spaceId":"s","appId":"a","tokenDigest":[1]}}}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.Paired() || s.Authorized("old token") {
		t.Fatal("a legacy per-app grant became a vault-wide pairing")
	}
}
