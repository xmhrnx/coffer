package ui

import "github.com/xmhrnx/giode/v2"

// dialogPanel is the shared look of Coffer's dialogs.
var dialogPanel = giode.Styles{
	Background:   "theme.surface",
	BorderRadius: 16,
	BorderWidth:  1,
	BorderColor:  "theme.border",
	Width:        460,
	BoxShadow:    giode.BoxShadow{Y: 24, Blur: 64, Color: "#00000080"},
}

// dialogHeader is a dialog's icon, title and subtitle.
func dialogHeader(iconName, color, title, subtitle string) giode.Element {
	return giode.Row(giode.Styles{Gap: 14, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap, Width: -1},
		giode.Box(giode.Styles{
			Width: 40, Height: 40, BorderRadius: 11, Background: giode.Mix(color, "theme.surface", 0.16),
			Align: giode.AlignCenter, Justify: giode.JustifyCenter,
		}, icon(iconName, 19, color)),
		giode.Stack(giode.Styles{Gap: 3, FlexGrow: 1}, titleLines(title, subtitle)...),
	)
}

// formField is a labelled form control.
func formField(label string, control giode.Element) giode.Element {
	return giode.Stack(giode.Styles{Gap: 6, Width: -1}, giode.Text(label, labelText), control)
}

func titleLines(title, subtitle string) []giode.Element {
	out := []giode.Element{giode.Text(title, giode.Styles{Color: "theme.text", FontSize: 16, FontWeight: giode.FontWeightBold})}
	if subtitle != "" {
		out = append(out, giode.Text(subtitle, giode.Styles{Color: "theme.muted", FontSize: 12.5}))
	}

	return out
}
