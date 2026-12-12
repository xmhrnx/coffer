package ui

import (
	"embed"

	"github.com/xmhrnx/giode/v2"
)

//go:embed icons/*.svg
var iconFS embed.FS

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
