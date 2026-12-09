package ui

import (
	"time"

	"github.com/xmhrnx/giode/v2"
)

// clipboardClearAfter is how long a copied secret stays on the clipboard.
const clipboardClearAfter = 60 * time.Second

// clipboardGuard copies secrets and clears them from the clipboard
// again after a while, unless something else was copied since.
type clipboardGuard struct {
	app    *giode.App
	toasts *giode.ToasterElement
	last   string
	gen    int
}

func newClipboardGuard(app *giode.App, toasts *giode.ToasterElement) *clipboardGuard {
	return &clipboardGuard{app: app, toasts: toasts}
}

// copy puts text on the clipboard and says what was copied.
func (c *clipboardGuard) copy(text, what string) {
	c.app.SetClipboard(text)
	c.last = text
	c.gen++
	gen := c.gen
	c.toasts.Show(giode.ToastSuccess, "Copied "+what+" · clears in 60 s")
	time.AfterFunc(clipboardClearAfter, func() {
		c.app.Post(func() {
			if gen == c.gen {
				c.clear()
			}
		})
	})
}

// copyPlain copies text that isn't secret, such as a secret's name.
func (c *clipboardGuard) copyPlain(text string) {
	c.app.SetClipboard(text)
	c.toasts.Show(giode.ToastInfo, "Copied "+text)
}

// clear empties the clipboard if it still holds the last copied secret.
func (c *clipboardGuard) clear() { c.clearThen(nil) }

// holdsSecret reports whether a copied secret may still be on the
// clipboard.
func (c *clipboardGuard) holdsSecret() bool { return c.last != "" }

// clearThen clears the clipboard as clear does, then calls done, if
// non-nil.
func (c *clipboardGuard) clearThen(done func()) {
	last := c.last
	if last == "" {
		if done != nil {
			done()
		}

		return
	}

	c.app.ReadClipboard(func(now string) {
		if now == last {
			c.app.SetClipboard("")
		}

		if c.last == last {
			c.last = ""
		}

		if done != nil {
			done()
		}
	})
}
