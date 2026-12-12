// Package orchard implements Coffer's authenticated, local-only Orchard API.
package orchard

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"coffer/internal/vault"
)

const (
	Address    = "127.0.0.1:17643"
	PairPath   = "/v2/pair"
	LookupPath = "/v2/lookup"
	ValuesPath = "/v2/values"
	InviteTTL  = 3 * time.Minute
)

var (
	ErrInvite = errors.New("invalid, expired or used pairing code")
	ErrBusy   = errors.New("vault unavailable")
)

type PairRequest struct {
	Code string `json:"code"`
}

type PairResponse struct {
	Token string `json:"token"`
}

type ValuesRequest struct {
	vault.OrchardProject
	Names  []string `json:"names,omitempty"`
	Assets []string `json:"assets,omitempty"`
}

type Invitation struct {
	Endpoint    string `json:"endpoint"`
	Certificate string `json:"certificate"`
	Code        string `json:"code"`
}

func (i Invitation) Encode() string {
	b, _ := json.Marshal(i)
	return "coffer-orchard-v2." + base64.RawURLEncoding.EncodeToString(b)
}

func NewToken() string {
	var b [32]byte
	rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}

func validToken(s string) bool {
	if len(s) != 43 {
		return false
	}
	b, err := base64.RawURLEncoding.Strict().DecodeString(s)
	return err == nil && len(b) == 32
}

var (
	bundleIDPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)
	assetIDPattern  = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
)

func validProject(p vault.OrchardProject) bool {
	if p.Repository == "" && p.BundleID == "" {
		return false
	}
	if p.Repository != "" {
		if repo, err := vault.OrchardRepository(p.Repository); err != nil || repo != p.Repository {
			return false
		}
	}
	return p.BundleID == "" || (len(p.BundleID) <= 255 && bundleIDPattern.MatchString(p.BundleID))
}

func uniqueFields(fields []string, valid func(string) bool) bool {
	seen := map[string]bool{}
	for _, field := range fields {
		if !valid(field) || seen[field] {
			return false
		}
		seen[field] = true
	}
	return true
}

// NewIdentity creates a self-signed identity. Orchard trusts only the
// certificate sent in the one-time invitation.
func NewIdentity() (*vault.OrchardSettings, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, err
	}
	now := time.Now()
	cert := &x509.Certificate{
		SerialNumber: serial, Subject: pkix.Name{CommonName: "Coffer Orchard"},
		NotBefore: now.Add(-time.Minute), NotAfter: now.AddDate(10, 0, 0),
		IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)},
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, &key.PublicKey, key)
	if err != nil {
		return nil, err
	}
	pk, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, err
	}
	return &vault.OrchardSettings{
		CertPEM: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		KeyPEM:  pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pk}),
	}, nil
}

type Backend interface {
	Pair(context.Context, string) (PairResponse, error)
	Lookup(context.Context, string, vault.OrchardProject) (vault.OrchardLookup, error)
	Values(context.Context, string, ValuesRequest) (vault.OrchardBundle, error)
}

type Server struct {
	addr        string
	cert        string
	http        *http.Server
	stopContext func() bool
	done        chan struct{}
}

func Start(ctx context.Context, settings *vault.OrchardSettings, backend Backend) (*Server, error) {
	return start(ctx, Address, settings, backend)
}

func start(ctx context.Context, addr string, settings *vault.OrchardSettings, backend Backend) (*Server, error) {
	if ctx.Err() != nil || settings == nil || backend == nil {
		return nil, ErrBusy
	}
	identity, err := tls.X509KeyPair(settings.CertPEM, settings.KeyPEM)
	if err != nil {
		return nil, errors.New("could not load the Orchard TLS identity")
	}
	// GODEBUG=x509keypairleaf=0 disables automatic leaf parsing.
	if identity.Leaf == nil {
		identity.Leaf, err = x509.ParseCertificate(identity.Certificate[0])
		if err != nil {
			return nil, errors.New("could not parse the Orchard TLS certificate")
		}
	}
	if time.Now().After(identity.Leaf.NotAfter) {
		return nil, errors.New("the Orchard TLS identity has expired")
	}
	l, err := (&net.ListenConfig{}).Listen(ctx, "tcp4", addr)
	if err != nil {
		return nil, errors.New("could not open Coffer's local Orchard port")
	}
	s := &Server{addr: l.Addr().String(), cert: base64.RawURLEncoding.EncodeToString(identity.Certificate[0])}
	s.http = &http.Server{
		Handler: handler(s.addr, backend), MaxHeaderBytes: 8 << 10,
		ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second,
		WriteTimeout: 20 * time.Second, IdleTimeout: 10 * time.Second,
		BaseContext: func(net.Listener) context.Context { return ctx },
		TLSConfig:   &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{identity}},
		Protocols:   new(http.Protocols),
	}
	s.http.Protocols.SetHTTP1(true)
	s.done = make(chan struct{})
	s.stopContext = context.AfterFunc(ctx, s.close)
	go func() {
		defer close(s.done)
		if err := s.http.ServeTLS(l, "", ""); err != nil && !errors.Is(err, http.ErrServerClosed) {
			// ServeTLS may return before Serve takes ownership of l.
			_ = l.Close()
		}
	}()
	return s, nil
}

func (s *Server) Invitation(code string) Invitation {
	return Invitation{Endpoint: "https://" + s.addr, Certificate: s.cert, Code: code}
}

func (s *Server) Close() {
	s.stopContext()
	s.close()
}

func (s *Server) close() {
	// Close may run before ServeTLS has registered the listener. Wait for
	// ServeTLS to release the port so the next unlock can bind immediately.
	_ = s.http.Close()
	<-s.done
}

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
