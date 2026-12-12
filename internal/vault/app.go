package vault

import (
	"slices"
	"sort"
	"strings"
	"time"
)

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
			sp.Apps = slices.Delete(sp.Apps, i, i+1)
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
