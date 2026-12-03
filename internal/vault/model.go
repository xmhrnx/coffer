// Package vault keeps apps and their signing assets in one encrypted
// file whose key lives in the system's credential store.
package vault

import (
	"crypto/rand"
	"encoding/hex"
	"sort"
	"strings"
	"time"
)

// Kind is what an item holds.
type Kind string

// The kinds of items an app can hold.
const (
	KindProfile     Kind = "profile"     // .mobileprovision / .provisionprofile
	KindP12         Kind = "p12"         // certificate with its private key
	KindCertificate Kind = "certificate" // .cer, public part only
	KindAPIKey      Kind = "apikey"      // App Store Connect .p8
	KindSecret      Kind = "secret"      // a password or token typed in
	KindFile        Kind = "file"        // anything else
)

// GlobalsID is the ID of the pseudo-app holding what every app shares.
const GlobalsID = "globals"

// Data is everything the vault holds.
type Data struct {
	Version  int      `json:"version"`
	Apps     []*App   `json:"apps"`
	Globals  *App     `json:"globals,omitempty"`
	Accounts Accounts `json:"accounts"`
}

// Accounts are the tokens Coffer pushes CI secrets with.
type Accounts struct {
	GitHubToken string `json:"githubToken,omitempty"`
	GitLabToken string `json:"gitlabToken,omitempty"`
	GitLabURL   string `json:"gitlabUrl,omitempty"` // "" means gitlab.com
}

// Normalize fills in what older vaults lack.
func (d *Data) Normalize() {
	if d.Globals == nil {
		d.Globals = &App{ID: GlobalsID, Name: "Globals"}
	}
}

// App groups the assets one product needs.
type App struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	BundleID string    `json:"bundleId"`
	TeamID   string    `json:"teamId"`
	Color    int       `json:"color"`
	Notes    string    `json:"notes"`
	Created  time.Time `json:"created"`
	Items    []*Item   `json:"items"`

	Secrets       []*CISecret `json:"secrets,omitempty"`
	GitHubRepo    string      `json:"githubRepo,omitempty"`    // "owner/name"
	GitLabProject string      `json:"gitlabProject,omitempty"` // "group/project" or a numeric ID
}

// IsGlobals reports whether a is the shared pseudo-app.
func (a *App) IsGlobals() bool { return a.ID == GlobalsID }

// Item is one stored asset.
type Item struct {
	ID       string    `json:"id"`
	Kind     Kind      `json:"kind"`
	Name     string    `json:"name"`
	FileName string    `json:"fileName,omitempty"`
	Data     []byte    `json:"data,omitempty"`
	Password string    `json:"password,omitempty"`
	KeyID    string    `json:"keyId,omitempty"`
	IssuerID string    `json:"issuerId,omitempty"`
	Detail   string    `json:"detail,omitempty"` // one line from the parsed file
	Expires  time.Time `json:"expires,omitzero"`
	Added    time.Time `json:"added"`
}

// NewID returns a random identifier.
func NewID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand never fails on supported platforms
	}
	return hex.EncodeToString(b)
}

// FindApp returns the app with id (the globals included), or nil.
func (d *Data) FindApp(id string) *App {
	if d.Globals != nil && id == GlobalsID {
		return d.Globals
	}
	for _, a := range d.Apps {
		if a.ID == id {
			return a
		}
	}
	return nil
}

// RemoveApp deletes the app with id.
func (d *Data) RemoveApp(id string) {
	for i, a := range d.Apps {
		if a.ID == id {
			d.Apps = append(d.Apps[:i], d.Apps[i+1:]...)
			return
		}
	}
}

// SortedApps returns the apps by name, filtered by a search query that
// matches names, bundle IDs and team IDs.
func (d *Data) SortedApps(query string) []*App {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]*App, 0, len(d.Apps))
	for _, a := range d.Apps {
		if q == "" || strings.Contains(strings.ToLower(a.Name+" "+a.BundleID+" "+a.TeamID), q) {
			out = append(out, a)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

// RemoveItem deletes the item with id.
func (a *App) RemoveItem(id string) {
	for i, it := range a.Items {
		if it.ID == id {
			a.Items = append(a.Items[:i], a.Items[i+1:]...)
			return
		}
	}
}

// ItemsOf returns the app's items of the given kinds, newest first.
func (a *App) ItemsOf(kinds ...Kind) []*Item {
	var out []*Item
	for _, it := range a.Items {
		for _, k := range kinds {
			if it.Kind == k {
				out = append(out, it)
				break
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Added.After(out[j].Added) })
	return out
}

// NextExpiry returns the earliest expiry among the app's items that
// haven't expired yet, and false when none expire.
func (a *App) NextExpiry(now time.Time) (time.Time, bool) {
	var next time.Time
	for _, it := range a.Items {
		if it.Expires.IsZero() || it.Expires.Before(now) {
			continue
		}
		if next.IsZero() || it.Expires.Before(next) {
			next = it.Expires
		}
	}
	return next, !next.IsZero()
}

// Expired counts the app's items past their expiry.
func (a *App) Expired(now time.Time) int {
	n := 0
	for _, it := range a.Items {
		if !it.Expires.IsZero() && it.Expires.Before(now) {
			n++
		}
	}
	return n
}

// UsualTeamID returns the team ID most apps use, the newest app's on a
// tie, or "" when none has one.
func (d *Data) UsualTeamID() string {
	count := map[string]int{}
	best, bestN := "", 0
	var bestAt time.Time
	for _, a := range d.Apps {
		if a.TeamID == "" {
			continue
		}
		count[a.TeamID]++
	}
	for _, a := range d.Apps {
		n := count[a.TeamID]
		if a.TeamID == "" || n < bestN || (n == bestN && !a.Created.After(bestAt)) {
			continue
		}
		best, bestN, bestAt = a.TeamID, n, a.Created
	}
	return best
}
