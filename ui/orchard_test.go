package ui

import (
	"errors"
	"testing"
	"time"

	"coffer/internal/orchard"
	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

func TestOneOrchardPairingWorksAcrossApps(t *testing.T) {
	a := &vault.App{ID: "a", GitHubRepo: "example/one", Secrets: []*vault.CISecret{{ID: "password", Name: "STORE_PASSWORD", Source: vault.SourceText, Value: "one"}}}
	b := &vault.App{ID: "b", GitHubRepo: "example/two", Secrets: []*vault.CISecret{{ID: "password", Name: "STORE_PASSWORD", Source: vault.SourceText, Value: "two"}}}
	data := &vault.Data{
		Spaces:  []*vault.Space{{ID: "s1", Apps: []*vault.App{a}}, {ID: "s2", Apps: []*vault.App{b}}},
		Orchard: &vault.OrchardSettings{},
	}
	r := &Root{all: data, store: &profileTestVault{}}
	link := orchardLink{root: r}
	makePending := func(now time.Time) string {
		code := orchard.NewToken()
		link.pending = &orchardPending{code: code, expires: now}
		return code
	}
	if _, err := link.completePair(makePending(time.Now().Add(-time.Second))); !errors.Is(err, orchard.ErrInvite) {
		t.Fatal("expired invite was accepted")
	}
	code := makePending(time.Now().Add(time.Minute))
	pair, err := link.completePair(code)
	if err != nil || pair.Token == "" {
		t.Fatalf("could not redeem valid invite: %v", err)
	}
	if _, err := link.completePair(code); !errors.Is(err, orchard.ErrInvite) {
		t.Fatal("invite was redeemable twice")
	}

	for repo, want := range map[string]string{"github.com/example/one": "one", "github.com/example/two": "two"} {
		got, err := data.OrchardValues(pair.Token, vault.OrchardProject{Repository: repo}, []string{"STORE_PASSWORD"}, nil)
		if err != nil || got.Values["STORE_PASSWORD"] != want {
			t.Fatalf("single pairing did not automatically match %s: %v", repo, err)
		}
	}

	replacement, err := link.completePair(makePending(time.Now().Add(time.Minute)))
	if err != nil {
		t.Fatal(err)
	}
	if data.Orchard.Authorized(pair.Token) {
		t.Fatal("re-pair did not invalidate the original token")
	}
	if !link.revoke() || data.Orchard.Authorized(replacement.Token) {
		t.Fatal("revoked token remained usable")
	}
}

func TestOrchardExpiryDropsOnlyStaleState(t *testing.T) {
	now := time.Now()
	settings := &vault.OrchardSettings{Digest: &[32]byte{}, Writes: true}
	root := &Root{all: &vault.Data{Orchard: settings}, app: giode.New(giode.Config{})}
	link := orchardLink{
		root:    root,
		pending: &orchardPending{code: orchard.NewToken(), expires: now},
		imports: map[string]keystoreImport{
			"old": {expires: now, password: "fixture"},
			"new": {expires: now.Add(time.Minute), password: "fixture"},
		},
	}
	t.Cleanup(link.stop)
	link.expire(now)
	if link.expiry == nil {
		t.Fatal("no expiry timer for remaining import")
	}
	if link.pending != nil || !link.paired() || len(link.imports) != 1 || link.imports["new"].password == "" {
		t.Fatal("expired re-pairing must leave the existing pairing and current imports intact")
	}
	link.expire(now.Add(time.Minute))
	if len(link.imports) != 0 || link.expiry != nil {
		t.Fatal("expiry retained stale imports or a timer")
	}

	settings.Digest = nil
	link.pending = &orchardPending{code: orchard.NewToken(), expires: now.Add(time.Minute)}
	link.expire(now)
	if link.pending == nil {
		t.Fatal("a delayed callback discarded the newer pairing code")
	}
	link.expire(now.Add(time.Minute))
	if link.pending != nil || link.expiry != nil {
		t.Fatal("unpaired invitation did not expire")
	}
}
