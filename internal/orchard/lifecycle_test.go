package orchard

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"coffer/internal/localipc"
	"coffer/internal/vault"
)

func TestUnauthenticatedClientGetsNothing(t *testing.T) {
	path := socketFixture(t)
	for _, verify := range []func(net.Conn, string) error{localipc.Verify, func(net.Conn, string) error { return localipc.ErrPeer }} {
		s, err := start(t.Context(), path, &testBackend{}, verify)
		if err != nil {
			t.Fatal(err)
		}
		for _, route := range []string{StatusPath, ValuesPath, AddSecretPath, StoreKeystorePath} {
			c, err := net.Dial("unix", path)
			if err != nil {
				t.Fatal(err)
			}
			_ = c.SetDeadline(time.Now().Add(2 * time.Second))
			_, _ = fmt.Fprintf(c, "POST %s HTTP/1.1\r\nHost: %s\r\nContent-Type: application/json\r\nContent-Length: 2\r\n\r\n{}", route, Host)
			var b [1]byte
			n, err := c.Read(b[:])
			c.Close()
			if n != 0 || err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
				t.Fatal("unauthorized connection was not promptly closed")
			}
		}
		s.Close()
	}
}

func TestSocketLifecycle(t *testing.T) {
	path := socketFixture(t)
	verify := func(net.Conn, string) error { return localipc.ErrPeer }
	if err := os.WriteFile(path, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := start(t.Context(), path, &testBackend{}, verify); err == nil {
		t.Fatal("overwrote a regular file")
	}
	if b, _ := os.ReadFile(path); string(b) != "fixture" {
		t.Fatal("file changed")
	}
	path += "2"
	for range 3 {
		server, err := start(t.Context(), path, &testBackend{}, verify)
		if err != nil {
			t.Fatal(err)
		}
		if other, err := start(t.Context(), path, &testBackend{}, verify); err == nil {
			other.Close()
			t.Fatal("replaced active server")
		}
		server.Close()
	}
}

type cancelOnLookup struct {
	*testBackend
	cancel context.CancelFunc
}

func (b cancelOnLookup) Lookup(context.Context, vault.OrchardProject) (vault.OrchardLookup, error) {
	b.cancel()
	return vault.OrchardLookup{App: "sensitive"}, nil
}

func TestCanceledReplyCannotReportSuccess(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	b := cancelOnLookup{&testBackend{}, cancel}
	r := httptest.NewRequestWithContext(ctx, http.MethodPost, LookupPath, strings.NewReader(`{"bundle_id":"example.app"}`))
	r.Host = Host
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler(b).ServeHTTP(w, r)
	body, _ := io.ReadAll(w.Result().Body)
	if w.Code != http.StatusServiceUnavailable || strings.Contains(string(body), "sensitive") {
		t.Fatalf("canceled reply returned %d", w.Code)
	}
}

// The default temporary directory on macOS plus the full Go test name
// can exhaust sockaddr_un.sun_path before we even append the socket name.
func socketFixture(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "ipc-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return filepath.Join(dir, "s")
}
