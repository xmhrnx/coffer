package ui

import (
	"coffer/internal/vault"
	"errors"
	"github.com/xmhrnx/giode/v2"
	"testing"
)

func TestFailedSaveKeepsPreviousAppAndProfile(t *testing.T) {
	sp := vault.NewSpace("Personal", 0)
	a := &vault.App{ID: "one", Name: "Existing"}
	sp.Apps = []*vault.App{a}
	store := &settingsTestVault{err: errors.New("full disk")}
	r, err := New(giode.New(giode.Config{}), store)
	if err != nil {
		t.Fatal(err)
	}
	defer r.endSession()
	r.data = sp
	r.all = &vault.Data{Current: sp.ID, Spaces: []*vault.Space{sp}}
	r.selectedID = a.ID
	r.appDlg.openEdit(a)
	r.appDlg.name.SetText("Changed")
	r.appDlg.commit()
	if a.Name != "Existing" || !r.appDlg.Opened() {
		t.Fatal("failed edit should not rename the app")
	}
	r.appDlg.openNew()
	r.appDlg.name.SetText("New")
	r.appDlg.commit()
	if len(sp.Apps) != 1 {
		t.Fatal("failed creation left a new app in the list")
	}
	r.appDlg.close()
	r.spaceDlg.openNew()
	r.spaceDlg.name.SetText("Other")
	r.spaceDlg.commit()
	if len(r.all.Spaces) != 1 || r.data != sp {
		t.Fatal("failed profile creation changed the selection")
	}
	r.spaceDlg.close()
	replacement := vault.NewSpace("Replacement", 0)
	replacement.ID = sp.ID
	r.importDlg.spaces = []*vault.Space{replacement}
	r.importDlg.file = []byte("fixture")
	r.importDlg.commit()
	if r.all.CurrentSpace() != sp || r.data != sp || r.selected() != a {
		t.Fatal("failed import replaced the current profile")
	}
}

func TestExportCountsCharacters(t *testing.T) {
	r := &Root{}
	d := newExportDialog(r)
	d.pass.SetText("åååå")
	d.commit()
	if d.err != "Use a passphrase of at least 8 characters." {
		t.Fatalf("expected short passphrase rejection, got %q", d.err)
	}
}
