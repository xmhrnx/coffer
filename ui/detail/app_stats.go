package detail

import (
	"fmt"
	"strconv"
	"time"

	"coffer/internal/vault"
	"coffer/ui/theme"

	"github.com/xmhrnx/giode/v2"
)

func Stats(a *vault.App) giode.Element {
	now := time.Now()
	expiry, color, sub := "—", "theme.text", "Nothing expires"

	if next, ok := a.NextExpiry(now); ok {
		days := int(next.Sub(now).Hours() / 24)
		expiry = fmt.Sprintf("%d days", days)
		sub = next.Format("Jan 2, 2006")
		color = theme.ExpiryColor(next, now)
	}

	if n := a.Expired(now); n > 0 {
		sub = fmt.Sprintf("%d expired", n)
		color = "theme.danger"
	}

	count := func(kinds ...vault.Kind) string { return strconv.Itoa(len(a.ItemsOf(kinds...))) }

	return statistics(count(vault.KindProfile), count(vault.KindP12, vault.KindCertificate), count(vault.KindAPIKey, vault.KindSecret, vault.KindFile), expiry, color, sub)
}
