package ui

import (
	"context"
	"image"
	"testing"
	"time"

	"coffer/internal/vault"

	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"github.com/xmhrnx/giode/v2"
)

func TestLockedWindowGoesIdle(t *testing.T) {
	r, err := New(giode.New(giode.Config{}), &profileTestVault{})
	if err != nil {
		t.Fatal(err)
	}
	defer r.endSession()
	// Skip the initial system prompt. Exercise the entire window, including
	// any callbacks registered by the title bar while building the view.
	r.lock.asked = true
	r.lock.method = "Touch ID"
	var router input.Router
	var ops op.Ops
	now := time.Now()
	for _, state := range []struct {
		waiting bool
		message string
	}{{}, {waiting: true}, {message: "Authentication was cancelled"}} {
		r.cancelUnlock, r.lockErr = nil, state.message
		if state.waiting {
			r.cancelUnlock = func() {}
		}
		for i := range 5 {
			ops.Reset()
			now = now.Add(time.Second / 60)
			gtx := layout.Context{
				Ops: &ops, Source: router.Source(), Now: now,
				Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
				Constraints: layout.Exact(image.Pt(1180, 780)),
			}
			redraw := giode.Frame(gtx, giode.Raw(func(gtx layout.Context) layout.Dimensions { return r.View().Layout(gtx) }))
			router.Frame(&ops)
			_, wake := router.WakeupTime()
			if i >= 3 && (redraw || wake) {
				t.Fatalf("idle lock screen requested another frame (after layout: %v, router: %v)", redraw, wake)
			}
		}
	}
}

func TestLockReleasesVaultViews(t *testing.T) {
	r, err := New(giode.New(giode.Config{}), &profileTestVault{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { r.endSession() }()
	item := &vault.Item{ID: "item", Kind: vault.KindFile, Data: []byte("fixture")}
	secret := &vault.CISecret{ID: "secret", Name: "TEST", Source: vault.SourceText, Value: "value"}
	a := &vault.App{ID: "app", Items: []*vault.Item{item}, Secrets: []*vault.CISecret{secret}}
	sp := vault.NewSpace("Test", 0)
	sp.Apps = []*vault.App{a}
	r.all, r.data, r.rows = &vault.Data{Spaces: []*vault.Space{sp}}, sp, newVaultRows()
	r.selectApp(a.ID)
	renderWindow(r, new(input.Router))
	// A renderer may still have input handlers for the last unlocked frame.
	appRow, _ := r.rows.apps.Peek(a.ID)
	card, _ := r.rows.items.Peek(item.ID)
	secretRow, _ := r.rows.secrets.Peek(a.ID + "/" + secret.ID)
	if appRow == nil || card == nil || secretRow == nil {
		t.Fatal("expected the unlocked view to cache all three row types")
	}
	card.revealed = true
	r.appDlg.openEdit(a)
	r.itemDlg.open(a)
	r.installDlg.open(item, false)
	r.spaceDlg.openEdit(sp)
	r.deleteApp(a)
	r.lockNow()
	if appRow.app != nil || card.app != nil || card.item != nil || card.revealed ||
		secretRow.app != nil || secretRow.secret.CISecret != nil {
		t.Fatal("old row handlers still hold vault data")
	}
	if r.rows != nil || r.data != nil || r.all != nil || r.appDlg.editing != nil || r.itemDlg.app != nil ||
		r.installDlg.item != nil || r.spaceDlg.editing != nil || r.sidebar.apps != nil || r.detail.blocks != nil {
		t.Fatal("locked UI still holds vault data")
	}
}

type lockTrackingVault struct {
	profileTestVault
	locked bool
}

func (v *lockTrackingVault) Lock() { v.locked = true }

func TestLockDuringUnlockDiscardsLoadedData(t *testing.T) {
	store := new(lockTrackingVault)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	r := &Root{store: store, cancelUnlock: cancel}
	r.lockNow()
	if ctx.Err() == nil || store.locked || r.cancelUnlock == nil {
		t.Fatal("lock must cancel the prompt without touching the store while Load is running")
	}
	sp := vault.NewSpace("Test", 0)
	r.finishUnlock(ctx, &vault.Data{Spaces: []*vault.Space{sp}}, nil)
	if !store.locked || r.data != nil || r.all != nil || r.rows != nil || r.cancelUnlock != nil || r.lockErr != "" {
		t.Fatal("late unlock result should release the key and leave the vault locked and ready to retry")
	}
}
