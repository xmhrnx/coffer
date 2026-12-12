package vault

import (
	"slices"
	"sort"
	"time"
)

// Kind is what an item holds.
type Kind string

// The kinds of items an app can hold.
const (
	KindProfile     Kind = "profile"     // .mobileprovision / .provisionprofile
	KindP12         Kind = "p12"         // certificate with its private key
	KindCertificate Kind = "certificate" // .cer, public part only
	KindAPIKey      Kind = "apikey"      // App Store Connect .p8
	KindSecret      Kind = "secret"      // a password or token typed in
	KindFile        Kind = "file"        // anything else
)

// Item is one stored asset.
type Item struct {
	ID       string    `json:"id"`
	Kind     Kind      `json:"kind"`
	Name     string    `json:"name"`
	FileName string    `json:"fileName,omitempty"`
	Data     []byte    `json:"data,omitempty"`
	Password string    `json:"password,omitempty"`
	KeyID    string    `json:"keyId,omitempty"`
	IssuerID string    `json:"issuerId,omitempty"`
	Detail   string    `json:"detail,omitempty"` // one line from the parsed file
	Expires  time.Time `json:"expires,omitzero"`
	Added    time.Time `json:"added"`
}

// RemoveItem deletes the item with id.
func (a *App) RemoveItem(id string) {
	for i, it := range a.Items {
		if it.ID == id {
			a.Items = slices.Delete(a.Items, i, i+1)
			return
		}
	}
}

// ItemsOf returns the app's items of the given kinds, newest first.
func (a *App) ItemsOf(kinds ...Kind) []*Item {
	var out []*Item

	for _, it := range a.Items {
		if slices.Contains(kinds, it.Kind) {
			out = append(out, it)
		}
	}

	sort.SliceStable(out, func(i, j int) bool { return out[i].Added.After(out[j].Added) })

	return out
}

// NextExpiry returns the earliest expiry among the app's items that
// haven't expired yet, and false when none expire.
func (a *App) NextExpiry(now time.Time) (time.Time, bool) {
	var next time.Time

	for _, it := range a.Items {
		if it.Expires.IsZero() || it.Expires.Before(now) {
			continue
		}

		if next.IsZero() || it.Expires.Before(next) {
			next = it.Expires
		}
	}

	return next, !next.IsZero()
}

// Expired counts the app's items past their expiry.
func (a *App) Expired(now time.Time) int {
	n := 0

	for _, it := range a.Items {
		if !it.Expires.IsZero() && it.Expires.Before(now) {
			n++
		}
	}

	return n
}
