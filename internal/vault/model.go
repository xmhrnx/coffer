// Package vault keeps apps and their signing assets in one encrypted
// file whose key lives in the system's credential store.
package vault

import (
	"crypto/rand"
	"encoding/hex"
	"slices"
	"time"
)

// GlobalsID is the ID of the pseudo-app holding what every app shares.
const GlobalsID = "globals"

// Data is everything the vault holds: one or more profiles, each kept
// apart from the others.
type Data struct {
	Version              int              `json:"version"`
	Spaces               []*Space         `json:"profiles"`
	Current              string           `json:"current,omitempty"` // the ID of the profile shown
	OrchardDisabled      bool             `json:"orchardDisabled,omitempty"`
	UpdateChecksDisabled bool             `json:"updateChecksDisabled,omitempty"`
	PasswordDefaults     *PasswordOptions `json:"passwordDefaults,omitempty"`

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
			d.Spaces = slices.Delete(d.Spaces, i, i+1)
			if d.Current == id {
				d.Current = d.Spaces[0].ID
			}

			return true
		}
	}

	return false
}

// NewID returns a random identifier.
func NewID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand never fails on supported platforms
	}

	return hex.EncodeToString(b)
}
