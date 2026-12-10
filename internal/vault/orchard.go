package vault

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"coffer/internal/apple"
)

const MaxOrchardValues = 32
const MaxOrchardPayload = 32 << 20

var (
	ErrOrchardDenied         = errors.New("Orchard is not paired")
	ErrOrchardNotFound       = errors.New("no matching Coffer app")
	ErrOrchardAmbiguous      = errors.New("more than one Coffer app matches")
	ErrOrchardUnavailable    = errors.New("one or more requested credentials are unavailable")
	ErrOrchardWriteDenied    = errors.New("pair Orchard again to allow importing secrets")
	ErrOrchardImportConflict = errors.New("an existing secret or file would be replaced")
	ErrOrchardImportExpired  = errors.New("keystore preparation expired or no longer matches the app")
)

// OrchardSettings belongs to the vault, not to a portable space export.
type OrchardSettings struct {
	CertPEM []byte    `json:"certificate"`
	KeyPEM  []byte    `json:"privateKey"`
	Digest  *[32]byte `json:"pairingDigest,omitempty"`
	Writes  bool      `json:"allowWrites,omitempty"`
}

func (s *OrchardSettings) Paired() bool { return s != nil && s.Digest != nil }

func (s *OrchardSettings) Authorized(token string) bool {
	digest := sha256.Sum256([]byte(token))
	return s.Paired() && subtle.ConstantTimeCompare(digest[:], s.Digest[:]) == 1
}

type OrchardProject struct {
	Repository string `json:"repository,omitempty"`
	BundleID   string `json:"bundle_id,omitempty"`
}

type OrchardLookup struct {
	App      string                `json:"app"`
	BundleID string                `json:"bundle_id,omitempty"`
	TeamID   string                `json:"team_id,omitempty"`
	Names    []string              `json:"names"`
	Assets   []OrchardAssetSummary `json:"assets"`
}

type OrchardAssetSummary struct {
	ID        string    `json:"id"`
	Kind      Kind      `json:"kind"`
	Name      string    `json:"name"`
	Filename  string    `json:"filename,omitempty"`
	Detail    string    `json:"detail,omitempty"`
	Shared    bool      `json:"shared,omitempty"`
	Platforms []string  `json:"platforms,omitempty"`
	Expires   time.Time `json:"expires,omitzero"`
}

type OrchardAsset struct {
	Kind     Kind   `json:"kind"`
	Filename string `json:"filename,omitempty"`
	Data     []byte `json:"data,omitempty"`
	Password string `json:"password,omitempty"`
	KeyID    string `json:"key_id,omitempty"`
	IssuerID string `json:"issuer_id,omitempty"`
}

type OrchardBundle struct {
	Values map[string]string       `json:"values"`
	Assets map[string]OrchardAsset `json:"assets"`
}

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

func (d *Data) LookupOrchard(token string, project OrchardProject) (OrchardLookup, error) {
	sp, a, err := d.orchardApp(token, project)
	if err != nil {
		return OrchardLookup{}, err
	}
	out := OrchardLookup{App: a.Name, BundleID: a.BundleID, TeamID: a.TeamID, Names: []string{}, Assets: []OrchardAssetSummary{}}
	for _, e := range sp.EffectiveSecrets(a) {
		if e.Applies() {
			out.Names = append(out.Names, e.Name)
		}
	}
	slices.Sort(out.Names)
	for _, owner := range []*App{a, sp.Globals} {
		if owner == nil {
			continue
		}
		for _, item := range owner.Items {
			info := OrchardAssetSummary{ID: item.ID, Kind: item.Kind, Name: item.Name, Filename: item.FileName, Detail: item.Detail, Shared: owner.IsGlobals(), Expires: item.Expires}
			if item.Kind == KindProfile {
				if profile, err := apple.ParseProfile(item.Data); err == nil {
					info.Platforms = profile.Platforms
				}
			}
			out.Assets = append(out.Assets, info)
		}
	}
	slices.SortFunc(out.Assets, func(a, b OrchardAssetSummary) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})
	return out, nil
}

// OrchardValues reads only the mappings and assets requested for the matched
// app. If any requested value is unavailable it returns no credentials.
func (d *Data) OrchardValues(token string, project OrchardProject, names, assets []string) (OrchardBundle, error) {
	sp, a, err := d.orchardApp(token, project)
	if err != nil {
		return OrchardBundle{}, err
	}
	if n := len(names) + len(assets); n == 0 || n > MaxOrchardValues {
		return OrchardBundle{}, ErrOrchardUnavailable
	}
	effective := make(map[string]*CISecret)
	for _, e := range sp.EffectiveSecrets(a) {
		if e.Applies() {
			effective[e.Name] = e.CISecret
		}
	}
	out := OrchardBundle{Values: make(map[string]string, len(names)), Assets: make(map[string]OrchardAsset, len(assets))}
	size := 0
	for _, name := range names {
		s := effective[name]
		if s == nil {
			return OrchardBundle{}, ErrOrchardUnavailable
		}
		v, err := sp.Resolve(a, s)
		if err != nil {
			return OrchardBundle{}, ErrOrchardUnavailable
		}
		size += len(name) + len(v)
		if size > MaxOrchardPayload {
			return OrchardBundle{}, ErrOrchardUnavailable
		}
		out.Values[name] = v
	}
	for _, id := range assets {
		it, _ := sp.FindItem(a, id)
		if it == nil || (len(it.Data) == 0 && it.Password == "" && it.KeyID == "" && it.IssuerID == "") {
			return OrchardBundle{}, ErrOrchardUnavailable
		}
		size += len(id) + (len(it.Data)+2)/3*4 + len(it.Password) + len(it.KeyID) + len(it.IssuerID) + len(it.FileName)
		if size > MaxOrchardPayload {
			return OrchardBundle{}, ErrOrchardUnavailable
		}
		out.Assets[id] = OrchardAsset{Kind: it.Kind, Filename: it.FileName, Data: bytes.Clone(it.Data), Password: it.Password, KeyID: it.KeyID, IssuerID: it.IssuerID}
	}
	return out, nil
}

// CheckOrchardWrite validates the current token and checks that the connection
// was paired after Coffer started granting write access.
func (s *OrchardSettings) CheckOrchardWrite(token string) error {
	if !s.Authorized(token) {
		return ErrOrchardDenied
	}
	if !s.Writes {
		return ErrOrchardWriteDenied
	}
	return nil
}

func (d *Data) OrchardWriteApp(token string, project OrchardProject) (*Space, *App, error) {
	if d == nil {
		return nil, nil, ErrOrchardDenied
	}
	if err := d.Orchard.CheckOrchardWrite(token); err != nil {
		return nil, nil, err
	}
	return d.orchardApp(token, project)
}

func (sp *Space) OrchardNamesAvailable(app *App, names ...string) bool {
	for _, secret := range sp.EffectiveSecrets(app) {
		if slices.Contains(names, secret.Name) {
			return false
		}
	}
	return true
}
