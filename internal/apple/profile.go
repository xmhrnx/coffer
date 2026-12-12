package apple

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ProfileType is the distribution method a provisioning profile allows.
type ProfileType string

// The profile types Xcode and the developer portal distinguish.
const (
	ProfileDevelopment ProfileType = "Development"
	ProfileAdHoc       ProfileType = "Ad Hoc"
	ProfileAppStore    ProfileType = "App Store"
	ProfileEnterprise  ProfileType = "Enterprise"
	ProfileDeveloperID ProfileType = "Developer ID"
)

// Profile is what a .mobileprovision or .provisionprofile says about itself.
type Profile struct {
	Name          string
	UUID          string
	AppIDName     string
	ApplicationID string // the entitlement, "TEAMID.com.example.app"
	TeamID        string
	TeamName      string
	Platforms     []string
	Type          ProfileType
	Devices       int
	Push          string // aps-environment: "development", "production" or ""
	Created       time.Time
	Expires       time.Time
}

// BundleID returns the application identifier without its team prefix.
func (p Profile) BundleID() string {
	if _, id, ok := strings.Cut(p.ApplicationID, "."); ok {
		return id
	}

	return p.ApplicationID
}

// ErrNotProfile is returned for data that holds no provisioning profile.
var ErrNotProfile = errors.New("not a provisioning profile")

// ParseProfile reads a provisioning profile: a CMS envelope around an
// XML property list, which is read in place without checking the
// signature (the profile is only described, never trusted).
func ParseProfile(data []byte) (Profile, error) {
	start := bytes.Index(data, []byte("<?xml"))

	end := bytes.LastIndex(data, []byte("</plist>"))
	if start < 0 || end < start {
		return Profile{}, ErrNotProfile
	}

	v, err := decodePlist(data[start : end+len("</plist>")])
	if err != nil {
		return Profile{}, fmt.Errorf("%w: %w", ErrNotProfile, err)
	}

	root, ok := v.(map[string]any)
	if !ok || str(root["UUID"]) == "" {
		return Profile{}, ErrNotProfile
	}

	ents, _ := root["Entitlements"].(map[string]any)

	p := Profile{
		Name:          str(root["Name"]),
		UUID:          str(root["UUID"]),
		AppIDName:     str(root["AppIDName"]),
		TeamName:      str(root["TeamName"]),
		ApplicationID: firstNonEmpty(str(ents["application-identifier"]), str(ents["com.apple.application-identifier"])),
		Push:          firstNonEmpty(str(ents["aps-environment"]), str(ents["com.apple.developer.aps-environment"])),
		Platforms:     strs(root["Platform"]),
		Created:       tm(root["CreationDate"]),
		Expires:       tm(root["ExpirationDate"]),
	}
	if ids := strs(root["TeamIdentifier"]); len(ids) > 0 {
		p.TeamID = ids[0]
	}

	devices, _ := root["ProvisionedDevices"].([]any)
	p.Devices = len(devices)
	allDevices, _ := root["ProvisionsAllDevices"].(bool)

	debuggable, _ := ents["get-task-allow"].(bool)
	if !debuggable {
		debuggable, _ = ents["com.apple.security.get-task-allow"].(bool)
	}

	macOnly := len(p.Platforms) > 0 && p.Platforms[0] == "OSX"
	switch {
	case debuggable:
		p.Type = ProfileDevelopment
	case allDevices && macOnly:
		p.Type = ProfileDeveloperID
	case allDevices:
		p.Type = ProfileEnterprise
	case p.Devices > 0:
		p.Type = ProfileAdHoc
	default:
		p.Type = ProfileAppStore
	}

	return p, nil
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func strs(v any) []string {
	list, _ := v.([]any)

	out := make([]string, 0, len(list))
	for _, e := range list {
		if s, ok := e.(string); ok {
			out = append(out, s)
		}
	}

	return out
}

func tm(v any) time.Time {
	t, _ := v.(time.Time)
	return t
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}

	return ""
}
