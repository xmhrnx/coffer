package orchard

import (
	"context"
	"io"
	"net/http"
	"regexp"

	"coffer/internal/vault"
)

const (
	AddSecretPath        = "/v3/secrets"
	PrepareKeystorePath  = "/v3/keystores/prepare"
	StoreKeystorePath    = "/v3/keystores/store"
	MaxKeystoreBytes     = 8 << 20
	KeystoreDataName     = "ANDROID_KEYSTORE_BASE64"
	KeystorePasswordName = "ANDROID_KEYSTORE_PASSWORD"
)

type AddSecretRequest struct {
	vault.OrchardProject
	Name     string `json:"name"`
	Value    string `json:"value,omitempty"`
	Generate bool   `json:"generate,omitempty"`
}

type SecretAdded struct {
	Name     string `json:"name"`
	Password string `json:"password,omitempty"`
}

type PrepareKeystoreRequest struct {
	vault.OrchardProject
	Filename string `json:"filename,omitempty"`
}

type KeystorePreparation struct {
	ImportID string `json:"import_id"`
	Password string `json:"password"`
}

type StoreKeystoreRequest struct {
	ImportID string `json:"import_id"`
	Data     []byte `json:"data"` // standard padded base64
}

type KeystoreStored struct {
	AssetID string   `json:"asset_id"`
	Names   []string `json:"names"`
}

type Writer interface {
	AddSecret(context.Context, AddSecretRequest) (SecretAdded, error)
	PrepareKeystore(context.Context, PrepareKeystoreRequest) (KeystorePreparation, error)
	StoreKeystore(context.Context, StoreKeystoreRequest) (KeystoreStored, error)
}

var fileName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,127}$`)

func writeLimit(path string) int64 {
	if path == StoreKeystorePath {
		return (MaxKeystoreBytes+2)/3*4 + 2048
	}
	return 16 << 10
}

func handleWrite(ctx context.Context, w http.ResponseWriter, r *http.Request, body io.Reader, backend Backend) (any, error) {
	writer, ok := backend.(Writer)
	if !ok {
		return nil, vault.ErrOrchardWriteDenied
	}
	switch r.URL.Path {
	case AddSecretPath:
		var req AddSecretRequest
		if decode(body, &req) && validProject(req.OrchardProject) && len(req.Name) <= 255 &&
			vault.ValidateSecretName(req.Name) == nil && (req.Value != "") != req.Generate {
			return writer.AddSecret(ctx, req)
		}
	case PrepareKeystorePath:
		var req PrepareKeystoreRequest
		if decode(body, &req) && validProject(req.OrchardProject) && (req.Filename == "" || fileName.MatchString(req.Filename)) {
			if req.Filename == "" {
				req.Filename = "keystore.release"
			}
			return writer.PrepareKeystore(ctx, req)
		}
	case StoreKeystorePath:
		var req StoreKeystoreRequest
		if decode(body, &req) && validImportID(req.ImportID) && len(req.Data) > 0 && len(req.Data) <= MaxKeystoreBytes {
			return writer.StoreKeystore(ctx, req)
		}
	}
	http.Error(w, "invalid import request", http.StatusBadRequest)
	return nil, nil
}
