package items

import (
	"strings"

	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

func (c CardProps) passwordRow() giode.Element {
	shown := strings.Repeat("•", min(len([]rune(c.Item.Password)), 18))

	eye, tip := "eye", "Show password"
	if c.Revealed {
		shown, eye, tip = c.Item.Password, "eye-off", "Hide password"
	}

	c.Reveal.SetIcon(eye).SetContent(tip)

	label := "Password"
	if c.Item.Kind == vault.KindP12 {
		label = ".p12 password"
	}

	return c.password(label, shown)
}
