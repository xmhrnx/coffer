package ui

import (
	"embed"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/styles/properties"
)

//go:embed icons/*.svg
var iconFS embed.FS

// accent is a pair of colors an app's monogram and the window frame are
// painted with while the app is selected.
type accent struct{ from, to string }

// accents are the colors an app can pick; App.Color indexes them.
var accents = []accent{
	{"#6366F1", "#A855F7"}, // indigo
	{"#0EA5E9", "#6366F1"}, // sky
	{"#10B981", "#14B8A6"}, // emerald
	{"#F59E0B", "#EF4444"}, // ember
	{"#EC4899", "#8B5CF6"}, // orchid
	{"#06B6D4", "#3B82F6"}, // lagoon
	{"#F43F5E", "#F97316"}, // coral
	{"#84CC16", "#10B981"}, // lime
}

func accentFor(i int) accent {
	if i < 0 || i >= len(accents) {
		return accents[0]
	}
	return accents[i]
}

func (a accent) gradient(angle float32) *giode.LinearGradient {
	return giode.Linear(angle, a.from, a.to)
}

// setupTheme installs Coffer's palettes, fonts and icons.
func setupTheme() error {
	giode.UseGofont()
	dark := giode.DefaultDarkPalette
	dark.Primary = "#7C83FF"
	dark.OnPrimary = "#FFFFFF"
	dark.Background = "#0C0D11"
	dark.Surface = "#15171E"
	dark.Text = "#ECEDF3"
	dark.Muted = "#8A8FA3"
	dark.Border = "#252834"
	dark.Success = "#3DD68C"
	dark.Warning = "#F5B544"
	dark.Danger = "#F26B6B"
	dark.Info = "#5AB0FF"
	dark.Custom = map[string]giode.Color{
		"sidebar":  "#101217",
		"raised":   "#1B1E27",
		"hover":    "#1E2130",
		"field":    "#0E1015",
		"selected": "#1F2233",
		"faint":    "#5D6275",
	}
	light := giode.DefaultLightPalette
	light.Primary = "#5A62F0"
	light.OnPrimary = "#FFFFFF"
	light.Background = "#F5F6FA"
	light.Surface = "#FFFFFF"
	light.Text = "#14161C"
	light.Muted = "#666B80"
	light.Border = "#E2E4EB"
	light.Success = "#169B62"
	light.Warning = "#C27C0E"
	light.Danger = "#D93C3C"
	light.Info = "#2B7FD6"
	light.Custom = map[string]giode.Color{
		"sidebar":  "#ECEEF3",
		"raised":   "#FFFFFF",
		"hover":    "#E4E6EE",
		"field":    "#F1F2F6",
		"selected": "#E1E3F5",
		"faint":    "#9A9EB0",
	}
	giode.SetPalette(giode.ModeDark, dark)
	giode.SetPalette(giode.ModeLight, light)
	giode.SetMode(giode.ModeDark)
	return giode.RegisterIconsFS(iconFS, "icons")
}

// icon draws a registered icon at size dp.
func icon(name string, size int, color string) giode.Element {
	return giode.Icon(name, giode.Styles{Width: properties.Width(size), Height: properties.Height(size), Color: color})
}

// Text styles shared across screens.
var (
	titleText = giode.Styles{Color: "theme.text", FontSize: 22, FontWeight: giode.FontWeightBold}
	bodyText  = giode.Styles{Color: "theme.text", FontSize: 13.5}
	mutedText = giode.Styles{Color: "theme.muted", FontSize: 12.5}
	monoText  = giode.Styles{Color: "theme.muted", FontSize: 12, FontFamily: "Go Mono"}
	labelText = giode.Styles{Color: "theme.faint", FontSize: 11, FontWeight: giode.FontWeightSemiBold, LetterSpacing: 0.8,
		TextTransform: giode.TextTransformUppercase}
)

// fieldStyles is how text fields look in forms.
var fieldStyles = giode.Styles{
	Background:   "theme.field",
	BorderColor:  "theme.border",
	BorderRadius: 8,
	Color:        "theme.text",
	FontSize:     13.5,
	Padding:      giode.SymmetricInset(12, 9),
}

// card is the surface items and panels sit on.
var card = giode.Styles{
	Background:   "theme.surface",
	BorderColor:  "theme.border",
	BorderWidth:  1,
	BorderRadius: 12,
}
