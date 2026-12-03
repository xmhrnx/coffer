package ui

import (
	"gioui.org/layout"
	"github.com/xmhrnx/giode"

	"coffer/ui/platform"
)

// lockScreen is shown while the vault is locked: one button that asks
// macOS for Touch ID or the login password.
type lockScreen struct {
	root   *Root
	unlock *giode.PressableElement
	pulse  *giode.KeyframeAnimation
	spin   giode.Element
	asked  bool
}

func newLockScreen(r *Root) *lockScreen {
	l := &lockScreen{root: r}
	l.spin = giode.Spinner(giode.Styles{Width: 18, Height: 18, Color: "theme.onprimary"})
	l.unlock = giode.Pressable(l.button).Label("Unlock").OnPrimaryClick(func(giode.ClickEvent) { r.Unlock() })
	l.pulse = giode.Keyframes(2400e6,
		giode.Keyframe{At: 0, Styles: giode.Styles{Transform: giode.Transform{Scale: 1}}},
		giode.Keyframe{At: 0.5, Styles: giode.Styles{Transform: giode.Transform{Scale: 1.06}}},
		giode.Keyframe{At: 1, Styles: giode.Styles{Transform: giode.Transform{Scale: 1}}},
	).Repeat(0)
	return l
}

// Layout draws the screen, asking to unlock once when it first shows.
func (l *lockScreen) Layout(gtx layout.Context) layout.Dimensions {
	if !l.asked {
		l.asked = true
		giode.AfterLayout(l.root.Unlock)
	}
	return l.view().Layout(gtx)
}

func (l *lockScreen) view() giode.Element {
	r := l.root
	status := giode.Text("Your provisioning profiles, certificates and passwords are encrypted. "+
		"The key never leaves your Mac's Keychain.",
		giode.Styles{Color: "theme.muted", FontSize: 13.5, TextAlign: giode.TextAlignCenter, MaxWidth: 380, LineHeight: 20})
	var note giode.Element = giode.Text("Use "+platform.UnlockMethod()+" or your Mac password",
		giode.Styles{Color: "theme.faint", FontSize: 12})
	if r.lockErr != "" {
		note = giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter},
			icon("alert", 14, "theme.danger"),
			giode.Text(r.lockErr, giode.Styles{Color: "theme.danger", FontSize: 12.5, MaxWidth: 420}))
	}
	return giode.Stack(giode.Styles{
		Width: -1, Height: -1, Align: giode.AlignCenter, Justify: giode.JustifyCenter,
		BackgroundGradient: giode.Linear(180, "theme.background", giode.Mix("theme.primary", "theme.background", 0.07)),
	},
		l.emblem(),
		giode.Box(giode.Styles{Height: 28}),
		giode.Text("Coffer is locked", giode.Styles{Color: "theme.text", FontSize: 26, FontWeight: giode.FontWeightBold}),
		giode.Box(giode.Styles{Height: 10}),
		status,
		giode.Box(giode.Styles{Height: 32}),
		l.unlock,
		giode.Box(giode.Styles{Height: 14}),
		note,
	)
}

// emblem is the app's mark: a shield in a glowing gradient tile.
func (l *lockScreen) emblem() giode.Element {
	glow := giode.Box(giode.Styles{
		Width: 132, Height: 132, BorderRadius: 66,
		Background: giode.Mix("theme.primary", "theme.background", 0.10),
		Align:      giode.AlignCenter, Justify: giode.JustifyCenter,
	}, giode.Box(giode.Styles{
		Width: 92, Height: 92, BorderRadius: 26,
		BackgroundGradient: giode.Linear(140, "#8B93FF", "#5B45E0"),
		BoxShadow:          giode.BoxShadow{Y: 14, Blur: 36, Color: "#5B45E066"},
		Align:              giode.AlignCenter, Justify: giode.JustifyCenter,
	}, icon("shield", 46, "#FFFFFF")))
	return giode.Box(giode.Styles{}, glow).Animation(l.pulse)
}

func (l *lockScreen) button(s giode.PressState) giode.Element {
	r := l.root
	bg := "theme.primary"
	if s.Hovered {
		bg = giode.Mix("#ffffff", "theme.primary", 0.12)
	}
	label := "Unlock with " + platform.UnlockMethod()
	var lead giode.Element = icon("fingerprint", 20, "theme.onprimary")
	if r.unlocking {
		label = "Waiting for you…"
		lead = l.spin
	}
	return giode.Row(giode.Styles{
		Gap: 10, Align: giode.AlignCenter, Padding: giode.SymmetricInset(26, 13),
		Background: bg, BorderRadius: 12, Cursor: giode.CursorPointer,
		BoxShadow: giode.BoxShadow{Y: 8, Blur: 24, Color: "#4F46E540"},
	}, lead, giode.Text(label, giode.Styles{Color: "theme.onprimary", FontSize: 15, FontWeight: giode.FontWeightSemiBold}))
}
