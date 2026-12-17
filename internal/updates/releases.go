// Package updates reads public release metadata. It never downloads or
// executes a package and needs no access to the user's vault or GitHub token.
package updates

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"runtime"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

const (
	latestURL   = "https://api.github.com/repos/xmhrnx/coffer/releases/latest"
	maxResponse = 1 << 20
)

var (
	ErrPending = errors.New("release packages are not ready")
	ErrCheck   = errors.New("could not check for updates")
)

type release struct {
	Tag        string  `json:"tag_name"`
	Draft      bool    `json:"draft"`
	Prerelease bool    `json:"prerelease"`
	Assets     []asset `json:"assets"`
}

type asset struct {
	Name  string `json:"name"`
	State string `json:"state"`
}

// Keep both the API and browser destinations fixed to this repository.
// Never follow a URL returned in a release or an asset.
func Page(tag string) string {
	if stable(tag) {
		return "https://github.com/xmhrnx/coffer/releases/tag/" + tag
	}
	return "https://github.com/xmhrnx/coffer/releases"
}

func version(s string) string { return "v" + strings.TrimPrefix(s, "v") }

func stable(tag string) bool {
	v := version(tag)
	base, _, _ := strings.Cut(v, "+")
	return len(tag) <= 64 && semver.IsValid(v) && semver.Prerelease(v) == "" && base == semver.Canonical(v)
}

// Check returns the original release tag, or an empty string if current.
func Check(ctx context.Context, installed string) (string, error) {
	return check(ctx, installed, http.DefaultTransport)
}

func check(ctx context.Context, installed string, transport http.RoundTripper) (string, error) {
	client := http.Client{
		Transport: transport, Timeout: 10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestURL, nil)
	if err != nil {
		return "", ErrCheck
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Coffer-update-check")
	res, err := client.Do(req)
	if err != nil {
		return "", ErrCheck
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", ErrCheck
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxResponse+1))
	var latest release
	if err != nil || len(raw) > maxResponse || json.Unmarshal(raw, &latest) != nil {
		return "", ErrCheck
	}
	return latest.updateFor(installed, runtime.GOOS)
}

func (r release) updateFor(installed, platform string) (string, error) {
	if r.Draft || r.Prerelease || !stable(r.Tag) || !semver.IsValid(version(installed)) {
		return "", ErrCheck
	}
	if semver.Compare(version(r.Tag), version(installed)) <= 0 {
		return "", nil
	}

	// Releases are published before the packaging workflow starts. Avoid
	// notifying users about an empty release or a failed build.
	v := strings.TrimPrefix(semver.Canonical(version(r.Tag)), "v")
	for _, asset := range r.Assets {
		if asset.State != "uploaded" {
			continue
		}
		name := strings.ToLower(asset.Name)
		switch platform {
		case "darwin":
			if name == "coffer-"+v+"-universal.dmg" {
				return r.Tag, nil
			}
		case "windows":
			if name == "coffer-"+v+"-amd64-setup.exe" {
				return r.Tag, nil
			}
		case "linux":
			if (strings.HasPrefix(name, "coffer_"+v+"-") && strings.HasSuffix(name, "_amd64.deb")) ||
				(strings.HasPrefix(name, "coffer-"+v+"-") && strings.HasSuffix(name, ".x86_64.rpm")) {
				return r.Tag, nil
			}
		}
	}
	return "", ErrPending
}
