package vault

import (
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	repoHost = regexp.MustCompile(`^[a-zA-Z0-9-]+(\.[a-zA-Z0-9-]+)+$`)
	repoPart = regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)
)

// OrchardRepository canonicalizes a Git repository identity, not a URL.
func OrchardRepository(s string) (string, error) {
	s = strings.TrimSuffix(strings.TrimSuffix(strings.TrimSpace(s), "/"), ".git")
	host, path, ok := strings.Cut(s, "/")
	if !ok || len(s) > 512 {
		return "", errors.New("expected host/owner/name")
	}
	name, port, hasPort := strings.Cut(host, ":")
	if !repoHost.MatchString(name) {
		return "", errors.New("invalid repository host")
	}
	host = strings.ToLower(name)
	if hasPort {
		n, err := strconv.ParseUint(port, 10, 16)
		if err != nil || n == 0 {
			return "", errors.New("invalid repository port")
		}
		host += ":" + strconv.FormatUint(n, 10)
	}
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		return "", errors.New("expected host/owner/name")
	}
	for _, part := range parts {
		if part == "." || part == ".." || !repoPart.MatchString(part) {
			return "", errors.New("invalid repository path")
		}
	}
	if name := strings.ToLower(name); name == "github.com" {
		path = strings.ToLower(path)
	}
	return host + "/" + path, nil
}

// orchardApp matches existing repository links across the vault. A bundle ID
// may distinguish duplicate repository matches, or identify an unlinked app.
func (d *Data) orchardApp(token string, project OrchardProject) (*Space, *App, error) {
	if d == nil || !d.Orchard.Authorized(token) {
		return nil, nil, ErrOrchardDenied
	}

	type match struct {
		space *Space
		app   *App
	}
	var repos, bundles []match
	for _, sp := range d.Spaces {
		for _, a := range sp.Apps {
			if a.IsGlobals() {
				continue
			}
			bundleMatches := project.BundleID == "" || a.BundleID == project.BundleID
			if project.Repository != "" && orchardLinkedTo(sp, a, project.Repository) {
				repos = append(repos, match{sp, a})
			} else if project.BundleID != "" && bundleMatches && a.GitHubRepo == "" && a.GitLabProject == "" {
				bundles = append(bundles, match{sp, a})
			}
		}
	}
	matches := bundles
	if len(repos) != 0 {
		matches = repos
		if project.BundleID != "" {
			matches = slices.DeleteFunc(matches, func(m match) bool { return m.app.BundleID != project.BundleID })
		}
	}
	switch len(matches) {
	case 0:
		return nil, nil, ErrOrchardNotFound
	case 1:
		return matches[0].space, matches[0].app, nil
	default:
		return nil, nil, ErrOrchardAmbiguous
	}
}

func orchardLinkedTo(sp *Space, a *App, repo string) bool {
	if github, err := OrchardRepository("github.com/" + a.GitHubRepo); err == nil && github == repo {
		return true
	}
	if !strings.Contains(a.GitLabProject, "/") {
		return false // a numeric GitLab ID alone cannot be matched to a Git remote
	}
	host := "gitlab.com"
	if sp.Accounts.GitLabURL != "" {
		u, err := url.Parse(sp.Accounts.GitLabURL)
		if err != nil || u.Hostname() == "" {
			return false
		}
		host = u.Host
		if (u.Scheme == "https" && u.Port() == "443") || (u.Scheme == "http" && u.Port() == "80") {
			host = u.Hostname()
		}
	}
	gitlab, err := OrchardRepository(host + "/" + a.GitLabProject)
	return err == nil && gitlab == repo
}
