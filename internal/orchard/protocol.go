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
	"strconv"
	"strings"
	"time"

	"coffer/internal/vault"
)

const (
	Address    = "127.0.0.1:17643"
	PairPath   = "/v1/pair"
	ValuesPath = "/v1/values"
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
	Repository string   `json:"repository"`
	Token      string   `json:"token"`
	Names      []string `json:"names"`
}

type ValuesRequest struct {
	Repository string   `json:"repository"`
	Names      []string `json:"names"`
}

type Invitation struct {
	Endpoint    string `json:"endpoint"`
	Certificate string `json:"certificate"`
	Code        string `json:"code"`
	Repository  string `json:"repository"`
}

func (i Invitation) Encode() string {
	b, _ := json.Marshal(i)
	return "coffer-orchard-v1." + base64.RawURLEncoding.EncodeToString(b)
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
	repoHost = regexp.MustCompile(`^[a-zA-Z0-9-]+(\.[a-zA-Z0-9-]+)+$`)
	repoPart = regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)
)

// Repository canonicalizes host/owner/repo without accepting a URL, path
// traversal, userinfo, query, or a local path. GitHub paths ignore case.
func Repository(s string) (string, error) {
	s = strings.TrimSuffix(strings.TrimSpace(s), ".git")
	host, path, ok := strings.Cut(s, "/")
	if !ok || len(s) > 512 {
		return "", errors.New("enter a repository as host/owner/name")
	}
	name, port, hasPort := strings.Cut(host, ":")
	if !repoHost.MatchString(name) {
		return "", errors.New("invalid repository host")
	}
	host = strings.ToLower(name)
	if hasPort {
		n, err := strconv.ParseUint(port, 10, 16)
		if err != nil || n == 0 {
			return "", errors.New("invalid repository port")
		}
		host += ":" + strconv.FormatUint(n, 10)
	}
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		return "", errors.New("enter a repository as host/owner/name")
	}
	for _, part := range parts {
		if part == "." || part == ".." || !repoPart.MatchString(part) {
			return "", errors.New("invalid repository path")
		}
	}
	if host == "github.com" {
		path = strings.ToLower(path)
	}
	return host + "/" + path, nil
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
	Values(context.Context, string, ValuesRequest) (vault.OrchardBundle, error)
}

type Server struct {
	addr        string
	cert        string
	http        *http.Server
	stopContext func() bool
}

func Start(ctx context.Context, settings *vault.OrchardSettings, backend Backend) (*Server, error) {
	return start(ctx, Address, settings, backend)
}

func start(ctx context.Context, addr string, settings *vault.OrchardSettings, backend Backend) (*Server, error) {
	identity, err := tls.X509KeyPair(settings.CertPEM, settings.KeyPEM)
	if err != nil {
		return nil, errors.New("could not load the Orchard TLS identity")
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
	s.stopContext = context.AfterFunc(ctx, func() { _ = s.http.Close() })
	go func() { _ = s.http.ServeTLS(l, "", "") }()
	return s, nil
}

func (s *Server) Invitation(code, repo string) Invitation {
	return Invitation{Endpoint: "https://" + s.addr, Certificate: s.cert, Code: code, Repository: repo}
}

func (s *Server) Close() {
	s.stopContext()
	_ = s.http.Close()
}

func handler(addr string, backend Backend) http.Handler {
	slots := make(chan struct{}, 4)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.TLS == nil || r.Host != addr || r.Header.Get("Origin") != "" || r.URL.RawQuery != "" {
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
		body := http.MaxBytesReader(w, r.Body, 16<<10)
		defer body.Close()
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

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
		case ValuesPath:
			token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok || !validToken(token) {
				http.Error(w, "not authorized", http.StatusUnauthorized)
				return
			}
			var req ValuesRequest
			if !decode(body, &req) || len(req.Names) == 0 || len(req.Names) > vault.MaxOrchardValues {
				http.Error(w, "invalid request", http.StatusBadRequest)
				return
			}
			repo, repoErr := Repository(req.Repository)
			if repoErr != nil || repo != req.Repository {
				http.Error(w, "invalid repository", http.StatusBadRequest)
				return
			}
			seen := map[string]bool{}
			for _, name := range req.Names {
				if len(name) > 255 || vault.ValidateSecretName(name) != nil || seen[name] {
					http.Error(w, "invalid variable names", http.StatusBadRequest)
					return
				}
				seen[name] = true
			}
			result, err = backend.Values(ctx, token, req)
		default:
			http.NotFound(w, r)
			return
		}
		if err != nil {
			switch {
			case errors.Is(err, ErrInvite), errors.Is(err, vault.ErrOrchardDenied):
				http.Error(w, "not authorized", http.StatusUnauthorized)
			case errors.Is(err, vault.ErrOrchardUnavailable):
				http.Error(w, "approved values unavailable; review the app in Coffer", http.StatusConflict)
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
