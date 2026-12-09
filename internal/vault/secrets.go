package vault

import (
	"crypto/rand"
	"encoding/base64"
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

// FindItem returns the item with id from a or, failing that, the
// globals, with the app that holds it.
func (sp *Space) FindItem(a *App, id string) (*Item, *App) {
	for _, owner := range []*App{a, sp.Globals} {
		if owner == nil {
			continue
		}

		for _, it := range owner.Items {
			if it.ID == id {
				return it, owner
			}
		}
	}

	return nil, nil
}

// Errors resolving a secret's value.
var (
	ErrNoItem         = errors.New("its item was deleted")
	ErrNoValue        = errors.New("no value")
	ErrNoProfile      = errors.New("add a provisioning profile first")
	ErrConfirmProfile = errors.New("confirm which provisioning profile to use")
	ErrProfileRemoved = errors.New("the selected profile is missing; choose another")
)

// ProvisioningProfiles lists this app's own profiles that have a file.
func (a *App) ProvisioningProfiles() []*Item {
	var out []*Item
	for _, it := range a.ItemsOf(KindProfile) {
		if len(it.Data) != 0 {
			out = append(out, it)
		}
	}
	return out
}

func (a *App) SecretProfile(secretID string) (*Item, error) {
	profiles := a.ProvisioningProfiles()
	if len(profiles) == 0 {
		return nil, ErrNoProfile
	}
	id := a.SecretProfiles[secretID]
	if id == "" {
		return nil, ErrConfirmProfile
	}
	for _, p := range profiles {
		if p.ID == id {
			return p, nil
		}
	}
	return nil, ErrProfileRemoved
}

func (a *App) SetSecretProfile(secretID, profileID string) {
	if profileID == "" {
		delete(a.SecretProfiles, secretID)
		return
	}
	if a.SecretProfiles == nil {
		a.SecretProfiles = make(map[string]string)
	}
	a.SecretProfiles[secretID] = profileID
}

// PendingProfileSecrets lists the applicable profile mappings that block a push.
func (sp *Space) PendingProfileSecrets(a *App) []Effective {
	if a.IsGlobals() {
		return nil
	}
	var pending []Effective
	for _, e := range sp.EffectiveSecrets(a) {
		if e.Applies() && e.Source == SourceProfile {
			if _, err := a.SecretProfile(e.ID); err != nil {
				pending = append(pending, e)
			}
		}
	}
	return pending
}

// Resolve returns the value s takes for app a: a global secret reading
// the bundle or team ID reads a's.
func (sp *Space) Resolve(a *App, s *CISecret) (string, error) {
	var v string

	switch s.Source {
	case SourceText:
		v = s.Value
	case SourceBundleID:
		v = a.BundleID
	case SourceTeamID:
		v = a.TeamID
	case SourceProfile:
		p, err := a.SecretProfile(s.ID)
		if err != nil {
			return "", err
		}

		v = base64.StdEncoding.EncodeToString(p.Data)
	default:
		it, _ := sp.FindItem(a, s.ItemID)
		if it == nil {
			return "", ErrNoItem
		}

		switch s.Source {
		case SourceBase64:
			if len(it.Data) > 0 {
				v = base64.StdEncoding.EncodeToString(it.Data)
			}
		case SourcePassword:
			v = it.Password
		case SourceKeyID:
			v = it.KeyID
		case SourceIssuerID:
			v = it.IssuerID
		}
	}

	if v == "" {
		return "", ErrNoValue
	}

	return v, nil
}

// DescribeSource says in a few words where s's value comes from, for app a.
func (sp *Space) DescribeSource(a *App, s *CISecret) string {
	switch s.Source {
	case SourceText:
		return "Custom value"
	case SourceBundleID:
		return "Bundle ID"
	case SourceTeamID:
		return "Team ID"
	case SourceProfile:
		if p, err := a.SecretProfile(s.ID); err == nil {
			return "Provisioning profile · " + p.Name
		}

		return "Provisioning profile"
	}

	it, owner := sp.FindItem(a, s.ItemID)
	if it == nil {
		return "Missing item"
	}

	what := map[Source]string{SourceBase64: "base64", SourcePassword: "password", SourceKeyID: "key ID", SourceIssuerID: "issuer ID"}[s.Source]

	name := it.Name
	if it.FileName != "" {
		name += " · " + it.FileName
	}

	if owner != nil && owner.IsGlobals() && !a.IsGlobals() {
		name = "Global · " + name
	}

	return name + " → " + what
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

// RandomPassword returns a strong password for a CI runner's temporary
// keychain.
func RandomPassword() string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}

	return base64.RawURLEncoding.EncodeToString(b)
}

