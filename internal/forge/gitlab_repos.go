package forge

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// Repos lists the projects the token's user is a member of, most
// recently active first.
func (g GitLab) Repos(ctx context.Context) ([]Repo, error) {
	var out []Repo

	page := 1
	for page != 0 {
		data, h, err := send(ctx, http.MethodGet,
			g.url("/projects?membership=true&archived=false&order_by=last_activity_at&per_page=100&page="+strconv.Itoa(page)), g.header(), nil, 8<<20)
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
			if len(out) == maxRepos {
				return out, nil
			}
		}

		page, err = nextPage(page, h.Get("X-Next-Page"))
		if err != nil {
			return nil, err
		}
	}

	return out, nil
}

// nextPage only accepts forward page numbers from GitLab's X-Next-Page.
func nextPage(current int, header string) (int, error) {
	if header == "" {
		return 0, nil
	}

	next, err := strconv.Atoi(header)
	if err != nil || next <= current {
		return 0, errors.New("invalid GitLab page number")
	}

	return next, nil
}

// Detect reads the app's IDs from the project's Xcode project or
// giode.toml.
func (g GitLab) Detect(ctx context.Context, r Repo) (Detected, error) {
	if r.DefaultBranch == "" {
		return Detected{}, nil // an empty project
	}

	base := "/projects/" + url.PathEscape(r.Path) + "/repository"

	var paths []string

	page := 1
	for n := 0; page != 0 && n < 20; n++ {
		var entries []struct {
			Path string `json:"path"`
			Type string `json:"type"`
		}

		data, h, err := send(ctx, http.MethodGet, g.url(base+"/tree?recursive=true&per_page=100&ref="+url.QueryEscape(r.DefaultBranch)+"&page="+strconv.Itoa(page)), g.header(), nil, 8<<20)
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

		page, err = nextPage(page, h.Get("X-Next-Page"))
		if err != nil {
			return Detected{}, err
		}
	}

	return detect(paths, func(p string) ([]byte, error) {
		data, _, err := send(ctx, http.MethodGet, g.url(base+"/files/"+url.PathEscape(p)+"/raw?ref="+url.QueryEscape(r.DefaultBranch)), g.header(), nil, 8<<20)
		return data, err
	})
}
