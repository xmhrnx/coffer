package orchard

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"syscall"
	"time"

	"coffer/internal/localipc"
	"coffer/internal/vault"
)

type Backend interface {
	Lookup(context.Context, vault.OrchardProject) (vault.OrchardLookup, error)
	Values(context.Context, ValuesRequest) (vault.OrchardBundle, error)
}

type Server struct {
	http   *http.Server
	cancel context.CancelFunc
	done   chan struct{}
}

func Start(ctx context.Context, backend Backend) (*Server, error) {
	path, err := localipc.Path()
	if err != nil {
		return nil, errors.New("could not open the private Orchard socket directory")
	}
	return start(ctx, path, backend, localipc.Verify)
}

// Only authenticated connections reach HTTP, including status and uploads.
type verifiedListener struct {
	net.Listener
	verify func(net.Conn, string) error
}

func (l verifiedListener) Accept() (net.Conn, error) {
	for {
		c, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		if l.verify(c, localipc.Orchard) == nil {
			return c, nil
		}
		_ = c.Close()
	}
}

func listen(ctx context.Context, path string) (net.Listener, error) {
	lc := net.ListenConfig{}
	l, err := lc.Listen(ctx, "unix", path)
	if err == nil {
		return l, nil
	}
	// Recover a socket left by a crash. Never unlink a live listener,
	// symlink, regular file, or an endpoint with an uncertain state.
	info, statErr := os.Lstat(path)
	if statErr != nil || info.Mode()&os.ModeSocket == 0 {
		return nil, err
	}
	probe, dialErr := net.DialTimeout("unix", path, 200*time.Millisecond)
	if dialErr == nil {
		_ = probe.Close()
		return nil, err
	}
	if !errors.Is(dialErr, syscall.ECONNREFUSED) {
		return nil, err
	}
	now, statErr := os.Lstat(path)
	if statErr != nil || !os.SameFile(info, now) || os.Remove(path) != nil {
		return nil, err
	}
	return lc.Listen(ctx, "unix", path)
}

func start(parent context.Context, path string, backend Backend, verify func(net.Conn, string) error) (*Server, error) {
	if parent.Err() != nil || backend == nil || verify == nil {
		return nil, ErrBusy
	}
	l, err := listen(parent, path)
	if err != nil {
		return nil, errors.New("could not open Coffer's private Orchard socket")
	}
	ctx, cancel := context.WithCancel(parent)
	s := &Server{cancel: cancel, done: make(chan struct{})}
	s.http = &http.Server{
		Handler: handler(backend), MaxHeaderBytes: 8 << 10,
		ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second,
		WriteTimeout: 20 * time.Second, IdleTimeout: 10 * time.Second,
		BaseContext: func(net.Listener) context.Context { return ctx },
		Protocols:   new(http.Protocols),
	}
	s.http.Protocols.SetHTTP1(true)
	s.http.SetKeepAlivesEnabled(false)
	context.AfterFunc(ctx, func() { _ = s.http.Close() })
	go func() {
		defer close(s.done)
		defer cancel()
		_ = s.http.Serve(verifiedListener{l, verify})
	}()
	return s, nil
}

// Cancel queued UI work even when the same unlocked vault is re-enabled.
// Wait until Serve has released the path before starting another session.
func (s *Server) Close() {
	s.cancel()
	_ = s.http.Close()
	<-s.done
}
