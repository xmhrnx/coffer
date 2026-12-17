// Package orchard implements Coffer's authenticated, local-only Orchard API.
package orchard

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"regexp"

	"coffer/internal/vault"
)

const (
	Host       = "coffer.local"
	StatusPath = "/v3/status"
	LookupPath = "/v3/lookup"
	ValuesPath = "/v3/values"
)

var ErrBusy = errors.New("vault unavailable")

type ValuesRequest struct {
	vault.OrchardProject
	Names  []string `json:"names,omitempty"`
	Assets []string `json:"assets,omitempty"`
}

func NewImportID() string {
	var b [32]byte
	rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}

func validImportID(s string) bool {
	if len(s) != 43 {
		return false
	}
	b, err := base64.RawURLEncoding.Strict().DecodeString(s)
	return err == nil && len(b) == 32
}

var (
	bundleIDPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)
	assetIDPattern  = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
)

func validProject(p vault.OrchardProject) bool {
	if p.Repository == "" && p.BundleID == "" {
		return false
	}
	if p.Repository != "" {
		if repo, err := vault.OrchardRepository(p.Repository); err != nil || repo != p.Repository {
			return false
		}
	}
	return p.BundleID == "" || (len(p.BundleID) <= 255 && bundleIDPattern.MatchString(p.BundleID))
}

func uniqueFields(fields []string, valid func(string) bool) bool {
	seen := map[string]bool{}
	for _, field := range fields {
		if !valid(field) || seen[field] {
			return false
		}
		seen[field] = true
	}
	return true
}
