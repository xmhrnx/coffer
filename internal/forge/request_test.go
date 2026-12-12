package forge

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGitHubPaginationStaysOnAPIOrigin(t *testing.T) {
	t.Parallel()

	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("repository listing contacted a different origin")
	}))
	defer other.Close()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Link", "<"+other.URL+"/user/repos?page=2>; rel=\"next\"")
		fmt.Fprint(w, "[]")
	}))
	defer srv.Close()

	if _, err := (GitHub{Token: "fixture", BaseURL: srv.URL}).Repos(t.Context()); err == nil {
		t.Fatal("accepted an off-site next page")
	}
}

func TestPushDoesNotFollowRedirectToReadOnlyEndpoint(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}

		t.Error("followed a write redirect as a GET")
	}))
	defer srv.Close()

	if err := (GitLab{BaseURL: srv.URL}).Push(t.Context(), "acme/app", map[string]string{"EXAMPLE": "fixture"}, nil); err == nil {
		t.Fatal("reported a redirected write as successful")
	}
}

func TestPushValidatesWholeBatchBeforeSending(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("started a request before validating all names")
	}))
	defer srv.Close()

	for _, service := range []Pusher{GitHub{BaseURL: srv.URL}, GitLab{BaseURL: srv.URL}} {
		values := map[string]string{"A": "first", "Z invalid": "last"}
		if err := service.Push(t.Context(), "acme/app", values, nil); err == nil {
			t.Errorf("%T accepted an invalid name", service)
		}
	}
}

func TestRepositoryListingRejectsRepeatedPages(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Next-Page", "1")
		w.Header().Set("Link", "</user/repos?page=2>; rel=\"next\"")
		fmt.Fprint(w, "[{}]")
	}))
	defer srv.Close()

	for _, service := range []Lister{GitHub{BaseURL: srv.URL}, GitLab{BaseURL: srv.URL}} {
		if _, err := service.Repos(t.Context()); err == nil {
			t.Errorf("%T accepted a repeating page", service)
		}
	}
}

func TestPushFollowsMethodPreservingRedirect(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/renamed" {
			http.Redirect(w, r, "/renamed", http.StatusTemporaryRedirect)
			return
		}

		if r.Method != http.MethodPut || r.Header.Get("Private-Token") != "fixture" || r.ContentLength == 0 {
			t.Error("redirect lost the method, token or body")
		}
	}))
	defer srv.Close()

	service := GitLab{BaseURL: srv.URL, Token: "fixture"}
	if err := service.Push(t.Context(), "acme/app", map[string]string{"EXAMPLE": "fixture"}, nil); err != nil {
		t.Fatal(err)
	}
}

func TestUserRequiresAccountName(t *testing.T) {
	t.Parallel()

	for _, reply := range []string{"", "{}", "null"} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(w, reply)
		}))

		for _, service := range []Pusher{GitHub{BaseURL: srv.URL}, GitLab{BaseURL: srv.URL}} {
			if _, err := service.User(t.Context()); err == nil {
				t.Errorf("%T accepted %q as a user response", service, reply)
			}
		}

		srv.Close()
	}
}
