package theme

import (
	"time"
)

// ExpiryColor is the status color for an expiry date.
func ExpiryColor(t, now time.Time) string {
	switch {
	case t.IsZero():
		return "theme.muted"
	case t.Before(now):
		return "theme.danger"
	case t.Sub(now) < 30*24*time.Hour:
		return "theme.warning"
	}

	return "theme.success"
}
