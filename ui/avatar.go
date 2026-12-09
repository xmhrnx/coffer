package ui

import (
	"strings"
	"unicode"

	"gioui.org/unit"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// avatar is an app's monogram on its accent gradient.
func avatar(name string, color, size int) giode.Element {
	return giode.Box(giode.Styles{
		Width: properties.Width(size), Height: properties.Height(size),
		BorderRadius:       properties.BorderRadius(size * 2 / 7),
		BackgroundGradient: accentFor(color).gradient(135),
		Align:              giode.AlignCenter,
		Justify:            giode.JustifyCenter,
	}, giode.Text(initials(name), giode.Styles{
		Color: "#FFFFFF", FontSize: unit.Sp(float32(size) * 0.38), FontWeight: giode.FontWeightBold,
	}))
}

func initials(name string) string {
	var out []rune

	for w := range strings.FieldsSeq(name) {
		for _, r := range w {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				out = append(out, unicode.ToUpper(r))
				break
			}
		}

		if len(out) == 2 {
			break
		}
	}

	if len(out) == 0 {
		return "?"
	}

	return string(out)
}
