// Package updates checks and installs stable Coffer releases using only
// public release metadata. No vault or account access is needed.
package updates

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

const (
	latestURL   = "https://api.github.com/repos/xmhrnx/coffer/releases/latest"
	maxResponse = 1 << 20
)

var (
	ErrPending     = errors.New("release packages are not ready")
	ErrUnsupported = errors.New("no installer for this system")
	ErrCheck       = errors.New("could not check for updates")
)

type release struct {
	Tag        string  `json:"tag_name"`
	Draft      bool    `json:"draft"`
	Prerelease bool    `json:"prerelease"`
	Assets     []asset `json:"assets"`
}

// Release binds a stable tag to the selected platform package.
type Release struct {
	Tag   string
	asset asset
}

func (r Release) NewerThan(current string) bool {
	return stable(r.Tag) && semver.IsValid(version(current)) && semver.Compare(version(r.Tag), version(current)) > 0
}

func version(s string) string { return "v" + strings.TrimPrefix(s, "v") }

func stable(tag string) bool {
	v := version(tag)
	base, _, _ := strings.Cut(v, "+")
	return len(tag) <= 64 && semver.IsValid(v) && semver.Prerelease(v) == "" && base == semver.Canonical(v)
}

// Check returns a ready release, or the zero value if current.
func Check(ctx context.Context, installed string) (Release, error) {
	return check(ctx, installed, http.DefaultTransport)
}

func check(ctx context.Context, installed string, transport http.RoundTripper) (Release, error) {
	client := http.Client{
		Transport: transport, Timeout: 10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestURL, nil)
	if err != nil {
		return Release{}, ErrCheck
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Coffer-update-check")
	res, err := client.Do(req)
	if err != nil {
		return Release{}, ErrCheck
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Release{}, ErrCheck
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxResponse+1))
	var latest release
	if err != nil || len(raw) > maxResponse || json.Unmarshal(raw, &latest) != nil {
		return Release{}, ErrCheck
	}
	return latest.updateFor(installed, platform())
}

func (r release) updateFor(installed string, platform target) (Release, error) {
	if r.Draft || r.Prerelease || !stable(r.Tag) || !semver.IsValid(version(installed)) {
		return Release{}, ErrCheck
	}
	if semver.Compare(version(r.Tag), version(installed)) <= 0 {
		return Release{}, nil
	}

	// Releases are published before the packaging workflow starts. Avoid
	// notifying users about an empty release or a failed build.
	if platform.kind == "" || (platform.arch != "amd64" && platform.arch != "arm64") {
		return Release{}, ErrUnsupported
	}
	a := selectAsset(r.Assets, r.Tag, platform)
	if a.Name == "" {
		return Release{}, ErrPending
	}
	return Release{Tag: r.Tag, asset: a}, nil
}
