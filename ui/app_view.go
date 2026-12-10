package ui

import (
	"coffer/internal/vault"
	"fmt"
	"strconv"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// section groups an app's items of some kinds under a heading.
type section struct {
	title string
	kinds []vault.Kind
}

var sections = []section{
	{"Provisioning profiles", []vault.Kind{vault.KindProfile}},
	{"Certificates", []vault.Kind{vault.KindP12, vault.KindCertificate}},
	{"App Store Connect keys", []vault.Kind{vault.KindAPIKey}},
	{"Passwords & files", []vault.Kind{vault.KindSecret, vault.KindFile}},
}

// appView shows the selected app: its details and everything it holds.
type appView struct {
	root    *Root
	scroll  *giode.ScrollElement
	add     *pillButton
	addMore *pillButton
	edit    *iconButton
	orchard *pillButton
	remove  *iconButton
	first   *pillButton
	secrets *secretsSection
}

func newAppView(r *Root) *appView {
	v := &appView{root: r}
	v.scroll = giode.Scroll(v.content, giode.Styles{ScrollBar: giode.ScrollBar{Width: 6, AutoHide: true, ThumbColor: "theme.border"}})
	v.add = newPillButton("Add item", "plus", tonePrimary).handle(func() {
		if a := r.selected(); a != nil {
			r.itemDlg.open(a)
		}
	})
	v.addMore = newPillButton("Choose files…", "upload", toneQuiet).handle(func() {
		if a := r.selected(); a != nil {
			r.itemDlg.open(a)
		}
	})
	v.edit = newIconButton("pencil", "Edit app").handle(func() {
		if a := r.selected(); a != nil {
			r.appDlg.openEdit(a)
		}
	})
	v.orchard = newPillButton("Connect Orchard", "link", toneQuiet).handle(func() {
		if a := r.selected(); a != nil && !a.IsGlobals() {
			r.orchardDlg.open(r.data, a)
		}
	})
	v.remove = newIconButton("trash", "Delete app").dangerous().handle(func() {
		if a := r.selected(); a != nil {
			r.deleteApp(a)
		}
	})
	v.secrets = newSecretsSection(r)
	v.first = newPillButton("Add your first app", "plus", tonePrimary).large().handle(func() { r.appDlg.openNew() })

	return v
}

// reset scrolls back to the top, for a newly selected app.
func (v *appView) reset() { v.scroll.ScrollTo(0) }

func (v *appView) view() giode.Element {
	r := v.root

	var body giode.Element
	if r.selected() == nil {
		body = v.welcome()
	} else {
		body = v.scroll
	}

	st := giode.Styles{FlexGrow: 1, Height: -1, Background: "theme.background", BorderWidth: 0}
	if _, dragging := r.app.FileDrag(); dragging && r.selected() != nil {
		return giode.Box(st, body, v.dropOverlay())
	}

	return giode.Box(st, body)
}

func (v *appView) content() giode.Element {
	a := v.root.selected()
	if a == nil {
		return giode.Box(giode.Styles{})
	}

	kids := []giode.Element{v.header(a), v.stats(a), v.secrets.view(a)}
	anyItems := false

	for _, s := range sections {
		items := a.ItemsOf(s.kinds...)
		if len(items) == 0 {
			continue
		}

		anyItems = true

		kids = append(kids, v.section(a, s.title, items))
	}

	if !anyItems {
		kids = append(kids, v.emptyApp(a))
	}

	return giode.Stack(giode.Styles{Width: -1, MaxWidth: 980, Gap: 26, Padding: giode.Inset{Top: 28, Left: 36, Right: 36, Bottom: 48}}, kids...)
}

func (v *appView) header(a *vault.App) giode.Element {
	if a.IsGlobals() {
		return giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Gap: 18, Wrap: giode.WrapNoWrap},
			globalsTile(64),
			giode.Stack(giode.Styles{FlexGrow: 1, Gap: 6},
				giode.Text("Globals", titleText),
				giode.Text("Certificates, keys and secrets every app shares — one App Store Connect key, one distribution identity.",
					giode.Styles{Color: "theme.muted", FontSize: 13, MaxWidth: 560}),
			),
			v.add,
		)
	}

	chips := []giode.Element{}
	if a.BundleID != "" {
		chips = append(chips, chip("package", a.BundleID))
	}

	if a.TeamID != "" {
		chips = append(chips, chip("certificate", "Team "+a.TeamID))
	}

	if a.GitHubRepo != "" {
		chips = append(chips, chip("git-branch", a.GitHubRepo))
	}

	if a.GitLabProject != "" && a.GitLabProject != a.GitHubRepo {
		chips = append(chips, chip("git-branch", a.GitLabProject))
	}

	info := []giode.Element{
		giode.Text(a.Name, titleText),
		giode.Row(giode.Styles{Gap: 8}, chips...),
	}
	if a.Notes != "" {
		info = append(info, giode.Text(a.Notes, giode.Styles{Color: "theme.muted", FontSize: 13, MaxWidth: 560}))
	}

	orchardLabel := "Connect Orchard"
	if _, _, paired := v.root.orchard.grant(v.root.data, a); paired {
		orchardLabel = "Orchard"
	}
	return giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Gap: 18, Wrap: giode.WrapNoWrap},
		giode.Box(giode.Styles{BoxShadow: giode.BoxShadow{Y: 8, Blur: 22, Color: accentFor(a.Color).from + "55"}, BorderRadius: 18},
			avatar(a.Name, a.Color, 64)),
		giode.Stack(giode.Styles{FlexGrow: 1, Gap: 8}, info...),
		giode.Row(giode.Styles{Gap: 4, Align: giode.AlignCenter}, v.orchard.set(orchardLabel, "link"), v.edit, v.remove, giode.Box(giode.Styles{Width: 6}), v.add),
	)
}

