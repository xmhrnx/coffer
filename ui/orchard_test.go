package ui

import (
	"testing"
	"time"

	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

func TestOrchardDisableDropsImports(t *testing.T) {
	r, _ := testWindow(t)
	r.orchard.imports = map[string]keystoreImport{"pending": {password: "fixture"}}
	r.settingsDlg.orchard.toggle()
	if !r.all.OrchardDisabled || r.orchard.imports != nil || r.orchard.server != nil {
		t.Fatal("disabled bridge retained pending credentials")
	}
}
func TestOrchardExpiryDropsOnlyStaleState(t *testing.T) {
	now := time.Now()
	root := &Root{all: &vault.Data{}, app: giode.New(giode.Config{})}
	link := orchardLink{
		root: root,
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
	if len(link.imports) != 1 || link.imports["new"].password == "" {
		t.Fatal("early expiration of an active import")
	}
	link.expire(now.Add(time.Minute))
	if len(link.imports) != 0 || link.expiry != nil {
		t.Fatal("expiry retained stale imports or a timer")
	}

}
