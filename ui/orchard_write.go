package ui

import (
	"context"
	"strings"
	"time"

	"coffer/internal/orchard"
	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

const keystoreImportTTL = 10 * time.Minute

const maxKeystoreImports = 8

type keystoreImport struct {
	project            vault.OrchardProject
	space              *vault.Space
	app                *vault.App
	filename, password string
	expires            time.Time
}

func (o *orchardLink) AuthorizeWrite(ctx context.Context, token string) error {
	_, err := onOrchardUI(ctx, o, func() (struct{}, error) {
		return struct{}{}, o.root.all.Orchard.CheckOrchardWrite(token)
	})
	return err
}

func (o *orchardLink) AddSecret(ctx context.Context, token string, req orchard.AddSecretRequest) (orchard.SecretAdded, error) {
	return onOrchardUI(ctx, o, func() (orchard.SecretAdded, error) {
		return o.addSecret(token, req)
	})
}

func (o *orchardLink) addSecret(token string, req orchard.AddSecretRequest) (orchard.SecretAdded, error) {
	sp, app, err := o.root.all.OrchardWriteApp(token, req.OrchardProject)
	if err != nil {
		return orchard.SecretAdded{}, err
	}
	if !sp.OrchardNamesAvailable(app, req.Name) {
		return orchard.SecretAdded{}, vault.ErrOrchardImportConflict
	}

	result := orchard.SecretAdded{Name: req.Name}
	value := req.Value
	if req.Generate {
		value, err = vault.GeneratePassword(o.root.all.PasswordOptions())
		if err != nil {
			return orchard.SecretAdded{}, err
		}
		result.Password = value
	}
	old := app.Secrets
	app.Secrets = append(app.Secrets, &vault.CISecret{ID: vault.NewID(), Name: req.Name, Source: vault.SourceText, Value: value})
	if !o.root.save() {
		clear(app.Secrets[len(old):])
		app.Secrets = old
		return orchard.SecretAdded{}, orchard.ErrBusy
	}
	if o.root.toasts != nil {
		o.root.toasts.Show(giode.ToastSuccess, "Orchard added a secret to "+app.Name)
	}
	return result, nil
}

func (o *orchardLink) PrepareKeystore(ctx context.Context, token string, req orchard.PrepareKeystoreRequest) (orchard.KeystorePreparation, error) {
	return onOrchardUI(ctx, o, func() (orchard.KeystorePreparation, error) {
		return o.prepareKeystore(token, req)
	})
}

func (o *orchardLink) dropExpiredImports(now time.Time) {
	for id, importEntry := range o.imports {
		if !now.Before(importEntry.expires) {
			delete(o.imports, id)
		}
	}
}

func (o *orchardLink) prepareKeystore(token string, req orchard.PrepareKeystoreRequest) (orchard.KeystorePreparation, error) {
	sp, app, err := o.root.all.OrchardWriteApp(token, req.OrchardProject)
	if err != nil {
		return orchard.KeystorePreparation{}, err
	}
	if !keystoreAvailable(sp, app, req.Filename) {
		return orchard.KeystorePreparation{}, vault.ErrOrchardImportConflict
	}
	now := time.Now()
	o.dropExpiredImports(now)
	if len(o.imports) >= maxKeystoreImports {
		return orchard.KeystorePreparation{}, orchard.ErrBusy
	}
	password, err := vault.GeneratePassword(o.root.all.PasswordOptions())
	if err != nil {
		return orchard.KeystorePreparation{}, err
	}
	id := orchard.NewToken()
	if o.imports == nil {
		o.imports = make(map[string]keystoreImport)
	}
	o.imports[id] = keystoreImport{project: req.OrchardProject, space: sp, app: app,
		filename: req.Filename, password: password, expires: now.Add(keystoreImportTTL)}
	o.scheduleExpiry()
	return orchard.KeystorePreparation{ImportID: id, Password: password}, nil
}

func (o *orchardLink) StoreKeystore(ctx context.Context, token string, req orchard.StoreKeystoreRequest) (orchard.KeystoreStored, error) {
	return onOrchardUI(ctx, o, func() (orchard.KeystoreStored, error) {
		return o.storeKeystore(token, req)
	})
}

func (o *orchardLink) storeKeystore(token string, req orchard.StoreKeystoreRequest) (orchard.KeystoreStored, error) {
	if err := o.root.all.Orchard.CheckOrchardWrite(token); err != nil {
		return orchard.KeystoreStored{}, err
	}
	defer o.scheduleExpiry()
	prepared, ok := o.imports[req.ImportID]
	if !ok || !time.Now().Before(prepared.expires) {
		delete(o.imports, req.ImportID)
		return orchard.KeystoreStored{}, vault.ErrOrchardImportExpired
	}
	sp, app, err := o.root.all.OrchardWriteApp(token, prepared.project)
	if err != nil || sp != prepared.space || app != prepared.app {
		delete(o.imports, req.ImportID)
		return orchard.KeystoreStored{}, vault.ErrOrchardImportExpired
	}
	if !keystoreAvailable(sp, app, prepared.filename) {
		delete(o.imports, req.ImportID)
		return orchard.KeystoreStored{}, vault.ErrOrchardImportConflict
	}

	item := &vault.Item{ID: vault.NewID(), Kind: vault.KindFile, Name: prepared.filename, FileName: prepared.filename,
		Detail: "Android release keystore", Password: prepared.password, Data: req.Data, Added: time.Now()}
	oldItems, oldSecrets := app.Items, app.Secrets
	app.Items = append(app.Items, item)
	app.Secrets = append(app.Secrets,
		&vault.CISecret{ID: vault.NewID(), Name: orchard.KeystoreDataName, Source: vault.SourceBase64, ItemID: item.ID},
		&vault.CISecret{ID: vault.NewID(), Name: orchard.KeystorePasswordName, Source: vault.SourcePassword, ItemID: item.ID})
	if !o.root.save() {
		clear(app.Items[len(oldItems):])
		clear(app.Secrets[len(oldSecrets):])
		app.Items, app.Secrets = oldItems, oldSecrets
		return orchard.KeystoreStored{}, orchard.ErrBusy
	}
	delete(o.imports, req.ImportID)
	if o.root.toasts != nil {
		o.root.toasts.Show(giode.ToastSuccess, "Orchard saved the keystore for "+app.Name)
	}
	return orchard.KeystoreStored{AssetID: item.ID, Names: []string{orchard.KeystoreDataName, orchard.KeystorePasswordName}}, nil
}

func keystoreAvailable(sp *vault.Space, app *vault.App, filename string) bool {
	if !sp.OrchardNamesAvailable(app, orchard.KeystoreDataName, orchard.KeystorePasswordName) {
		return false
	}
	for _, it := range app.Items {
		if strings.EqualFold(it.FileName, filename) {
			return false
		}
	}
	return true
}
