package ui

import (
	"errors"
	"testing"
	"time"

	"coffer/internal/orchard"
	"coffer/internal/vault"
)

func TestOrchardPairingRedemptionAndRevocation(t *testing.T) {
	const repo = "github.com/example/app"
	a := &vault.App{ID: "a", Secrets: []*vault.CISecret{{ID: "password", Name: "STORE_PASSWORD", Source: vault.SourceText, Value: "fixture"}}}
	sp := &vault.Space{ID: "s", Apps: []*vault.App{a}}
	data := &vault.Data{Spaces: []*vault.Space{sp}, Orchard: &vault.OrchardSettings{}}
	r := &Root{all: data, data: sp, store: &profileTestVault{}}
	link := orchardLink{root: r}
	grant := vault.OrchardGrant{SpaceID: sp.ID, AppID: a.ID, Allowed: map[string]string{"STORE_PASSWORD": "password"}}
	makePending := func(now time.Time) string {
		code := orchard.NewToken()
		link.pending = &orchardPending{code: code, expires: now, repository: repo, grant: grant, space: sp, app: a}
		return code
	}

	if _, err := link.completePair(makePending(time.Now().Add(-time.Second))); !errors.Is(err, orchard.ErrInvite) {
		t.Fatal("expired invite was accepted")
	}
	code := makePending(time.Now().Add(time.Minute))
	pair, err := link.completePair(code)
	if err != nil || pair.Token == "" || pair.Repository != repo {
		t.Fatalf("could not redeem valid invite: %v", err)
	}
	if _, err := link.completePair(code); !errors.Is(err, orchard.ErrInvite) {
		t.Fatal("invite was redeemable twice")
	}
	if _, err := data.OrchardValues(repo, pair.Token, pair.Names); err != nil {
		t.Fatalf("redemption did not activate the grant: %v", err)
	}

	code = makePending(time.Now().Add(time.Minute))
	replacement, err := link.completePair(code)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := data.OrchardValues(repo, pair.Token, pair.Names); !errors.Is(err, vault.ErrOrchardDenied) {
		t.Fatal("re-pair did not invalidate the original token")
	}
	if !link.revoke(sp, a) {
		t.Fatal("revoke failed")
	}
	if _, err := data.OrchardValues(repo, replacement.Token, replacement.Names); !errors.Is(err, vault.ErrOrchardDenied) {
		t.Fatal("revoked token remained usable")
	}
}

func TestOrchardPendingPairingCannotAuthorizeReplacementSpace(t *testing.T) {
	a := &vault.App{ID: "a", Secrets: []*vault.CISecret{{ID: "s", Name: "SIGNING_KEY", Source: vault.SourceText}}}
	sp := &vault.Space{ID: "s", Apps: []*vault.App{a}}
	r := &Root{all: &vault.Data{Spaces: []*vault.Space{sp}, Orchard: &vault.OrchardSettings{}}}
	link := orchardLink{root: r}
	code := orchard.NewToken()
	link.pending = &orchardPending{code: code, expires: time.Now().Add(time.Minute), repository: "github.com/example/app",
		grant: vault.OrchardGrant{SpaceID: sp.ID, AppID: a.ID, Allowed: map[string]string{"SIGNING_KEY": "s"}}, space: sp, app: a}
	replaced := *sp
	r.all.Import([]*vault.Space{&replaced})
	if _, err := link.completePair(code); !errors.Is(err, orchard.ErrInvite) {
		t.Fatal("an invite for a replaced space was accepted")
	}
}
