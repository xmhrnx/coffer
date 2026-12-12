package orchard

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"net"
	"net/http"
	"time"

	"coffer/internal/vault"
)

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
