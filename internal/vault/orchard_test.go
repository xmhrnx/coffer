package vault

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"testing"
)

func TestOrchardGrantReturnsOnlyCurrentApprovedMappings(t *testing.T) {
	t.Parallel()
	const token = "test fixture token"
	const repo = "github.com/example/app"
	profile := &CISecret{ID: "profile", Name: "BUILD_PROFILE", Source: SourceProfile}
	pw := &CISecret{ID: "password", Name: "KEYSTORE_PASSWORD", Source: SourceText, Value: "fixture"}
	key := &CISecret{ID: "key", Name: "UNAPPROVED_KEY", Source: SourceText, Value: "never shared"}
	a := &App{ID: "app", Secrets: []*CISecret{pw, key}, Items: []*Item{{ID: "mac", Kind: KindProfile, Data: []byte("mac")}, {ID: "ios", Kind: KindProfile, Data: []byte("ios")}}}
	sp := &Space{ID: "space", Apps: []*App{a}, Globals: &App{ID: GlobalsID, Secrets: []*CISecret{profile}}}
	grant := OrchardGrant{SpaceID: sp.ID, AppID: a.ID, Digest: sha256.Sum256([]byte(token)), Allowed: map[string]string{
		profile.Name: profile.ID, pw.Name: pw.ID,
	}}
	data := &Data{Spaces: []*Space{sp}, Orchard: &OrchardSettings{Grants: map[string]OrchardGrant{repo: grant}}}

	if result, err := data.OrchardValues(repo, token, []string{pw.Name, profile.Name}); !errors.Is(err, ErrOrchardUnavailable) || len(result.Values) != 0 {
		t.Fatalf("unconfirmed profile did not fail the whole request: %v", err)
	}
	a.SetSecretProfile(profile.ID, "ios")
	values, err := data.OrchardValues(repo, token, []string{pw.Name, profile.Name})
	if err != nil || values.Values[profile.Name] != base64.StdEncoding.EncodeToString([]byte("ios")) || values.Values[pw.Name] != pw.Value {
		t.Fatalf("did not resolve the requested signing values: %v", err)
	}
	if _, err := data.OrchardValues(repo, token, []string{key.Name}); !errors.Is(err, ErrOrchardDenied) {
		t.Fatal("an unapproved mapping was available")
	}
	a.Secrets = append(a.Secrets, &CISecret{ID: "replacement", Name: profile.Name, Source: SourceText, Value: "new"})
	if _, err := data.OrchardValues(repo, token, []string{profile.Name}); !errors.Is(err, ErrOrchardUnavailable) {
		t.Fatal("replacing a mapping inherited its approval")
	}
	data.Import([]*Space{sp})
	if _, err := data.OrchardValues(repo, token, []string{pw.Name}); !errors.Is(err, ErrOrchardDenied) {
		t.Fatal("imported space retained an old grant")
	}
}
