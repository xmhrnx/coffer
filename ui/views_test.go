package ui

import (
	"image"
	"testing"
	"time"

	"coffer/internal/forge"
	"coffer/internal/vault"

	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"github.com/xmhrnx/giode/v2"
)

// Render through the window so the tests include GOX conditionals, portals,
// and dialog layout. Giode positions a dialog using its previous frame's size.
func renderWindow(r *Root, router *input.Router) map[string]input.SemanticDesc {
	var ops op.Ops
	for range 2 {
		ops.Reset()
		gtx := layout.Context{
			Ops: &ops, Source: router.Source(), Now: time.Now(),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(1180, 780)),
		}
		giode.Frame(gtx, giode.Raw(func(gtx layout.Context) layout.Dimensions { return r.View().Layout(gtx) }))
		router.Frame(&ops)
	}
	labels := map[string]input.SemanticDesc{}
	for _, node := range router.AppendSemantics(nil) {
		if node.Desc.Label != "" {
			labels[node.Desc.Label] = node.Desc
		}
	}
	return labels
}

func testWindow(t *testing.T) (*Root, *vault.App) {
	t.Helper()
	r, err := New(giode.New(giode.Config{}), &profileTestVault{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.endSession)
	sp := vault.NewSpace("Test", 0)
	a := &vault.App{ID: "app", Name: "Sample", GitHubRepo: "owner/app"}
	sp.Apps = []*vault.App{a}
	r.all, r.data, r.rows = &vault.Data{Spaces: []*vault.Space{sp}, Current: sp.ID}, sp, newVaultRows()
	r.selectApp(a.ID)
	return r, a
}

func TestWindowDialogs(t *testing.T) {
	r, a := testWindow(t)
	var router input.Router
	for _, tc := range []struct {
		name        string
		open, close func()
		buttons     []string
	}{
		{"settings", func() { r.settingsDlg.open("") }, r.settingsDlg.close, []string{"Connect Orchard", "Reset to default", "Save"}},
		{"app", r.appDlg.openNew, r.appDlg.close, []string{"Create app"}},
		{"item", func() { r.itemDlg.open(a) }, r.itemDlg.close, []string{"Choose a file", "Add to vault"}},
		{"secret", func() { r.secretDlg.openNew(a); r.secretDlg.picker.pick(1) }, r.secretDlg.close, []string{"Generate", "Add secret"}},
		{"profile", r.spaceDlg.openNew, r.spaceDlg.close, []string{"Create profile"}},
		{"import", r.importDlg.open, r.importDlg.close, []string{"Choose an export file", "Open"}},
		{"export", r.exportDlg.open, r.exportDlg.close, []string{"Export…"}},
		{"repositories", func() {
			d := r.repoDlg
			d.Show()
			d.kind = forgeGitHub
			d.repos = map[forgeKind][]forge.Repo{forgeGitHub: {{Path: "owner/new"}}}
			d.picked = map[string]bool{"owner/new": true}
		}, r.repoDlg.close, []string{"Add 1 app"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.open()
			defer tc.close()
			labels := renderWindow(r, &router)
			for _, label := range tc.buttons {
				if _, ok := labels[label]; !ok {
					t.Errorf("missing %q", label)
					for k := range labels {
						t.Log(k)
					}
					break
				}
			}
		})
	}
}

func TestProfileActionOrder(t *testing.T) {
	r, a := testWindow(t)
	var router input.Router
	s := &vault.CISecret{ID: "variable", Name: "PROFILE", Source: vault.SourceProfile}
	r.data.Globals.Secrets = []*vault.CISecret{s}
	a.Items = []*vault.Item{{ID: "ios", Name: "iOS", Kind: vault.KindProfile, Data: []byte("test")}}
	labels := renderWindow(r, &router)
	if _, ok := labels["Confirm profile"]; !ok {
		t.Fatal("a single profile needs confirmation")
	}
	if _, ok := labels["Push only this to owner/app"]; ok {
		t.Fatal("push exposed before confirmation")
	}
	r.profileDlg.open(a, s)
	renderWindow(r, &router)
	r.profileDlg.commit()
	labels = renderWindow(r, &router)
	copyValue, change, push := labels["Copy value"], labels["Change profile"], labels["Push only this to owner/app"]
	if copyValue.Bounds.Empty() || change.Bounds.Empty() || push.Bounds.Empty() ||
		copyValue.Bounds.Max.X > change.Bounds.Min.X || change.Bounds.Max.X > push.Bounds.Min.X {
		t.Fatalf("unexpected profile actions: copy %v, change %v, push %v", copyValue.Bounds, change.Bounds, push.Bounds)
	}
}

func TestDismissClearsSettings(t *testing.T) {
	r, _ := testWindow(t)
	var router input.Router
	d := r.settingsDlg
	d.open("")
	d.githubToken.SetText("sample-token")
	ctx, _ := d.githubRun.begin(r.session)
	renderWindow(r, &router)
	router.Queue(key.Event{Name: key.NameEscape, State: key.Press})
	renderWindow(r, &router)
	if d.Opened() || d.githubToken.Text() != "" || ctx.Err() == nil {
		t.Fatalf("Escape must close Settings, clear credentials and cancel token checks (open %v)", d.Opened())
	}
}

func TestItemDialogTabBindings(t *testing.T) {
	r, a := testWindow(t)
	var router input.Router
	d := r.itemDlg
	d.open(a)
	defer d.close()

	d.name.SetText("Signing password")
	d.err = "Choose a file"
	d.tabs.Choose(modeSecret)
	labels := renderWindow(r, &router)
	if _, visible := labels["Choose a file"]; visible || d.mode != modeSecret || d.err != "" {
		t.Fatal("the Password tab should hide the file picker and clear the file error")
	}
	d.secret.SetText("sample")
	d.tabs.Choose(modeFile)
	labels = renderWindow(r, &router)
	if _, visible := labels["Choose a file"]; !visible {
		t.Fatal("the File tab should restore the file picker")
	}
	d.tabs.Choose(modeSecret)
	renderWindow(r, &router)
	if d.name.Text() != "Signing password" || d.secret.Text() != "sample" {
		t.Fatal("switching tabs should preserve the fields until the dialog closes")
	}
}
