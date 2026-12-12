package orchard

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"coffer/internal/vault"
)

func handler(addr string, backend Backend) http.Handler {
	slots := make(chan struct{}, 4)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.TLS == nil || r.Host != addr || len(r.Header.Values("Origin")) != 0 || r.URL.RawQuery != "" {
			http.Error(w, "invalid request", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "POST required", http.StatusMethodNotAllowed)
			return
		}
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "JSON required", http.StatusUnsupportedMediaType)
			return
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			http.Error(w, "busy", http.StatusServiceUnavailable)
			return
		}
		limit := writeLimit(r.URL.Path)
		if r.ContentLength > limit {
			http.Error(w, "request too large", http.StatusRequestEntityTooLarge)
			return
		}
		body := http.MaxBytesReader(w, r.Body, limit)
		defer body.Close()
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		if ctx.Err() != nil {
			http.Error(w, "Coffer unavailable", http.StatusServiceUnavailable)
			return
		}

		var result any
		var err error
		switch r.URL.Path {
		case PairPath:
			var req PairRequest
			if !decode(body, &req) || !validToken(req.Code) {
				http.Error(w, "invalid request", http.StatusBadRequest)
				return
			}
			result, err = backend.Pair(ctx, req.Code)
		case LookupPath, ValuesPath:
			token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok || !validToken(token) {
				http.Error(w, "not authorized", http.StatusUnauthorized)
				return
			}
			if r.URL.Path == LookupPath {
				var req vault.OrchardProject
				if !decode(body, &req) || !validProject(req) {
					http.Error(w, "invalid project", http.StatusBadRequest)
					return
				}
				result, err = backend.Lookup(ctx, token, req)
				break
			}

			var req ValuesRequest
			if !decode(body, &req) || !validProject(req.OrchardProject) ||
				len(req.Names)+len(req.Assets) == 0 || len(req.Names)+len(req.Assets) > vault.MaxOrchardValues {
				http.Error(w, "invalid request", http.StatusBadRequest)
				return
			}
			if !uniqueFields(req.Names, func(n string) bool { return len(n) <= 255 && vault.ValidateSecretName(n) == nil }) ||
				!uniqueFields(req.Assets, func(id string) bool { return len(id) <= 128 && assetIDPattern.MatchString(id) }) {
				http.Error(w, "invalid names or asset IDs", http.StatusBadRequest)
				return
			}
			result, err = backend.Values(ctx, token, req)
		case AddSecretPath, PrepareKeystorePath, StoreKeystorePath:
			result, err = handleWrite(ctx, w, r, body, backend)
			if result == nil && err == nil {
				return // validation already wrote the response
			}
		default:
			http.NotFound(w, r)
			return
		}
		if err != nil {
			switch {
			case errors.Is(err, ErrInvite), errors.Is(err, vault.ErrOrchardDenied):
				http.Error(w, "not authorized", http.StatusUnauthorized)
			case errors.Is(err, vault.ErrOrchardWriteDenied):
				http.Error(w, "pair Orchard again to allow importing secrets", http.StatusForbidden)
			case errors.Is(err, vault.ErrOrchardImportConflict):
				http.Error(w, "an existing secret or file would be replaced", http.StatusConflict)
			case errors.Is(err, vault.ErrOrchardImportExpired):
				http.Error(w, "keystore preparation expired or no longer matches the app", http.StatusConflict)
			case errors.Is(err, vault.ErrOrchardNotFound):
				http.Error(w, "no matching app", http.StatusNotFound)
			case errors.Is(err, vault.ErrOrchardAmbiguous):
				http.Error(w, "more than one app matches", http.StatusConflict)
			case errors.Is(err, vault.ErrOrchardUnavailable):
				http.Error(w, "requested credentials unavailable; review the app in Coffer", http.StatusConflict)
			default:
				http.Error(w, "Coffer unavailable", http.StatusServiceUnavailable)
			}
			return
		}
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(result); err != nil || b.Len() > vault.MaxOrchardPayload+4096 {
			http.Error(w, "response too large", http.StatusConflict)
			return
		}
		if ctx.Err() != nil {
			http.Error(w, "Coffer unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(b.Bytes())
	})
}

func decode(body io.Reader, target any) bool {
	d := json.NewDecoder(body)
	d.DisallowUnknownFields()
	return d.Decode(target) == nil && d.Decode(new(any)) == io.EOF
}
