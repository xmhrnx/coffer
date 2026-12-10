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
}

func (b *testBackend) Pair(_ context.Context, code string) (PairResponse, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if code != b.code {
		return PairResponse{}, ErrInvite
	}
	b.code = ""
	return PairResponse{Token: b.token}, nil
}

func (b *testBackend) Values(_ context.Context, token string, req ValuesRequest) (vault.OrchardBundle, error) {
	return b.data.OrchardValues(token, req.OrchardProject, req.Names, req.Assets)
}

func (b *testBackend) Lookup(_ context.Context, token string, req vault.OrchardProject) (vault.OrchardLookup, error) {
	return b.data.LookupOrchard(token, req)
}

func TestLocalTLSProtocol(t *testing.T) {
	t.Parallel()
	a := &vault.App{ID: "app", Name: "Fixture", GitHubRepo: "example/app", Secrets: []*vault.CISecret{
		{ID: "pw", Name: "STORE_PASSWORD", Source: vault.SourceText, Value: "fixture password"},
	}, Items: []*vault.Item{{ID: "jks", Kind: vault.KindFile, Data: []byte("fake keystore")}}}
	sp := &vault.Space{ID: "space", Apps: []*vault.App{a}}
	cfg, err := NewIdentity()
	if err != nil {
		t.Fatal(err)
	}
	code, token := NewToken(), NewToken()
	digest := sha256.Sum256([]byte(token))
	cfg.Digest = &digest
	b := &testBackend{code: code, token: token, data: &vault.Data{Spaces: []*vault.Space{sp}, Orchard: cfg}}
	server, err := start(t.Context(), "127.0.0.1:0", cfg, b)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(server.Close)
	i := server.Invitation(code)
	const prefix = "coffer-orchard-v2."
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
	if err := json.Unmarshal(post(PairPath, "", "", pairBody, http.StatusOK), &pair); err != nil || pair.Token != token {
		t.Fatal("pairing response is not usable")
	}
	post(PairPath, "", "", pairBody, http.StatusUnauthorized)

	project := `{"repository":"github.com/example/app"}`
	post(LookupPath, "", "", project, http.StatusUnauthorized)
	var lookup vault.OrchardLookup
	metadata := post(LookupPath, pair.Token, "", project, http.StatusOK)
	if err := json.Unmarshal(metadata, &lookup); err != nil || lookup.App != "Fixture" ||
		len(lookup.Assets) != 1 || lookup.Assets[0].ID != "jks" || bytes.Contains(metadata, []byte("fixture password")) {
		t.Fatal("lookup failed or returned credential material")
	}
	good := `{"repository":"github.com/example/app","assets":["jks"],"names":["STORE_PASSWORD"]}`
	post(ValuesPath, "", "", good, http.StatusUnauthorized)
	post(ValuesPath, NewToken(), "", good, http.StatusUnauthorized)
	post(ValuesPath, pair.Token, "https://example.com", good, http.StatusForbidden)
	post(ValuesPath, pair.Token, "", `{"repository":"github.com/example/other","assets":["jks"]}`, http.StatusNotFound)
	denied := post(ValuesPath, pair.Token, "", `{"repository":"github.com/example/app","assets":["jks","missing"]}`, http.StatusConflict)
	if bytes.Contains(denied, []byte(base64.StdEncoding.EncodeToString([]byte("fake keystore")))) {
		t.Fatal("an incomplete batch partially succeeded")
	}
	post(ValuesPath, pair.Token, "", `{"repository":"github.com/example/app","assets":["jks","jks"]}`, http.StatusBadRequest)
	var values vault.OrchardBundle
	content := post(ValuesPath, pair.Token, "", good, http.StatusOK)
	if err := json.Unmarshal(content, &values); err != nil || len(values.Assets) != 1 ||
		!bytes.Equal(values.Assets["jks"].Data, []byte("fake keystore")) || values.Values["STORE_PASSWORD"] != "fixture password" {
		t.Fatal("did not receive just the requested signing data")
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
		if _, err := vault.OrchardRepository(input); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
	for input, want := range map[string]string{
		"GitHub.com/Owner/App.git":            "github.com/owner/app",
		"Code.example.com/Group/Team/App":     "code.example.com/Group/Team/App",
		"Code.example.com:08443/Team/App.git": "code.example.com:8443/Team/App",
	} {
		if got, err := vault.OrchardRepository(input); got != want || err != nil {
			t.Errorf("Repository(%q) = %q, %v", input, got, err)
		}
	}
}
