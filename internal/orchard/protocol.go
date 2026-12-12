// Package orchard implements Coffer's authenticated, local-only Orchard API.
package orchard

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"regexp"
	"time"

	"coffer/internal/vault"
)

const (
	Address    = "127.0.0.1:17643"
	PairPath   = "/v2/pair"
	LookupPath = "/v2/lookup"
	ValuesPath = "/v2/values"
	InviteTTL  = 3 * time.Minute
)

var (
	ErrInvite = errors.New("invalid, expired or used pairing code")
	ErrBusy   = errors.New("vault unavailable")
)

type PairRequest struct {
	Code string `json:"code"`
}

type PairResponse struct {
	Token string `json:"token"`
}

type ValuesRequest struct {
	vault.OrchardProject
	Names  []string `json:"names,omitempty"`
	Assets []string `json:"assets,omitempty"`
}

type Invitation struct {
	Endpoint    string `json:"endpoint"`
	Certificate string `json:"certificate"`
	Code        string `json:"code"`
}

func (i Invitation) Encode() string {
	b, _ := json.Marshal(i)
	return "coffer-orchard-v2." + base64.RawURLEncoding.EncodeToString(b)
}

func NewToken() string {
	var b [32]byte
	rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}

func validToken(s string) bool {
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
