package orchard

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"coffer/internal/vault"
)

type testBackend struct {
	mu          sync.Mutex
	code, token string
	data        *vault.Data
	repository  string
}

func (b *testBackend) Pair(_ context.Context, code string) (PairResponse, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if code != b.code {
		return PairResponse{}, ErrInvite
	}
	b.code = ""
	return PairResponse{Repository: b.repository, Token: b.token, Names: []string{"KEYSTORE"}}, nil
}

func (b *testBackend) Values(_ context.Context, token string, req ValuesRequest) (vault.OrchardBundle, error) {
	return b.data.OrchardValues(req.Repository, token, req.Names)
}

func TestLocalTLSProtocol(t *testing.T) {
	t.Parallel()
	const repo = "github.com/example/app"
	a := &vault.App{ID: "app", Secrets: []*vault.CISecret{{ID: "file", Name: "KEYSTORE", Source: vault.SourceBase64, ItemID: "jks"}, {ID: "secret", Name: "DENIED", Source: vault.SourceText, Value: "private"}}, Items: []*vault.Item{{ID: "jks", Kind: vault.KindFile, Data: []byte("fake keystore")}}}
	sp := &vault.Space{ID: "space", Apps: []*vault.App{a}}
	cfg, err := NewIdentity()
	if err != nil {
		t.Fatal(err)
	}
	code, token := NewToken(), NewToken()
	cfg.Grants = map[string]vault.OrchardGrant{repo: {
		SpaceID: sp.ID, AppID: a.ID, Digest: sha256.Sum256([]byte(token)), Allowed: map[string]string{"KEYSTORE": "file"},
	}}
	b := &testBackend{code: code, token: token, data: &vault.Data{Spaces: []*vault.Space{sp}, Orchard: cfg}, repository: repo}
	server, err := start(t.Context(), "127.0.0.1:0", cfg, b)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(server.Close)
	i := server.Invitation(code, repo)
	const prefix = "coffer-orchard-v1."
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(i.Encode(), prefix))
	if err != nil {
		t.Fatal(err)
	}
	var invite Invitation
	if err := json.Unmarshal(raw, &invite); err != nil || invite != i {
		t.Fatalf("could not decode invitation: %v", err)
	}

	certDER, err := base64.RawURLEncoding.DecodeString(invite.Certificate)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(certDER)
	if err != nil {
		t.Fatal(err)
	}
	request := func(path, auth, origin, body string) *http.Request {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, invite.Endpoint+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if auth != "" {
			req.Header.Set("Authorization", "Bearer "+auth)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		return req
	}
	unpinned := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{
		RootCAs: x509.NewCertPool(), MinVersion: tls.VersionTLS13,
	}}}
	if r, err := unpinned.Do(request(PairPath, "", "", fmt.Sprintf(`{"code":%q}`, code))); err == nil {
		r.Body.Close()
		t.Fatal("untrusted identity was accepted")
	}
	pins := x509.NewCertPool()
	pins.AddCert(cert)
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pins, MinVersion: tls.VersionTLS13}}
	t.Cleanup(transport.CloseIdleConnections)
	client := &http.Client{Transport: transport}
	post := func(path, auth, origin, body string, status int) []byte {
		t.Helper()
		res, err := client.Do(request(path, auth, origin, body))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != status || res.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("unexpected response: status %d, read error %v", res.StatusCode, err)
		}
		return data
	}

	badCode := fmt.Sprintf(`{"code":%q}`, NewToken())
	post(PairPath, "", "", badCode, http.StatusUnauthorized)
	pairBody := fmt.Sprintf(`{"code":%q}`, invite.Code)
	var pair PairResponse
	if err := json.Unmarshal(post(PairPath, "", "", pairBody, http.StatusOK), &pair); err != nil || pair.Token != token || pair.Repository != repo {
		t.Fatal("pairing response is not usable")
	}
	post(PairPath, "", "", pairBody, http.StatusUnauthorized)

	good := `{"repository":"github.com/example/app","names":["KEYSTORE"]}`
	post(ValuesPath, "", "", good, http.StatusUnauthorized)
	post(ValuesPath, NewToken(), "", good, http.StatusUnauthorized)
	post(ValuesPath, pair.Token, "https://example.com", good, http.StatusForbidden)
	post(ValuesPath, pair.Token, "", `{"repository":"github.com/example/other","names":["KEYSTORE"]}`, http.StatusUnauthorized)
	denied := post(ValuesPath, pair.Token, "", `{"repository":"github.com/example/app","names":["KEYSTORE","DENIED"]}`, http.StatusUnauthorized)
	if bytes.Contains(denied, []byte("KEYSTORE")) {
		t.Fatal("an unauthorized batch partially succeeded")
	}
	post(ValuesPath, pair.Token, "", `{"repository":"github.com/example/app","names":["KEYSTORE","KEYSTORE"]}`, http.StatusBadRequest)
	var values vault.OrchardBundle
	content := post(ValuesPath, pair.Token, "", good, http.StatusOK)
	if err := json.Unmarshal(content, &values); err != nil || len(values.Values) != 1 ||
		values.Values["KEYSTORE"] != base64.StdEncoding.EncodeToString([]byte("fake keystore")) {
		t.Fatal("did not receive the approved keystore")
	}
	server.Close()
	if res, err := client.Do(request(ValuesPath, pair.Token, "", good)); err == nil {
		res.Body.Close()
		t.Fatal("credentials remained reachable after server close")
	}
}

func TestRepository(t *testing.T) {
	t.Parallel()
	for _, input := range []string{"https://github.com/owner/repo", "localhost/me/app", "gitlab.com/me/../repo", "gitlab.com/me/app?token=1", "gitlab.com:65536/me/app", "me/app", "github.com/me/%2e%2e"} {
		if _, err := Repository(input); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
	for input, want := range map[string]string{
		"GitHub.com/Owner/App.git":            "github.com/owner/app",
		"Code.example.com/Group/Team/App":     "code.example.com/Group/Team/App",
		"Code.example.com:08443/Team/App.git": "code.example.com:8443/Team/App",
	} {
		if got, err := Repository(input); got != want || err != nil {
			t.Errorf("Repository(%q) = %q, %v", input, got, err)
		}
	}
}
