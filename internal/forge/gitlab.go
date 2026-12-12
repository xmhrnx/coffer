package forge

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// GitLab writes CI/CD variables with a token that has the api scope and
// at least the Maintainer role on the project.
type GitLab struct {
	Token   string
	BaseURL string // "" means https://gitlab.com
}

func (g GitLab) url(path string) string {
	base := strings.TrimSuffix(strings.TrimSpace(g.BaseURL), "/")
	if base == "" {
		base = "https://gitlab.com"
	}

	return base + "/api/v4" + path
}

func (g GitLab) header() http.Header {
	return http.Header{"Private-Token": {g.Token}}
}

// User returns the token's username.
func (g GitLab) User(ctx context.Context) (string, error) {
	var u struct {
		Username string `json:"username"`
	}
	if err := call(ctx, http.MethodGet, g.url("/user"), g.header(), nil, &u); err != nil {
		return "", err
	}

	if strings.TrimSpace(u.Username) == "" {
		return "", errors.New("GitLab did not return a username")
	}

	return u.Username, nil
}

// maskable matches values GitLab can mask in job logs.
var maskable = regexp.MustCompile(`^[A-Za-z0-9+/=@:.~_-]{8,}$`)

// Push creates or updates each variable, masked when GitLab allows it
// and never expanded, so "$" in a password stays as it is.
func (g GitLab) Push(ctx context.Context, project string, secrets map[string]string, progress func(done, total int)) error {
	project = strings.Trim(strings.TrimSpace(project), "/")
	if project == "" {
		return errors.New("set the app's GitLab project first")
	}

	names, err := secretNames(secrets)
	if err != nil {
		return err
	}

	base := "/projects/" + url.PathEscape(project) + "/variables"

	for i, name := range names {
		v := secrets[name]
		body := map[string]any{"key": name, "value": v, "masked": maskable.MatchString(v), "raw": true}
		err := call(ctx, http.MethodPut, g.url(base+"/"+url.PathEscape(name)), g.header(), body, nil)

		if ae, ok := errors.AsType[*apiError](err); ok && ae.Status == http.StatusNotFound {
			err = call(ctx, http.MethodPost, g.url(base), g.header(), body, nil)
		}

		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}

		if progress != nil {
			progress(i+1, len(names))
		}
	}

	return nil
}
