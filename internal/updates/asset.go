package updates

import (
	"crypto/sha256"
	"encoding/hex"
	"runtime"
	"strings"

	"golang.org/x/mod/semver"
)

type asset struct {
	Name   string `json:"name"`
	State  string `json:"state"`
	Size   int64  `json:"size"`
	Digest string `json:"digest"`
}

type target struct{ kind, arch string }

func platform() target {
	return target{packageKind(), runtime.GOARCH}
}

// Only accept the filenames produced by Coffer's release workflow.
func (t target) matches(name, tag string) bool {
	v := strings.TrimPrefix(semver.Canonical(version(tag)), "v")
	if t.arch != "arm64" && t.arch != "amd64" {
		return false
	}
	switch t.kind {
	case "dmg":
		return name == "Coffer-"+v+"-universal.dmg"
	case "setup":
		return name == "Coffer-"+v+"-"+t.arch+"-setup.exe"
	case "deb":
		return numbered(name, "coffer_"+v+"-", "_"+t.arch+".deb")
	case "rpm":
		arch := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[t.arch]
		return numbered(name, "coffer-"+v+"-", "."+arch+".rpm")
	}
	return false
}

func numbered(name, prefix, suffix string) bool {
	n, ok := strings.CutPrefix(name, prefix)
	if !ok {
		return false
	}
	n, ok = strings.CutSuffix(n, suffix)
	return ok && n != "" && strings.Trim(n, "0123456789") == ""
}

func selectAsset(assets []asset, tag string, t target) asset {
	for _, a := range assets {
		if a.State != "uploaded" || !t.matches(a.Name, tag) || a.Size <= 0 || a.Size > 256<<20 {
			continue
		}
		digest, ok := strings.CutPrefix(a.Digest, "sha256:")
		if !ok || len(digest) != sha256.Size*2 {
			continue
		}
		if _, err := hex.DecodeString(digest); err == nil {
			return a
		}
	}
	return asset{}
}

func (r Release) Available() bool { return r.asset.Name != "" }
