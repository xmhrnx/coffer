package orchard

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"coffer/internal/vault"
)

type testBackend struct{ data *vault.Data }

func (b *testBackend) Values(_ context.Context, req ValuesRequest) (vault.OrchardBundle, error) {
	return b.data.OrchardValues(req.OrchardProject, req.Names, req.Assets)
}

func (b *testBackend) Lookup(_ context.Context, req vault.OrchardProject) (vault.OrchardLookup, error) {
	return b.data.LookupOrchard(req)
}

func TestVerifiedSocketProtocol(t *testing.T) {
	t.Parallel()
	a := &vault.App{ID: "app", Name: "Fixture", GitHubRepo: "example/app", Secrets: []*vault.CISecret{
		{ID: "pw", Name: "STORE_PASSWORD", Source: vault.SourceText, Value: "fixture password"},
	}, Items: []*vault.Item{{ID: "jks", Kind: vault.KindFile, Data: []byte("fake keystore")}}}
	sp := &vault.Space{ID: "space", Apps: []*vault.App{a}}
	b := &testBackend{data: &vault.Data{Spaces: []*vault.Space{sp}}}
	path := filepath.Join(t.TempDir(), "api.sock")
	server, err := start(t.Context(), path, b, func(_ net.Conn, name string) error {
		if name != "Orchard" {
			return errors.New("wrong app")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(server.Close)
	request := func(path, auth, origin, body string) *http.Request {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://"+Host+path, strings.NewReader(body))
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
	client := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", path)
	}}}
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

	post("/v2/pair", "", "", "{}", http.StatusNotFound)
	post(StatusPath, "", "", "{}", http.StatusOK)
	post(LookupPath, NewImportID(), "", "{}", http.StatusForbidden)
	post(StoreKeystorePath, "", "https://example.com", "{}", http.StatusForbidden)
	project := `{"repository":"github.com/example/app"}`
	var lookup vault.OrchardLookup
	metadata := post(LookupPath, "", "", project, http.StatusOK)
	if err := json.Unmarshal(metadata, &lookup); err != nil || lookup.App != "Fixture" ||
		len(lookup.Assets) != 1 || lookup.Assets[0].ID != "jks" || bytes.Contains(metadata, []byte("fixture password")) {
		t.Fatal("lookup failed or returned credential material")
	}
	good := `{"repository":"github.com/example/app","assets":["jks"],"names":["STORE_PASSWORD"]}`
	post(ValuesPath, NewImportID(), "", good, http.StatusForbidden)
	post(ValuesPath, "", "https://example.com", good, http.StatusForbidden)
	post(ValuesPath, "", "", `{"repository":"github.com/example/other","assets":["jks"]}`, http.StatusNotFound)
	denied := post(ValuesPath, "", "", `{"repository":"github.com/example/app","assets":["jks","missing"]}`, http.StatusConflict)
	if bytes.Contains(denied, []byte(base64.StdEncoding.EncodeToString([]byte("fake keystore")))) {
		t.Fatal("an incomplete batch partially succeeded")
	}
	post(ValuesPath, "", "", `{"repository":"github.com/example/app","assets":["jks","jks"]}`, http.StatusBadRequest)
	var values vault.OrchardBundle
	content := post(ValuesPath, "", "", good, http.StatusOK)
	if err := json.Unmarshal(content, &values); err != nil || len(values.Assets) != 1 ||
		!bytes.Equal(values.Assets["jks"].Data, []byte("fake keystore")) || values.Values["STORE_PASSWORD"] != "fixture password" {
		t.Fatal("did not receive just the requested signing data")
	}
	server.Close()
	if res, err := client.Do(request(ValuesPath, "", "", good)); err == nil {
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
