package forge

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

const samplePbx = `
		buildSettings = {
			DEVELOPMENT_TEAM = 7QX2K9LM4P;
			PRODUCT_BUNDLE_IDENTIFIER = com.driftwood.ios;
		};
		buildSettings = {
			DEVELOPMENT_TEAM = 7QX2K9LM4P;
			PRODUCT_BUNDLE_IDENTIFIER = "com.driftwood.ios.widget";
		};
		buildSettings = {
			PRODUCT_BUNDLE_IDENTIFIER = com.driftwood.iosTests;
		};
		buildSettings = {
			PRODUCT_BUNDLE_IDENTIFIER = "$(BASE_ID).share";
		};
`

func TestParsePbxproj(t *testing.T) {
	t.Parallel()

	d := parsePbxproj([]byte(samplePbx))
	if d.BundleID != "com.driftwood.ios" || d.TeamID != "7QX2K9LM4P" {
		t.Fatalf("got %+v", d)
	}
}

func TestParseGiodeToml(t *testing.T) {
	t.Parallel()

	d := parseGiodeToml([]byte("[app]\nname = \"Coffer\"\nid = \"com.coffer.vault\"\n\n[macos]\nid = \"other\"\n"))
	if d.Name != "Coffer" || d.BundleID != "com.coffer.vault" {
		t.Fatalf("got %+v", d)
	}
}

func TestGitHubReposAndDetect(t *testing.T) {
	t.Parallel()

	var srv *httptest.Server

	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		switch {
		case r.URL.Path == "/user/repos" && r.URL.Query().Get("page") == "":
			w.Header().Set("Link", `<`+srv.URL+`/user/repos?page=2>; rel="next"`)
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"full_name": "acme/ios", "name": "ios", "default_branch": "main", "private": true},
				{"full_name": "acme/old", "name": "old", "archived": true},
			})
		case r.URL.Path == "/user/repos":
			_ = json.NewEncoder(w).Encode([]map[string]any{{"full_name": "acme/site", "name": "site", "default_branch": "main"}})
		case r.URL.Path == "/repos/acme/ios/git/trees/main":
			_ = json.NewEncoder(w).Encode(map[string]any{"tree": []map[string]string{
				{"path": "Pods/Pods.xcodeproj/project.pbxproj", "type": "blob"},
				{"path": "App/Driftwood.xcodeproj/project.pbxproj", "type": "blob"},
				{"path": "README.md", "type": "blob"},
			}})
		case r.URL.Path == "/repos/acme/ios/contents/App/Driftwood.xcodeproj/project.pbxproj":
			if r.Header.Get("Accept") != "application/vnd.github.raw" || r.URL.Query().Get("ref") != "main" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			_, _ = w.Write([]byte(samplePbx))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	gh := GitHub{Token: "tok", BaseURL: srv.URL}

	repos, err := gh.Repos(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if len(repos) != 2 || repos[0].Path != "acme/ios" || !repos[0].Private || repos[1].Path != "acme/site" {
		t.Fatalf("repos %+v", repos)
	}

	d, err := gh.Detect(context.Background(), repos[0])
	if err != nil {
		t.Fatal(err)
	}

	if d.BundleID != "com.driftwood.ios" || d.TeamID != "7QX2K9LM4P" || d.Name != "Driftwood" {
		t.Fatalf("detected %+v", d)
	}
}

func TestGitLabRepos(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Private-Token") != "tok" || r.URL.Path != "/api/v4/projects" {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		if r.URL.Query().Get("page") == "1" {
			w.Header().Set("X-Next-Page", "2")
			_ = json.NewEncoder(w).Encode([]map[string]any{{"path_with_namespace": "grp/sub/app", "name": "app", "visibility": "private", "default_branch": "main"}})

			return
		}

		_ = json.NewEncoder(w).Encode([]map[string]any{{"path_with_namespace": "grp/web", "name": "web", "visibility": "public"}})
	}))
	defer srv.Close()

	repos, err := GitLab{Token: "tok", BaseURL: srv.URL}.Repos(context.Background())
	if err != nil || len(repos) != 2 || repos[0].Path != "grp/sub/app" || !repos[0].Private || repos[1].Private {
		t.Fatalf("repos %+v, %v", repos, err)
	}
}

func TestIsTestID(t *testing.T) {
	t.Parallel()

	for id, want := range map[string]bool{
		"com.acme.app.tests":   true,
		"com.acme.appUITests":  true,
		"com.acme.AppTest":     true,
		"com.greatest.app":     false,
		"com.contest.ios":      false,
		"com.acme.testflight1": false,
	} {
		if got := isTestID(id); got != want {
			t.Errorf("isTestID(%q) = %v", id, got)
		}
	}
}

func TestGitHubDetectSkipsEmptyRepositories(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s", r.URL)
	}))
	defer srv.Close()

	d, err := GitHub{Token: "tok", BaseURL: srv.URL}.Detect(context.Background(), Repo{Path: "acme/empty"})
	if err != nil || d != (Detected{}) {
		t.Fatalf("Detect = %+v, %v", d, err)
	}
}
