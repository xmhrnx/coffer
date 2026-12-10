package orchard

import (
	"context"
	"io"
	"net/http"
	"regexp"
	"strings"

	"coffer/internal/vault"
)

const (
	AddSecretPath        = "/v2/secrets"
	PrepareKeystorePath  = "/v2/keystores/prepare"
	StoreKeystorePath    = "/v2/keystores/store"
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

// Writer is separate so clients paired before writes were introduced can
// retain read access without being silently upgraded.
type Writer interface {
	AuthorizeWrite(context.Context, string) error
	AddSecret(context.Context, string, AddSecretRequest) (SecretAdded, error)
	PrepareKeystore(context.Context, string, PrepareKeystoreRequest) (KeystorePreparation, error)
	StoreKeystore(context.Context, string, StoreKeystoreRequest) (KeystoreStored, error)
}

var fileName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,127}$`)

func writeLimit(path string) int64 {
	if path == StoreKeystorePath {
		return (MaxKeystoreBytes+2)/3*4 + 2048
	}
	return 16 << 10
}

func handleWrite(ctx context.Context, w http.ResponseWriter, r *http.Request, body io.Reader, backend Backend) (any, error) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || !validToken(token) {
		return nil, vault.ErrOrchardDenied
	}
	writer, ok := backend.(Writer)
	if !ok {
		return nil, vault.ErrOrchardWriteDenied
	}
	if err := writer.AuthorizeWrite(ctx, token); err != nil {
		return nil, err
	}
	switch r.URL.Path {
	case AddSecretPath:
		var req AddSecretRequest
		if decode(body, &req) && validProject(req.OrchardProject) && len(req.Name) <= 255 &&
			vault.ValidateSecretName(req.Name) == nil && (req.Value != "") != req.Generate {
			return writer.AddSecret(ctx, token, req)
		}
	case PrepareKeystorePath:
		var req PrepareKeystoreRequest
		if decode(body, &req) && validProject(req.OrchardProject) && (req.Filename == "" || fileName.MatchString(req.Filename)) {
			if req.Filename == "" {
				req.Filename = "keystore.release"
			}
			return writer.PrepareKeystore(ctx, token, req)
		}
	case StoreKeystorePath:
		var req StoreKeystoreRequest
		if decode(body, &req) && validToken(req.ImportID) && len(req.Data) > 0 && len(req.Data) <= MaxKeystoreBytes {
			return writer.StoreKeystore(ctx, token, req)
		}
	}
	http.Error(w, "invalid import request", http.StatusBadRequest)
	return nil, nil
}