func (v *appView) stats(a *vault.App) giode.Element {
	now := time.Now()
	expiry, color, sub := "—", "theme.text", "Nothing expires"

	if next, ok := a.NextExpiry(now); ok {
		days := int(next.Sub(now).Hours() / 24)
		expiry = fmt.Sprintf("%d days", days)
		sub = next.Format("Jan 2, 2006")
		color = expiryColor(next, now)
	}

	if n := a.Expired(now); n > 0 {
		sub = fmt.Sprintf("%d expired", n)
		color = "theme.danger"
	}

	count := func(kinds ...vault.Kind) string { return strconv.Itoa(len(a.ItemsOf(kinds...))) }

	return giode.Grid(giode.Styles{Width: -1, GridColumns: "repeat(4, 1fr)", Gap: 12},
		statTile("profile", "Provisioning", count(vault.KindProfile), "theme.text", "Profiles"),
		statTile("certificate", "Certificates", count(vault.KindP12, vault.KindCertificate), "theme.text", "Signing identities"),
		statTile("key", "Keys & secrets", count(vault.KindAPIKey, vault.KindSecret, vault.KindFile), "theme.text", "API keys, passwords"),
		statTile("clock", "Next expiry", expiry, color, sub),
	)
}

func statTile(iconName, label, value, color, sub string) giode.Element {
	return giode.Stack(card.With(giode.Styles{Padding: giode.UniformInset(14), Gap: 6, Width: -1}),
		giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter},
			icon(iconName, 14, "theme.faint"),
			giode.Text(label, labelText),
		),
		giode.Text(value, giode.Styles{Color: color, FontSize: 22, FontWeight: giode.FontWeightBold}),
		giode.Text(sub, giode.Styles{Color: "theme.muted", FontSize: 11.5, TextOverflow: giode.TextOverflowEllipsis}),
	)
}

func (v *appView) section(a *vault.App, title string, items []*vault.Item) giode.Element {
	r := v.root

	cards := make([]giode.Element, 0, len(items))
	for _, it := range items {
		c := giode.Keyed(v, it.ID, func() *itemCard { return newItemCard(r) })
		cards = append(cards, c.with(a, it))
	}

	return giode.Stack(giode.Styles{Width: -1, Gap: 10},
		giode.Row(giode.Styles{Gap: 8, Align: giode.AlignCenter},
			giode.Text(title, giode.Styles{Color: "theme.text", FontSize: 14, FontWeight: giode.FontWeightSemiBold}),
			giode.Box(giode.Styles{Padding: giode.SymmetricInset(7, 1), BorderRadius: 99, Background: "theme.raised"},
				giode.Text(strconv.Itoa(len(items)), giode.Styles{Color: "theme.muted", FontSize: 11.5})),
		),
		giode.Stack(giode.Styles{Width: -1, Gap: 10}, cards...),
	)
}

