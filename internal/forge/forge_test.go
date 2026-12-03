package forge

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"golang.org/x/crypto/nacl/box"
)

func TestGitHubPushEncryptsForTheRepo(t *testing.T) {
	pub, priv, _ := box.GenerateKey(rand.Reader)
	var mu sync.Mutex
	got := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch {
		case r.Method == "GET" && r.URL.Path == "/repos/acme/app/actions/secrets/public-key":
			json.NewEncoder(w).Encode(map[string]string{"key_id": "k1", "key": base64.StdEncoding.EncodeToString(pub[:])})
		case r.Method == "PUT" && strings.HasPrefix(r.URL.Path, "/repos/acme/app/actions/secrets/"):
			var body struct{ EncryptedValue, KeyID string }
			json.NewDecoder(r.Body).Decode(&struct {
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
	existing := map[string]bool{"OLD": true}
	var methods []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Private-Token") != "tok" || !strings.HasPrefix(r.URL.EscapedPath(), "/api/v4/projects/acme%2Fapp/variables") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		methods = append(methods, r.Method+" "+body["key"].(string))
		if r.Method == "PUT" && !existing[body["key"].(string)] {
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
