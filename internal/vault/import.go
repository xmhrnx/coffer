package vault

import (
	"coffer/internal/apple"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// KindForFile guesses an item's kind from its file name.
func KindForFile(name string) Kind {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".mobileprovision", ".provisionprofile":
		return KindProfile
	case ".p12", ".pfx":
		return KindP12
	case ".cer", ".crt", ".pem", ".der":
		return KindCertificate
	case ".p8":
		return KindAPIKey
	}

	return KindFile
}

// Describe reads a file item's contents and fills in its name, detail
// line, expiry and key ID. For a .p12 it checks the password, failing
// with apple.ErrWrongPassword when it doesn't open the file.
func Describe(it *Item) error {
	switch it.Kind {
	case KindProfile:
		p, err := apple.ParseProfile(it.Data)
		if err != nil {
			return err
		}

		it.Name = orDefault(it.Name, p.Name)
		it.Expires = p.Expires
		it.Detail = joinNonEmpty(" · ", string(p.Type), p.BundleID(), devices(p.Devices))
	case KindP12:
		c, err := apple.ParseP12(it.Data, it.Password)
		if err != nil {
			return err
		}

		describeCert(it, c)
	case KindCertificate:
		c, err := apple.ParseCER(it.Data)
		if err != nil {
			return err
		}

		describeCert(it, c)
	case KindAPIKey:
		id, err := apple.ParseAPIKey(it.FileName, it.Data)
		if err != nil {
			return err
		}

		if it.KeyID == "" {
			it.KeyID = id
		}

		it.Name = orDefault(it.Name, "App Store Connect API key")
	}

	it.Name = orDefault(it.Name, strings.TrimSuffix(it.FileName, filepath.Ext(it.FileName)))

	return nil
}

func describeCert(it *Item, c apple.Certificate) {
	it.Name = orDefault(it.Name, c.CommonName)
	it.Expires = c.Expires
	it.Detail = joinNonEmpty(" · ", c.Kind, c.TeamID, "Serial "+short(c.Serial))
}

// ExpiryLabel describes when an expiry falls, relative to now.
func ExpiryLabel(t, now time.Time) string {
	if t.IsZero() {
		return ""
	}

	days := int(t.Sub(now).Hours() / 24)
	switch {
	case t.Before(now):
		return "Expired " + t.Format("Jan 2, 2006")
	case days == 0:
		return "Expires today"
	case days == 1:
		return "Expires tomorrow"
	case days < 60:
		return fmt.Sprintf("Expires in %d days", days)
	}

	return "Expires " + t.Format("Jan 2, 2006")
}

func devices(n int) string {
	switch n {
	case 0:
		return ""
	case 1:
		return "1 device"
	}

	return fmt.Sprintf("%d devices", n)
}

func short(s string) string {
	if len(s) > 12 {
		return s[:12] + "…"
	}

	return s
}

func orDefault(v, def string) string {
	if strings.TrimSpace(v) != "" {
		return v
	}

	return def
}

func joinNonEmpty(sep string, parts ...string) string {
	var out []string

	for _, p := range parts {
		if p != "" && p != "Serial " {
			out = append(out, p)
		}
	}

	return strings.Join(out, sep)
}