func (v *appView) emptyApp(a *vault.App) giode.Element {
	return giode.Stack(giode.Styles{
		Width: -1, Align: giode.AlignCenter, Gap: 10, Padding: giode.UniformInset(40),
		BorderRadius: 14, BorderWidth: 1, BorderColor: "theme.border", Background: "theme.surface",
	},
		giode.Box(giode.Styles{
			Width: 52, Height: 52, BorderRadius: 14, Background: giode.Mix(accentFor(a.Color).from, "theme.surface", 0.15),
			Align: giode.AlignCenter, Justify: giode.JustifyCenter,
		}, icon("upload", 24, accentFor(a.Color).from)),
		giode.Text("Drop signing files here", giode.Styles{Color: "theme.text", FontSize: 15, FontWeight: giode.FontWeightSemiBold}),
		giode.Text(".mobileprovision · .provisionprofile · .p12 · .cer · .p8 — or add a password", mutedText),
		giode.Box(giode.Styles{Height: 4}),
		v.addMore,
	)
}

func (v *appView) welcome() giode.Element {
	return giode.Stack(giode.Styles{Width: -1, Height: -1, Align: giode.AlignCenter, Justify: giode.JustifyCenter, Gap: 12},
		giode.Box(giode.Styles{
			Width: 72, Height: 72, BorderRadius: 20, BackgroundGradient: accents[0].gradient(135),
			Align: giode.AlignCenter, Justify: giode.JustifyCenter,
		}, icon("package", 34, "#FFFFFF")),
		giode.Box(giode.Styles{Height: 6}),
		giode.Text("Keep every app's signing kit in one place", giode.Styles{Color: "theme.text", FontSize: 20, FontWeight: giode.FontWeightBold}),
		giode.Text("Profiles, certificates, their passwords and API keys — encrypted, and a click away as base64.",
			giode.Styles{Color: "theme.muted", FontSize: 13.5, MaxWidth: 440, TextAlign: giode.TextAlignCenter}),
		giode.Box(giode.Styles{Height: 10}),
		v.first,
	)
}

func (v *appView) dropOverlay() giode.Element {
	a := v.root.selected()
	ac := accentFor(a.Color)

	return giode.Box(giode.Styles{
		Position: giode.PositionAbsolute, Top: 12, Left: 12, Right: 12, Bottom: 12, ZIndex: 10,
		BorderRadius: 16, BorderWidth: 2, BorderColor: ac.from, Background: giode.Mix(ac.from, "theme.background", 0.10),
		Align: giode.AlignCenter, Justify: giode.JustifyCenter, FlexDirection: giode.FlexDirectionColumn, Gap: 10,
	},
		icon("upload", 34, ac.from),
		giode.Text("Drop to add to "+a.Name, giode.Styles{Color: "theme.text", FontSize: 16, FontWeight: giode.FontWeightSemiBold}),
	)
}

// globalsTile is the Globals entry's mark.
func globalsTile(size int) giode.Element {
	return giode.Box(giode.Styles{
		Width: properties.Width(size), Height: properties.Height(size), BorderRadius: properties.BorderRadius(size * 2 / 7),
		BackgroundGradient: giode.Linear(135, "#475569", "#1E293B"), Align: giode.AlignCenter, Justify: giode.JustifyCenter,
	}, icon("globe", size/2, "#E2E8F0"))
}

func chip(iconName, text string) giode.Element {
	return giode.Row(giode.Styles{
		Gap: 6, Align: giode.AlignCenter, Padding: giode.SymmetricInset(9, 4), BorderRadius: 7,
		Background: "theme.raised", BorderWidth: 1, BorderColor: "theme.border",
	}, icon(iconName, 13, "theme.faint"), giode.Text(text, giode.Styles{Color: "theme.muted", FontSize: 12, FontFamily: monoFont}))
}

// expiryColor is the status color for an expiry date.
func expiryColor(t, now time.Time) string {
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
