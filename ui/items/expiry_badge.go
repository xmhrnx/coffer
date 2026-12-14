package items

import (
	"time"

	"coffer/internal/vault"
	"coffer/ui/theme"

	"github.com/xmhrnx/giode/v2"
)

func expiryBadge(t time.Time) giode.Element {
	now := time.Now()
	color := theme.ExpiryColor(t, now)

	return expiry(color, vault.ExpiryLabel(t, now))
}
