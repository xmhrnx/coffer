package ui

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"regexp"
	"testing"
	"time"

	"coffer/internal/orchard"
	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

func TestOrchardKeystoreUsesVaultPasswordDefaults(t *testing.T) {
	app := &vault.App{ID: "app", Name: "App", GitHubRepo: "example/app"}
	sp := &vault.Space{ID: "space", Apps: []*vault.App{app}}
	token := orchard.NewToken()
	digest := sha256.Sum256([]byte(token))
	settings := &vault.OrchardSettings{Digest: &digest}
	data := &vault.Data{Spaces: []*vault.Space{sp}, Orchard: settings}
	r := &Root{all: data, store: &profileTestVault{}}
	link := orchardLink{root: r}
	project := vault.OrchardProject{Repository: "github.com/example/app"}
	req := orchard.PrepareKeystoreRequest{OrchardProject: project, Filename: "keystore.release"}

	if _, err := link.prepareKeystore(token, req); !errors.Is(err, vault.ErrOrchardWriteDenied) {
		t.Fatal("old read-only pairing got write access")
	}
	settings.Writes = true
	prep, err := link.prepareKeystore(token, req)
	if err != nil || !regexp.MustCompile(`^[A-Za-z0-9]{56}$`).MatchString(prep.Password) {
		t.Fatalf("did not use the 56-character alphanumeric default: %v", err)
	}
	if len(app.Items) != 0 || len(app.Secrets) != 0 {
		t.Fatal("preparing a keystore changed the app before the upload")
	}

	// Changing defaults mid-build will not change the password Orchard used.
	data.PasswordDefaults = &vault.PasswordOptions{Length: 17, Digits: true}
	upload := orchard.StoreKeystoreRequest{ImportID: prep.ImportID, Data: []byte("fixture keystore")}
	result, err := link.storeKeystore(token, upload)
	if err != nil || len(app.Items) != 1 || len(app.Secrets) != 2 || app.Items[0].ID != result.AssetID {
		t.Fatalf("did not store the asset and both CI mappings: %v", err)
	}
	got, err := data.OrchardValues(token, project, result.Names, []string{result.AssetID})
	if err != nil || got.Values[orchard.KeystorePasswordName] != prep.Password ||
		got.Values[orchard.KeystoreDataName] != base64.StdEncoding.EncodeToString(upload.Data) ||
		got.Assets[result.AssetID].Password != prep.Password {
		t.Fatal("stored blob and password no longer match the issued data")
	}
	if _, err := link.storeKeystore(token, upload); !errors.Is(err, vault.ErrOrchardImportExpired) {
		t.Fatal("could reuse an import ID")
	}
	if _, err := link.prepareKeystore(token, req); !errors.Is(err, vault.ErrOrchardImportConflict) {
		t.Fatal("an existing release keystore could be overwritten")
	}

	add := orchard.AddSecretRequest{OrchardProject: project, Name: "BUILD_PASSWORD", Generate: true}
	added, err := link.addSecret(token, add)
	if err != nil || !regexp.MustCompile(`^[0-9]{17}$`).MatchString(added.Password) {
		t.Fatalf("generic password generation did not use the saved defaults: %v", err)
	}
	if _, err := link.addSecret(token, add); !errors.Is(err, vault.ErrOrchardImportConflict) {
		t.Fatal("an existing CI mapping could be overwritten")
	}
}

func TestOrchardKeystoreCannotStoreIntoAReplacedApp(t *testing.T) {
	app := &vault.App{ID: "app", GitHubRepo: "example/app"}
	sp := &vault.Space{ID: "space", Apps: []*vault.App{app}}
	token := orchard.NewToken()
	digest := sha256.Sum256([]byte(token))
	r := &Root{all: &vault.Data{Spaces: []*vault.Space{sp}, Orchard: &vault.OrchardSettings{Writes: true, Digest: &digest}}, store: &profileTestVault{}}
	link := orchardLink{root: r}
	project := vault.OrchardProject{Repository: "github.com/example/app"}
	prep, err := link.prepareKeystore(token, orchard.PrepareKeystoreRequest{OrchardProject: project, Filename: "keystore.release"})
	if err != nil {
		t.Fatal(err)
	}
	// Even an app sharing the old ID and repository cannot inherit an in-progress write.
	replacement := *app
	sp.Apps[0] = &replacement
	req := orchard.StoreKeystoreRequest{ImportID: prep.ImportID, Data: []byte("fixture keystore")}
	if _, err := link.storeKeystore(token, req); !errors.Is(err, vault.ErrOrchardImportExpired) {
		t.Fatal("preparation could write into a replaced app")
	}
	sp.Apps[0] = app
	prep, err = link.prepareKeystore(token, orchard.PrepareKeystoreRequest{OrchardProject: project, Filename: "keystore.release"})
	if err != nil {
		t.Fatal(err)
	}
	entry := link.imports[prep.ImportID]
	entry.expires = time.Now().Add(-time.Second)
	link.imports[prep.ImportID] = entry
	req.ImportID = prep.ImportID
	if _, err := link.storeKeystore(token, req); !errors.Is(err, vault.ErrOrchardImportExpired) {
		t.Fatal("expired import was accepted")
	}
}

func TestOrchardFailedWritesDiscardBackingReferences(t *testing.T) {
	app := &vault.App{ID: "app", GitHubRepo: "example/app", Items: make([]*vault.Item, 0, 2), Secrets: make([]*vault.CISecret, 0, 2)}
	token := orchard.NewToken()
	digest := sha256.Sum256([]byte(token))
	data := &vault.Data{
		Spaces:  []*vault.Space{{Apps: []*vault.App{app}}},
		Orchard: &vault.OrchardSettings{Writes: true, Digest: &digest},
	}
	store := &settingsTestVault{err: errors.New("save failed")}
	root := &Root{all: data, store: store, toasts: giode.Toaster()}
	link := orchardLink{root: root}
	project := vault.OrchardProject{Repository: "github.com/example/app"}

	secret := orchard.AddSecretRequest{OrchardProject: project, Name: "PASSWORD", Generate: true}
	if _, err := link.addSecret(token, secret); !errors.Is(err, orchard.ErrBusy) {
		t.Fatalf("unexpected save error: %v", err)
	}
	if len(app.Secrets) != 0 || app.Secrets[:1][0] != nil {
		t.Fatal("failed secret write retained the generated password")
	}

	prep, err := link.prepareKeystore(token, orchard.PrepareKeystoreRequest{OrchardProject: project, Filename: "keystore.release"})
	if err != nil {
		t.Fatal(err)
	}
	req := orchard.StoreKeystoreRequest{ImportID: prep.ImportID, Data: []byte("fixture keystore")}
	if _, err := link.storeKeystore(token, req); !errors.Is(err, orchard.ErrBusy) {
		t.Fatalf("unexpected save error: %v", err)
	}
	if len(app.Items) != 0 || len(app.Secrets) != 0 || app.Items[:1][0] != nil || app.Secrets[:2][0] != nil || app.Secrets[:2][1] != nil {
		t.Fatal("failed keystore write retained the file or its mappings")
	}
	store.err = nil
	if _, err := link.storeKeystore(token, req); err != nil {
		t.Fatalf("could not retry the failed import: %v", err)
	}
}
