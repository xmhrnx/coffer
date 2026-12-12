package forge

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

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
