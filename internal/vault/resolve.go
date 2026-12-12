package vault

import (
	"encoding/base64"
	"errors"
	"fmt"
)

// Errors resolving a secret's value.
var (
	ErrNoItem         = errors.New("its item was deleted")
	ErrNoValue        = errors.New("no value")
	ErrNoProfile      = errors.New("add a provisioning profile first")
	ErrConfirmProfile = errors.New("confirm which provisioning profile to use")
	ErrProfileRemoved = errors.New("the selected profile is missing; choose another")
)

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

// Resolve returns the value s takes for app a: a global secret reading
// the bundle or team ID reads a's.
func (sp *Space) Resolve(a *App, s *CISecret) (string, error) {
	value, data, err := sp.resolve(a, s)
	if err != nil {
		return "", err
	}
	if len(data) > 0 {
		return base64.StdEncoding.EncodeToString(data), nil
	}
	return value, nil
}

// ResolvePreview returns the text value or, for files and provisioning
// profiles, only the Base64 length. Displaying a row never encodes a file.
func (sp *Space) ResolvePreview(a *App, s *CISecret) (value string, encodedSize int, err error) {
	value, data, err := sp.resolve(a, s)
	if err != nil {
		return "", 0, err
	}
	return value, base64.StdEncoding.EncodedLen(len(data)), nil
}

// resolve returns either a nonempty text value or a borrowed file buffer.
func (sp *Space) resolve(a *App, s *CISecret) (string, []byte, error) {
	var value string
	switch s.Source {
	case SourceText:
		value = s.Value
	case SourceBundleID:
		value = a.BundleID
	case SourceTeamID:
		value = a.TeamID
	case SourceProfile:
		p, err := a.SecretProfile(s.ID)
		if err != nil {
			return "", nil, err
		}
		return "", p.Data, nil
	default:
		it, _ := sp.FindItem(a, s.ItemID)
		if it == nil {
			return "", nil, ErrNoItem
		}
		switch s.Source {
		case SourceBase64:
			if len(it.Data) > 0 {
				return "", it.Data, nil
			}
		case SourcePassword:
			value = it.Password
		case SourceKeyID:
			value = it.KeyID
		case SourceIssuerID:
			value = it.IssuerID
		}
	}
	if value == "" {
		return "", nil, ErrNoValue
	}
	return value, nil, nil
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
