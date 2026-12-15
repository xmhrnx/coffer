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

	var profiles, certificates, other int
	for _, item := range a.Items {
		switch item.Kind {
		case vault.KindProfile:
			profiles++
		case vault.KindP12, vault.KindCertificate:
			certificates++
		case vault.KindAPIKey, vault.KindSecret, vault.KindFile:
			other++
		}
	}
	return statistics(strconv.Itoa(profiles), strconv.Itoa(certificates), strconv.Itoa(other), expiry, color, sub)
}
