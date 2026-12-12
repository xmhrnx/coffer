package vault

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Source is where a CI secret's value comes from.
type Source string

// The values a CI secret can take.
const (
	SourceBase64   Source = "item.base64"   // an item's file, base64 encoded
	SourcePassword Source = "item.password" // an item's password
	SourceKeyID    Source = "item.keyid"    // an API key's key ID
	SourceIssuerID Source = "item.issuer"   // an API key's issuer ID
	SourceBundleID Source = "app.bundleid"  // the app's bundle ID
	SourceTeamID   Source = "app.teamid"    // the app's team ID
	SourceProfile  Source = "app.profile"   // the app's own provisioning profile, base64 encoded
	SourceText     Source = "text"          // a value typed in
)

// CISecret maps a repository secret's name to the value it should hold.
type CISecret struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Source Source `json:"source"`
	ItemID string `json:"itemId,omitempty"`
	Value  string `json:"value,omitempty"` // SourceText only
}

// Effective is a secret as an app ends up with it: its own, or one
// inherited from the globals.
type Effective struct {
	*CISecret
	Inherited  bool // from the globals
	Overridden bool // a global the app replaces with its own of the same name
	Skipped    bool // a global the app leaves out
}

// Applies reports whether e is one of the app's secrets: not a global
// it replaces or leaves out.
func (e Effective) Applies() bool { return !e.Overridden && !e.Skipped }

// EffectiveSecrets lists a's secrets followed by the globals it
// inherits; globals the app overrides, then those it leaves out, are
// listed, marked, last.
func (sp *Space) EffectiveSecrets(a *App) []Effective {
	var out, overridden, skipped []Effective

	own := map[string]bool{}
	for _, s := range a.Secrets {
		own[s.Name] = true
		out = append(out, Effective{CISecret: s})
	}

	if a.IsGlobals() || sp.Globals == nil {
		return out
	}

	for _, s := range sp.Globals.Secrets {
		e := Effective{CISecret: s, Inherited: true, Overridden: own[s.Name]}
		switch {
		case e.Overridden:
			overridden = append(overridden, e)
		case a.SkipsGlobal(s.ID):
			e.Skipped = true
			skipped = append(skipped, e)
		default:
			out = append(out, e)
		}
	}

	return append(append(out, overridden...), skipped...)
}

var secretName = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)

// CleanSecretName turns typed text into a secret name: upper case, with
// spaces, dashes and dots as underscores.
func CleanSecretName(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))

	return strings.Map(func(r rune) rune {
		switch r {
		case ' ', '-', '.':
			return '_'
		}

		return r
	}, s)
}

// ValidateSecretName checks a name both GitHub and GitLab accept.
func ValidateSecretName(name string) error {
	switch {
	case name == "":
		return errors.New("give the secret a name")
	case !secretName.MatchString(name):
		return errors.New("use letters, digits and underscores, not starting with a digit")
	case strings.HasPrefix(name, "GITHUB_"):
		return errors.New("GitHub reserves names starting with GITHUB_")
	}

	return nil
}

// Issues lists what's wrong with a: expired items, and secrets whose
// value can't be worked out. A global reading each app's own bundle ID,
// team ID or profile is checked in each app, not in the globals.
func (sp *Space) Issues(a *App, now time.Time) []string {
	var out []string
	if n := a.Expired(now); n > 0 {
		out = append(out, plural(n, "expired item"))
	}

	for _, e := range sp.EffectiveSecrets(a) {
		if !e.Applies() {
			continue
		}

		if a.IsGlobals() && (e.Source == SourceBundleID || e.Source == SourceTeamID || e.Source == SourceProfile) {
			continue
		}

		if _, _, err := sp.resolve(a, e.CISecret); err != nil {
			out = append(out, e.Name+": "+err.Error())
		}
	}

	return out
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}

	return fmt.Sprintf("%d %ss", n, word)
}
