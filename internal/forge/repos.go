package forge

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Repo is a repository or project the token can see.
type Repo struct {
	Path          string // "owner/name", or GitLab's "group/sub/project"
	Name          string
	Description   string
	Private       bool
	DefaultBranch string
	Updated       time.Time
}

// Detected is what a repository's own files say about the app in it.
type Detected struct {
	Name     string // the product name, if a project file has one
	BundleID string
	TeamID   string
}

// Lister lists the repositories a token can see and reads an app's IDs
// from one.
type Lister interface {
	Repos(ctx context.Context) ([]Repo, error)
	Detect(ctx context.Context, r Repo) (Detected, error)
}

// maxRepos caps a listing; tokens for large organizations see thousands.
const maxRepos = 1000

// Repos lists the repositories the token can see, most recently pushed
// first.
func (g GitHub) Repos(ctx context.Context) ([]Repo, error) {
	var out []Repo

	next := g.url("/user/repos?per_page=100&sort=pushed&affiliation=owner,collaborator,organization_member")
	for next != "" && len(out) < maxRepos {
		data, h, err := send(ctx, http.MethodGet, next, g.header(), nil, 8<<20)
		if err != nil {
			return nil, err
		}

		var page []struct {
			FullName      string    `json:"full_name"`
			Name          string    `json:"name"`
			Description   string    `json:"description"`
			Private       bool      `json:"private"`
			DefaultBranch string    `json:"default_branch"`
			PushedAt      time.Time `json:"pushed_at"`
			Archived      bool      `json:"archived"`
		}
		if err := json.Unmarshal(data, &page); err != nil {
			return nil, err
		}

		for _, r := range page {
			if r.Archived {
				continue
			}

			out = append(out, Repo{
				Path: r.FullName, Name: r.Name, Description: r.Description, Private: r.Private,
				DefaultBranch: r.DefaultBranch, Updated: r.PushedAt,
			})
		}

		next = nextLink(h.Get("Link"))
	}

	return out, nil
}

var linkNext = regexp.MustCompile(`<([^>]+)>;\s*rel="next"`)

func nextLink(h string) string {
	if m := linkNext.FindStringSubmatch(h); m != nil {
		return m[1]
	}

	return ""
}

// Detect reads the app's IDs from the repository's Xcode project or
// giode.toml.
func (g GitHub) Detect(ctx context.Context, r Repo) (Detected, error) {
	if r.DefaultBranch == "" {
		return Detected{}, nil // an empty repository
	}

	ref := url.PathEscape(r.DefaultBranch)

	var tree struct {
		Tree []struct {
			Path string `json:"path"`
			Type string `json:"type"`
		} `json:"tree"`
	}

	data, _, err := send(ctx, http.MethodGet, g.url("/repos/"+r.Path+"/git/trees/"+ref+"?recursive=1"), g.header(), nil, 32<<20)
	if err != nil {
		return Detected{}, err
	}

	if err := json.Unmarshal(data, &tree); err != nil {
		return Detected{}, fmt.Errorf("read the file list: %w", err)
	}

	paths := make([]string, 0, len(tree.Tree))
	for _, e := range tree.Tree {
		if e.Type == "blob" {
			paths = append(paths, e.Path)
		}
	}

	h := g.header()
	h.Set("Accept", "application/vnd.github.raw")

	return detect(paths, func(p string) ([]byte, error) {
		data, _, err := send(ctx, http.MethodGet, g.url("/repos/"+r.Path+"/contents/"+escapePath(p)+"?ref="+url.QueryEscape(r.DefaultBranch)), h, nil, 8<<20)
		return data, err
	})
}

func escapePath(p string) string {
	parts := strings.Split(p, "/")
	for i, s := range parts {
		parts[i] = url.PathEscape(s)
	}

	return strings.Join(parts, "/")
}

// Repos lists the projects the token's user is a member of, most
// recently active first.
func (g GitLab) Repos(ctx context.Context) ([]Repo, error) {
	var out []Repo

	page := "1"
	for page != "" && len(out) < maxRepos {
		data, h, err := send(ctx, http.MethodGet,
			g.url("/projects?membership=true&archived=false&order_by=last_activity_at&per_page=100&page="+page), g.header(), nil, 8<<20)
		if err != nil {
			return nil, err
		}

		var list []struct {
			PathWithNamespace string    `json:"path_with_namespace"`
			Name              string    `json:"name"`
			Description       string    `json:"description"`
			Visibility        string    `json:"visibility"`
			DefaultBranch     string    `json:"default_branch"`
			LastActivityAt    time.Time `json:"last_activity_at"`
		}
		if err := json.Unmarshal(data, &list); err != nil {
			return nil, err
		}

		for _, p := range list {
			out = append(out, Repo{
				Path: p.PathWithNamespace, Name: p.Name, Description: p.Description,
				Private: p.Visibility != "public", DefaultBranch: p.DefaultBranch, Updated: p.LastActivityAt,
			})
		}

		page = h.Get("X-Next-Page")
	}

	return out, nil
}

