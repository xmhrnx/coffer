// Package vault keeps apps and their signing assets in one encrypted
// file whose key lives in the system's credential store.
package vault

import (
	"crypto/rand"
	"encoding/hex"
	"slices"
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

// Data is everything the vault holds: one or more profiles, each kept
// apart from the others.
type Data struct {
	Version          int              `json:"version"`
	Spaces           []*Space         `json:"profiles"`
	Current          string           `json:"current,omitempty"` // the ID of the profile shown
	Orchard          *OrchardSettings `json:"orchard,omitempty"`
	PasswordDefaults *PasswordOptions `json:"passwordDefaults,omitempty"`

	// What a vault from before profiles held directly; Normalize moves
	// it into a profile.
	LegacyApps     []*App    `json:"apps,omitempty"`
	LegacyGlobals  *App      `json:"globals,omitempty"`
	LegacyAccounts *Accounts `json:"accounts,omitempty"`
}

// DataVersion is the version of the vault's layout.
const DataVersion = 2

// Space is a profile: apps, globals and connections of their own, so
// two profiles can hold secrets of the same name for different
// accounts.
type Space struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Color    int       `json:"color"`
	Created  time.Time `json:"created"`
	Apps     []*App    `json:"apps"`
	Globals  *App      `json:"globals,omitempty"`
	Accounts Accounts  `json:"accounts"`
}

// NewSpace returns an empty profile named name.
func NewSpace(name string, color int) *Space {
	sp := &Space{ID: NewID(), Name: name, Color: color, Created: time.Now()}
	sp.Normalize()

	return sp
}

// IsEmpty reports whether sp holds nothing at all.
func (sp *Space) IsEmpty() bool {
	return len(sp.Apps) == 0 && (sp.Globals == nil || len(sp.Globals.Items) == 0 && len(sp.Globals.Secrets) == 0) &&
		sp.Accounts == (Accounts{})
}

// Accounts are the tokens Coffer pushes CI secrets with.
type Accounts struct {
	GitHubToken string `json:"githubToken,omitempty"`
	GitLabToken string `json:"gitlabToken,omitempty"`
	GitLabURL   string `json:"gitlabUrl,omitempty"` // "" means gitlab.com
}

// Normalize fills in what older vaults lack: a vault from before
// profiles becomes one profile, and there is always one to show.
func (d *Data) Normalize() {
	if d.LegacyApps != nil || d.LegacyGlobals != nil || d.LegacyAccounts != nil {
		sp := &Space{ID: NewID(), Name: "Personal", Created: time.Now(), Apps: d.LegacyApps, Globals: d.LegacyGlobals}
		if d.LegacyAccounts != nil {
			sp.Accounts = *d.LegacyAccounts
		}

		d.Spaces = append([]*Space{sp}, d.Spaces...)
		d.LegacyApps, d.LegacyGlobals, d.LegacyAccounts = nil, nil, nil
	}

	d.Spaces = slices.DeleteFunc(d.Spaces, func(sp *Space) bool { return sp == nil })
	if len(d.Spaces) == 0 {
		d.Spaces = []*Space{NewSpace("Personal", 0)}
	}

	for _, sp := range d.Spaces {
		sp.Normalize()
	}

	if d.FindSpace(d.Current) == nil {
		d.Current = d.Spaces[0].ID
	}

	d.Version = DataVersion
}

// Normalize gives sp its globals, and drops empty entries a damaged or
// hand-edited file may hold.
func (sp *Space) Normalize() {
	if sp.ID == "" {
		sp.ID = NewID()
	}

	if sp.Globals == nil {
		sp.Globals = &App{ID: GlobalsID, Name: "Globals"}
	}

	sp.Globals.ID = GlobalsID

	sp.Apps = slices.DeleteFunc(sp.Apps, func(a *App) bool { return a == nil || a.ID == "" || a.ID == GlobalsID })
	for _, a := range append([]*App{sp.Globals}, sp.Apps...) {
		a.Items = slices.DeleteFunc(a.Items, func(it *Item) bool { return it == nil })
		a.Secrets = slices.DeleteFunc(a.Secrets, func(s *CISecret) bool { return s == nil })
	}
}

// FindSpace returns the profile with id, or nil.
func (d *Data) FindSpace(id string) *Space { return findSpace(d.Spaces, id) }

// CurrentSpace returns the profile shown.
func (d *Data) CurrentSpace() *Space {
	if sp := d.FindSpace(d.Current); sp != nil {
		return sp
	}

	return d.Spaces[0]
}

// RemoveSpace deletes the profile with id, unless it's the last one.
func (d *Data) RemoveSpace(id string) bool {
	if len(d.Spaces) < 2 {
		return false
	}

	for i, sp := range d.Spaces {
		if sp.ID == id {
			d.Spaces = append(d.Spaces[:i], d.Spaces[i+1:]...)
			if d.Current == id {
				d.Current = d.Spaces[0].ID
			}

			return true
		}
	}

	return false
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

	// SkipGlobals holds the IDs of the global secrets this app leaves
	// out; it gets every other global.
	SkipGlobals []string `json:"skipGlobals,omitempty"`

	// SecretProfiles maps secret IDs (including inherited globals) to this app’s confirmed profile IDs.
	SecretProfiles map[string]string `json:"secretProfiles,omitempty"`
}

// SkipsGlobal reports whether a leaves out the global secret with id.
func (a *App) SkipsGlobal(id string) bool { return slices.Contains(a.SkipGlobals, id) }

// SetSkipsGlobal leaves the global secret with id out of a, or takes it
// back in.
func (a *App) SetSkipsGlobal(id string, skip bool) {
	a.SkipGlobals = slices.DeleteFunc(a.SkipGlobals, func(x string) bool { return x == id })
	if skip {
		a.SkipGlobals = append(a.SkipGlobals, id)
	}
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
func (sp *Space) FindApp(id string) *App {
	if sp.Globals != nil && id == GlobalsID {
		return sp.Globals
	}

	for _, a := range sp.Apps {
		if a.ID == id {
			return a
		}
	}

	return nil
}

// RemoveApp deletes the app with id.
func (sp *Space) RemoveApp(id string) {
	for i, a := range sp.Apps {
		if a.ID == id {
			sp.Apps = append(sp.Apps[:i], sp.Apps[i+1:]...)
			return
		}
	}
}

// SortedApps returns the apps by name, filtered by a search query that
// matches names, bundle IDs and team IDs.
func (sp *Space) SortedApps(query string) []*App {
	q := strings.ToLower(strings.TrimSpace(query))

	out := make([]*App, 0, len(sp.Apps))
	for _, a := range sp.Apps {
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
		if slices.Contains(kinds, it.Kind) {
			out = append(out, it)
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
func (sp *Space) UsualTeamID() string {
	count := map[string]int{}
	best, bestN := "", 0

	var bestAt time.Time

	for _, a := range sp.Apps {
		if a.TeamID == "" {
			continue
		}

		count[a.TeamID]++
	}

	for _, a := range sp.Apps {
		n := count[a.TeamID]
		if a.TeamID == "" || n < bestN || (n == bestN && !a.Created.After(bestAt)) {
			continue
		}

		best, bestN, bestAt = a.TeamID, n, a.Created
	}

	return best
}
