//go:build windows || linux

package ui

import (
	"testing"

	"gioui.org/io/input"
)

func TestSystemTitleBar(t *testing.T) {
	r, a := testWindow(t)
	var router input.Router
	labels := renderWindow(r, &router)
	if r.frame.bar != nil {
		t.Fatal("a second title bar would duplicate system controls")
	}
	if got := r.app.Title(); got != "Coffer — "+a.Name {
		t.Fatalf("unexpected native title %q", got)
	}
	lock := labels["Lock now (Ctrl+L)"].Bounds
	settings := labels["Settings"].Bounds
	if lock.Empty() || settings.Empty() || lock.Max.X > settings.Min.X || lock.Min.Y != settings.Min.Y {
		t.Fatalf("expected lock beside settings, got %v and %v", lock, settings)
	}
	r.lock.asked = true
	r.lockNow()
	defer r.endSession()
	labels = renderWindow(r, &router)
	if got := r.app.Title(); got != "Coffer — Locked" {
		t.Fatalf("locked title still exposes the app: %q", got)
	}
	if _, exists := labels["Lock now (Ctrl+L)"]; exists {
		t.Fatal("lock action visible while locked")
	}
}
