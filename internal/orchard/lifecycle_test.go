package orchard

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClosingNewListenerReleasesPort(t *testing.T) {
	// With the legacy Go TLS setting, X509KeyPair leaves Leaf unset.
	t.Setenv("GODEBUG", "x509keypairleaf=0")
	cfg, err := NewIdentity()
	if err != nil {
		t.Fatal(err)
	}
	first, err := start(t.Context(), "127.0.0.1:0", cfg, &testBackend{})
	if err != nil {
		t.Fatal(err)
	}
	first.Close()
	next, err := start(t.Context(), first.addr, cfg, &testBackend{})
	if err != nil {
		t.Fatalf("could not reopen the port after immediate close: %v", err)
	}
	next.Close()
}

func TestCanceledReplyCannotReportSuccess(t *testing.T) {
	t.Parallel()
	const addr = "127.0.0.1:17643"
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	b := &testBackend{code: NewToken(), token: NewToken()}
	body := fmt.Sprintf(`{"code":%q}`, b.code)
	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://"+addr+PairPath, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler(addr, b).ServeHTTP(w, r)
	if w.Code != http.StatusServiceUnavailable || strings.Contains(w.Body.String(), b.token) {
		t.Fatalf("canceled request returned HTTP %d", w.Code)
	}
	if b.code == "" {
		t.Fatal("a canceled request consumed an invitation")
	}
}

type cancelOnPair struct {
	*testBackend
	cancel context.CancelFunc
}

func (b cancelOnPair) Pair(ctx context.Context, code string) (PairResponse, error) {
	defer b.cancel()
	return b.testBackend.Pair(ctx, code)
}

func TestCanceledDuringPairingDoesNotSendToken(t *testing.T) {
	t.Parallel()
	const addr = "127.0.0.1:17643"
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	b := cancelOnPair{&testBackend{code: NewToken(), token: NewToken()}, cancel}
	body := fmt.Sprintf(`{"code":%q}`, b.code)
	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://"+addr+PairPath, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler(addr, b).ServeHTTP(w, r)
	if w.Code != http.StatusServiceUnavailable || strings.Contains(w.Body.String(), b.token) {
		t.Fatalf("canceled request returned HTTP %d", w.Code)
	}
}
