package ui

import (
	"coffer/ui/platform"
	"coffer/ui/shell"

	"github.com/xmhrnx/giode/v2"
)

// lockScreen is shown while the vault is locked: one button that asks
// macOS for Touch ID or the login password.
type lockScreen struct {
	root   *Root
	unlock *giode.PressableElement
	method string
	asked  bool
}

func newLockScreen(r *Root) *lockScreen {
	l := &lockScreen{root: r}
	l.unlock = giode.Pressable(l.button).Label("Unlock").OnPrimaryClick(func(giode.ClickEvent) { r.Unlock() })
	return l
}

// screen builds the screen, asking to unlock once when it first shows.
func (l *lockScreen) screen() giode.Element {
	// Checking biometric availability creates a native authentication context
	// on macOS. Only query it once per lock, never on each paint.
	if l.method == "" {
		l.method = platform.UnlockMethod()
	}
	if !l.asked {
		l.asked = true
		giode.AfterLayout(l.root.Unlock)
	}

	return shell.Lock(l.method, l.root.lockErr, l.unlock)
}

func (l *lockScreen) button(s giode.PressState) giode.Element {
	return shell.UnlockButton(s, l.method, l.root.cancelUnlock != nil)
}
