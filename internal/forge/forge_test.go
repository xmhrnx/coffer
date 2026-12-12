package forge

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"golang.org/x/crypto/nacl/box"
)

func TestGitHubPushEncryptsForTheRepo(t *testing.T) {
	t.Parallel()

	pub, priv, _ := box.GenerateKey(rand.Reader)

	var mu sync.Mutex

	got := map[string]string{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/repos/acme/app/actions/secrets/public-key":
			_ = json.NewEncoder(w).Encode(map[string]string{"key_id": "k1", "key": base64.StdEncoding.EncodeToString(pub[:])})
		case r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/repos/acme/app/actions/secrets/"):
			var body struct{ EncryptedValue, KeyID string }

			_ = json.NewDecoder(r.Body).Decode(&struct {
				E *string `json:"encrypted_value"`
				K *string `json:"key_id"`
			}{&body.EncryptedValue, &body.KeyID})
			sealed, _ := base64.StdEncoding.DecodeString(body.EncryptedValue)

			plain, ok := box.OpenAnonymous(nil, sealed, pub, priv)
			if !ok || body.KeyID != "k1" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			mu.Lock()
			got[strings.TrimPrefix(r.URL.Path, "/repos/acme/app/actions/secrets/")] = string(plain)
			mu.Unlock()
			w.WriteHeader(http.StatusCreated)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	gh := GitHub{Token: "tok", BaseURL: srv.URL}
	want := map[string]string{"P12_PASSWORD": "s3cret", "APPLE_TEAM_ID": "ABCDE12345"}
	calls := 0

	if err := gh.Push(context.Background(), "acme/app", want, func(int, int) { calls++ }); err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 || got["P12_PASSWORD"] != "s3cret" || calls != 2 {
		t.Fatalf("got %v, %d progress calls", got, calls)
	}

	if err := (GitHub{Token: "bad", BaseURL: srv.URL}).Push(context.Background(), "acme/app", want, nil); err == nil {
		t.Fatal("bad token accepted")
	}
}

func TestGitLabPushCreatesMissingVariables(t *testing.T) {
	t.Parallel()

	existing := map[string]bool{"OLD": true}

	var methods []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Private-Token") != "tok" || !strings.HasPrefix(r.URL.EscapedPath(), "/api/v4/projects/acme%2Fapp/variables") {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		var body map[string]any

		_ = json.NewDecoder(r.Body).Decode(&body)

		key, _ := body["key"].(string)

		methods = append(methods, r.Method+" "+key)
		if r.Method == http.MethodPut && !existing[key] {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	gl := GitLab{Token: "tok", BaseURL: srv.URL}
	if err := gl.Push(context.Background(), "acme/app", map[string]string{"OLD": "a", "NEW": "b"}, nil); err != nil {
		t.Fatal(err)
	}

	want := "PUT NEW,POST NEW,PUT OLD"
	if strings.Join(methods, ",") != want {
		t.Fatalf("calls %v", methods)
	}
}

func TestCheckURL(t *testing.T) {
	t.Parallel()

	for raw, ok := range map[string]bool{
		"https://gitlab.example.com":           true,
		"https://user:pass@gitlab.example.com": false,
		"https://:443":                         false,
		"http://127.0.0.1:8080":                true,
		"http://localhost":                     true,
		"http://gitlab.example.com":            false,
		"ftp://gitlab.example.com":             false,
		"gitlab.example.com":                   false,
	} {
		if err := CheckURL(raw); (err == nil) != ok {
			t.Errorf("CheckURL(%q) = %v", raw, err)
		}
	}
}

func TestSendRefusesRedirectToAnotherHost(t *testing.T) {
	t.Parallel()

	var leaked bool

	other := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		leaked = r.Header.Get("Private-Token") != ""
	}))
	defer other.Close()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, strings.Replace(other.URL, "127.0.0.1", "localhost", 1)+"/steal", http.StatusFound)
	}))
	defer srv.Close()

	_, err := GitLab{Token: "tok", BaseURL: srv.URL}.User(context.Background())
	if err == nil || leaked {
		t.Fatalf("err = %v, leaked = %v; want the redirect refused", err, leaked)
	}
}

func TestPushRefusesUnsafeNames(t *testing.T) {
	t.Parallel()

	var calls int

	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ }))
	defer srv.Close()

	err := GitLab{Token: "tok", BaseURL: srv.URL}.Push(context.Background(), "acme/app", map[string]string{"../../hooks": "x"}, nil)
	if err == nil || calls != 0 {
		t.Fatalf("err = %v after %d calls; want a refusal before any request", err, calls)
	}
}

func TestSendRefusesOversizedReplies(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(bytes.Repeat([]byte("x"), 100))
	}))
	defer srv.Close()

	if _, _, err := send(context.Background(), http.MethodGet, srv.URL, nil, nil, 50); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v, want ErrTooLarge", err)
	}
}

func TestAPIErrorFlattensGitLabMessages(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"message":{"key":["has already been taken"]}}`))
	}))
	defer srv.Close()

	_, err := GitLab{Token: "tok", BaseURL: srv.URL}.User(context.Background())
	if err == nil || !strings.Contains(err.Error(), "key has already been taken") {
		t.Fatalf("err = %v", err)
	}
}