// Detect reads the app's IDs from the project's Xcode project or
// giode.toml.
func (g GitLab) Detect(ctx context.Context, r Repo) (Detected, error) {
	if r.DefaultBranch == "" {
		return Detected{}, nil // an empty project
	}

	base := "/projects/" + url.PathEscape(r.Path) + "/repository"

	var paths []string

	page := "1"
	for n := 0; page != "" && n < 20; n++ {
		var entries []struct {
			Path string `json:"path"`
			Type string `json:"type"`
		}

		data, h, err := send(ctx, http.MethodGet, g.url(base+"/tree?recursive=true&per_page=100&ref="+url.QueryEscape(r.DefaultBranch)+"&page="+page), g.header(), nil, 8<<20)
		if err != nil {
			return Detected{}, err
		}

		if err := json.Unmarshal(data, &entries); err != nil {
			return Detected{}, err
		}

		for _, e := range entries {
			if e.Type == "blob" {
				paths = append(paths, e.Path)
			}
		}

		page = h.Get("X-Next-Page")
	}

	return detect(paths, func(p string) ([]byte, error) {
		data, _, err := send(ctx, http.MethodGet, g.url(base+"/files/"+url.PathEscape(p)+"/raw?ref="+url.QueryEscape(r.DefaultBranch)), g.header(), nil, 8<<20)
		return data, err
	})
}

// detect picks the files that name the app among paths and reads its
// IDs from them with read: a giode.toml at the top, else the Xcode
// project nearest the top.
func detect(paths []string, read func(string) ([]byte, error)) (Detected, error) {
	var (
		toml     string
		projects []string
	)

	for _, p := range paths {
		switch {
		case p == "giode.toml":
			toml = p
		case strings.HasSuffix(p, ".xcodeproj/project.pbxproj") && !vendored(p):
			projects = append(projects, p)
		}
	}

	var d Detected

	if toml != "" {
		data, err := read(toml)
		if err != nil {
			return d, err
		}

		d = parseGiodeToml(data)
		if d.BundleID != "" {
			return d, nil
		}
	}

	if len(projects) == 0 {
		return d, nil
	}

	sort.Slice(projects, func(i, j int) bool {
		if di, dj := strings.Count(projects[i], "/"), strings.Count(projects[j], "/"); di != dj {
			return di < dj
		}

		return projects[i] < projects[j]
	})

	data, err := read(projects[0])
	if err != nil {
		return d, err
	}

	px := parsePbxproj(data)
	if px.Name == "" {
		px.Name = strings.TrimSuffix(path.Base(path.Dir(projects[0])), ".xcodeproj")
	}

	return px, nil
}

// vendored reports whether p is inside a dependency folder.
func vendored(p string) bool {
	for _, dir := range []string{"Pods/", "Carthage/", "node_modules/", ".build/", "SourcePackages/", "vendor/"} {
		if strings.HasPrefix(p, dir) || strings.Contains(p, "/"+dir) {
			return true
		}
	}

	return false
}

var (
	pbxBundle = regexp.MustCompile(`PRODUCT_BUNDLE_IDENTIFIER = "?([^";\s]+)"?;`)
	pbxTeam   = regexp.MustCompile(`DEVELOPMENT_TEAM = "?([A-Z0-9]{10})"?;`)
	tomlKey   = regexp.MustCompile(`(?m)^\s*(id|name)\s*=\s*"([^"]*)"`)
)

// isTestID reports whether id is a test target's, as in
// com.acme.app.tests or com.acme.appUITests, but not com.greatest.app.
func isTestID(id string) bool {
	last := strings.ToLower(id[strings.LastIndex(id, ".")+1:])
	return strings.HasSuffix(last, "tests") || strings.HasSuffix(last, "test")
}

// parsePbxproj takes the bundle ID most build settings use, leaving out
// test and extension targets' and unexpanded ones, and the team ID.
func parsePbxproj(data []byte) Detected {
	var d Detected

	counts := map[string]int{}

	for _, m := range pbxBundle.FindAllSubmatch(data, -1) {
		id := string(m[1])
		if strings.Contains(id, "$") || isTestID(id) {
			continue
		}

		counts[id]++
	}
	// The app's ID is usually the shortest: extensions add a suffix.
	for id, n := range counts {
		switch {
		case d.BundleID == "",
			len(id) < len(d.BundleID),
			len(id) == len(d.BundleID) && n > counts[d.BundleID],
			len(id) == len(d.BundleID) && n == counts[d.BundleID] && id < d.BundleID:
			d.BundleID = id
		}
	}

	teams := map[string]int{}
	for _, m := range pbxTeam.FindAllSubmatch(data, -1) {
		teams[string(m[1])]++
	}

	for t, n := range teams {
		if n > teams[d.TeamID] || (n == teams[d.TeamID] && t < d.TeamID) {
			d.TeamID = t
		}
	}

	return d
}

// parseGiodeToml reads the [app] table's id and name.
func parseGiodeToml(data []byte) Detected {
	var d Detected

	section := ""

	for line := range strings.SplitSeq(string(data), "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "[") {
			section = strings.Trim(t, "[] ")
			continue
		}

		if section != "app" {
			continue
		}

		if m := tomlKey.FindStringSubmatch(t); m != nil {
			v, err := strconv.Unquote(`"` + m[2] + `"`)
			if err != nil {
				v = m[2]
			}

			if m[1] == "id" {
				d.BundleID = v
			} else {
				d.Name = v
			}
		}
	}

	return d
}
