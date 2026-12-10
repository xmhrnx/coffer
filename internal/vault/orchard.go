package vault

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
)

const MaxOrchardValues = 32
const MaxOrchardPayload = 32 << 20

var (
	ErrOrchardDenied      = errors.New("repository or credentials not authorized")
	ErrOrchardUnavailable = errors.New("one or more requested values are unavailable")
)

// OrchardSettings belongs to the vault, not to a portable space export.
type OrchardSettings struct {
	CertPEM []byte                  `json:"certificate"`
	KeyPEM  []byte                  `json:"privateKey"`
	Grants  map[string]OrchardGrant `json:"grants,omitempty"`
}

// OrchardGrant gives one paired client access to explicitly approved CI mappings.
type OrchardGrant struct {
	SpaceID string            `json:"spaceId"`
	AppID   string            `json:"appId"`
	Digest  [sha256.Size]byte `json:"tokenDigest"`
	Allowed map[string]string `json:"allowed"` // CI name -> approved mapping ID
}

type OrchardBundle struct {
	Values map[string]string `json:"values"`
}

// OrchardValues returns only the named mappings explicitly approved for this
// repository. A request is all-or-nothing, including provisioning profiles.
func (d *Data) OrchardValues(repo, token string, names []string) (OrchardBundle, error) {
	if d == nil || d.Orchard == nil {
		return OrchardBundle{}, ErrOrchardDenied
	}
	grant, exists := d.Orchard.Grants[repo]
	digest := sha256.Sum256([]byte(token))
	if !exists || subtle.ConstantTimeCompare(digest[:], grant.Digest[:]) != 1 {
		return OrchardBundle{}, ErrOrchardDenied
	}
	sp := d.FindSpace(grant.SpaceID)
	if sp == nil {
		return OrchardBundle{}, ErrOrchardDenied
	}
	a := sp.FindApp(grant.AppID)
	if a == nil || a.IsGlobals() {
		return OrchardBundle{}, ErrOrchardDenied
	}
	if len(names) == 0 || len(names) > MaxOrchardValues {
		return OrchardBundle{}, ErrOrchardDenied
	}

	effective := map[string]Effective{}
	for _, e := range sp.EffectiveSecrets(a) {
		if e.Applies() {
			effective[e.Name] = e
		}
	}
	values := make(map[string]string, len(names))
	size := 0
	for _, name := range names {
		id, approved := grant.Allowed[name]
		if !approved {
			return OrchardBundle{}, ErrOrchardDenied
		}
		e := effective[name]
		if e.CISecret == nil || e.ID != id {
			return OrchardBundle{}, ErrOrchardUnavailable
		}
		v, err := sp.Resolve(a, e.CISecret)
		if err != nil {
			return OrchardBundle{}, ErrOrchardUnavailable
		}
		size += len(name) + len(v)
		if size > MaxOrchardPayload {
			return OrchardBundle{}, ErrOrchardUnavailable
		}
		values[name] = v
	}
	return OrchardBundle{Values: values}, nil
}

// RemoveOrchardGrants revokes grants for an app, or a whole space if appID is empty.
func (d *Data) RemoveOrchardGrants(spaceID, appID string) {
	if d.Orchard == nil {
		return
	}
	for repo, grant := range d.Orchard.Grants {
		if grant.SpaceID == spaceID && (appID == "" || grant.AppID == appID) {
			delete(d.Orchard.Grants, repo)
		}
	}
}
