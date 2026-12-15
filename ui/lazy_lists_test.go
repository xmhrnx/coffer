package ui

import (
	"fmt"
	"testing"

	"coffer/internal/forge"
	"coffer/internal/vault"

	"gioui.org/io/input"
	"github.com/xmhrnx/giode/v2"
)

func TestLargeVaultRendersOnlyNearbyRows(t *testing.T) {
	r, a := testWindow(t)
	for i := range 500 {
		name := fmt.Sprintf("Application %03d", i)
		r.data.Apps = append(r.data.Apps, &vault.App{ID: name, Name: name})
	}
	for i := range 250 {
		name := fmt.Sprintf("Item %03d", i)
		a.Items = append(a.Items, &vault.Item{ID: name, Name: name, Kind: vault.KindFile})
		a.Secrets = append(a.Secrets, &vault.CISecret{ID: name, Name: name, Source: vault.SourceText, Value: "example"})
	}
	// A profile below the viewport must still block the visible push buttons.
	s := a.Secrets[len(a.Secrets)-1]
	s.Source = vault.SourceProfile
	var router input.Router
	labels := renderWindow(r, &router)
	if _, ok := labels["Push only this to owner/app"]; ok {
		t.Fatal("offscreen unconfirmed profile did not block push")
	}
	a.Items[0].Kind, a.Items[0].Data = vault.KindProfile, []byte("test")
	a.SetSecretProfile(s.ID, a.Items[0].ID)
	labels = renderWindow(r, &router)
	if _, ok := labels["Push only this to owner/app"]; !ok {
		t.Fatal("push still blocked after confirming offscreen profile")
	}
	if n := r.rows.apps.Len(); n == 0 || n > 50 {
		t.Fatalf("created %d sidebar rows for one window", n)
	}
	if n := r.rows.secrets.Len(); n == 0 || n > 50 || r.rows.items.Len() != 0 {
		t.Fatalf("created %d secrets and %d items at top of list", n, r.rows.items.Len())
	}
	last := a.Items[len(a.Items)-1]
	r.detail.scroll.ScrollToKey("item/"+last.ID, giode.LazyAlignStart)
	renderWindow(r, &router)
	if card, ok := r.rows.items.Peek(last.ID); !ok || card.item != last || r.rows.items.Len() > 50 {
		t.Fatalf("jump to last item cached %d cards, last present %v", r.rows.items.Len(), ok)
	}
	r.selectApp(r.data.Apps[1].ID)
	renderWindow(r, &router)
	if first, _ := r.detail.scroll.VisibleRange(); first != 0 || len(r.detail.blocks) != 3 {
		t.Fatalf("switching apps left first row %d and %d blocks", first, len(r.detail.blocks))
	}
}

func TestLargeRepositoryPicker(t *testing.T) {
	r, _ := testWindow(t)
	d := r.repoDlg
	d.kind = forgeGitHub
	d.repos = map[forgeKind][]forge.Repo{}
	for i := range 1500 {
		path := fmt.Sprintf("owner/repo%04d", i)
		d.repos[d.kind] = append(d.repos[d.kind], forge.Repo{Path: path})
	}
	d.Show()
	var router input.Router
	renderWindow(r, &router)
	if first, last := d.list.VisibleRange(); first != 0 || last < first || last >= 50 {
		t.Fatalf("unexpected viewport %d..%d", first, last)
	}
	d.search.SetText("repo1499")
	renderWindow(r, &router)
	if len(d.matches) != 1 || d.repoKey(0) != "owner/repo1499" {
		t.Fatal("filter did not find the offscreen repository")
	}
	d.close()
	if d.matches != nil || d.repos != nil {
		t.Fatal("closed picker retained repositories")
	}
}
