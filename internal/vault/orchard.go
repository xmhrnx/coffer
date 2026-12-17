package vault

import (
	"bytes"
	"cmp"
	"errors"
	"slices"
	"time"

	"coffer/internal/apple"
)

const MaxOrchardValues = 32
const MaxOrchardPayload = 32 << 20

var (
	ErrOrchardDenied         = errors.New("Orchard access is disabled")
	ErrOrchardNotFound       = errors.New("no matching Coffer app")
	ErrOrchardAmbiguous      = errors.New("more than one Coffer app matches")
	ErrOrchardUnavailable    = errors.New("one or more requested credentials are unavailable")
	ErrOrchardWriteDenied    = errors.New("imports are disabled")
	ErrOrchardImportConflict = errors.New("an existing secret or file would be replaced")
	ErrOrchardImportExpired  = errors.New("keystore preparation expired or no longer matches the app")
)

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

func (d *Data) LookupOrchard(project OrchardProject) (OrchardLookup, error) {
	sp, a, err := d.OrchardApp(project)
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
func (d *Data) OrchardValues(project OrchardProject, names, assets []string) (OrchardBundle, error) {
	sp, a, err := d.OrchardApp(project)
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

func (sp *Space) OrchardNamesAvailable(app *App, names ...string) bool {
	for _, secret := range sp.EffectiveSecrets(app) {
		if slices.Contains(names, secret.Name) {
			return false
		}
	}
	return true
}
