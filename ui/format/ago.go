package format

import (
	"time"
)

// Ago says how long before now t was, roughly.
func Ago(t, now time.Time) string {
	d := now.Sub(t)
	switch {
	case d < time.Hour:
		return "just now"
	case d < 24*time.Hour:
		return Count(int(d.Hours()), "hour") + " ago"
	case d < 60*24*time.Hour:
		return Count(int(d.Hours()/24), "day") + " ago"
	case d < 365*24*time.Hour:
		return Count(int(d.Hours()/24/30), "month") + " ago"
	}

	return Count(int(d.Hours()/24/365), "year") + " ago"
}