// AddStandardSecrets adds the secret names Apple CI workflows commonly
// expect (GitHub's "Installing an Apple certificate on macOS runners"
// guide, fastlane and App Store Connect uploads), mapped to a's items,
// skipping names a or the globals already define. It returns how many
// were added.
func (sp *Space) AddStandardSecrets(a *App) int {
	taken := map[string]bool{}

	for _, e := range sp.EffectiveSecrets(a) {
		if !e.Skipped {
			taken[e.Name] = true
		}
	}

	n := 0

	for _, c := range standardSecrets(a) {
		if taken[c.name] || (c.item == nil && c.source.readsItem()) {
			continue
		}

		s := &CISecret{ID: NewID(), Name: c.name, Source: c.source, Value: c.value}
		if c.item != nil {
			s.ItemID = c.item.ID
		}

		a.Secrets = append(a.Secrets, s)
		taken[c.name] = true
		n++
	}

	return n
}

// standardSecret is a secret AddStandardSecrets may add.
type standardSecret struct {
	name   string
	source Source
	item   *Item
	value  string
}

// standardSecrets lists the secrets AddStandardSecrets offers a, in
// order; of two with the same name, the first that can be added wins.
func standardSecrets(a *App) []standardSecret {
	cert := pick(a.ItemsOf(KindP12), "Distribution", "Developer ID")
	profiles := a.ProvisioningProfiles()
	key := pick(a.ItemsOf(KindAPIKey))

	list := []standardSecret{
		{name: "BUILD_CERTIFICATE_BASE64", source: SourceBase64, item: cert},
		{name: "P12_PASSWORD", source: SourcePassword, item: cert},
	}
	if a.IsGlobals() || len(profiles) > 0 {
		list = append(list, standardSecret{name: "BUILD_PROVISION_PROFILE_BASE64", source: SourceProfile})
	}

	list = append(list,
		standardSecret{name: "KEYCHAIN_PASSWORD", source: SourceText, value: RandomPassword()},
		standardSecret{name: "APP_STORE_CONNECT_API_KEY_BASE64", source: SourceBase64, item: key},
	)
	if key != nil && key.KeyID != "" {
		list = append(list, standardSecret{name: "APP_STORE_CONNECT_API_KEY_ID", source: SourceKeyID, item: key})
	}

	if key != nil && key.IssuerID != "" {
		list = append(list, standardSecret{name: "APP_STORE_CONNECT_ISSUER_ID", source: SourceIssuerID, item: key})
	}

	if a.IsGlobals() || a.TeamID != "" {
		list = append(list, standardSecret{name: "APPLE_TEAM_ID", source: SourceTeamID})
	}

	if a.IsGlobals() || a.BundleID != "" {
		list = append(list, standardSecret{name: "APP_BUNDLE_ID", source: SourceBundleID})
	}

	return list
}

// readsItem reports whether s reads one of an app's items, rather than
// the app itself or a typed value.
func (s Source) readsItem() bool {
	switch s {
	case SourceBase64, SourcePassword, SourceKeyID, SourceIssuerID:
		return true
	case SourceText, SourceBundleID, SourceTeamID, SourceProfile:
		return false
	}

	return false
}

// pick returns the first item whose detail or name mentions one of
// prefer, in order, else the first item, else nil.
func pick(items []*Item, prefer ...string) *Item {
	for _, p := range prefer {
		for _, it := range items {
			if strings.Contains(it.Detail, p) || strings.Contains(it.Name, p) {
				return it
			}
		}
	}

	if len(items) > 0 {
		return items[0]
	}

	return nil
}

// ResolveAll returns every secret a should push, by name, and the names
// that have no value (and so are left out).
func (sp *Space) ResolveAll(a *App) (map[string]string, []string) {
	values := map[string]string{}

	var missing []string

	for _, e := range sp.EffectiveSecrets(a) {
		if !e.Applies() {
			continue
		}

		v, err := sp.Resolve(a, e.CISecret)
		if err != nil {
			missing = append(missing, fmt.Sprintf("%s (%v)", e.Name, err))
			continue
		}

		values[e.Name] = v
	}

	return values, missing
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

		if err := sp.check(a, e.CISecret); err != nil {
			out = append(out, e.Name+": "+err.Error())
		}
	}

	return out
}

// check reports whether s has a value for a, as Resolve would, without
// encoding it.
func (sp *Space) check(a *App, s *CISecret) error {
	var ok bool

	switch s.Source {
	case SourceText:
		ok = s.Value != ""
	case SourceBundleID:
		ok = a.BundleID != ""
	case SourceTeamID:
		ok = a.TeamID != ""
	case SourceProfile:
		_, err := a.SecretProfile(s.ID)
		return err
	default:
		it, _ := sp.FindItem(a, s.ItemID)
		if it == nil {
			return ErrNoItem
		}

		switch s.Source {
		case SourceBase64:
			ok = len(it.Data) > 0
		case SourcePassword:
			ok = it.Password != ""
		case SourceKeyID:
			ok = it.KeyID != ""
		case SourceIssuerID:
			ok = it.IssuerID != ""
		}
	}

	if !ok {
		return ErrNoValue
	}

	return nil
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}

	return fmt.Sprintf("%d %ss", n, word)
}
