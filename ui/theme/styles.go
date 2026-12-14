package theme

import (
	"github.com/xmhrnx/giode/v2"
)

// Text styles shared across screens.
// MonoFont is the typeface for names and values a CI workflow reads.
const MonoFont = "Go Mono"

var (
	TitleText = giode.Styles{Color: "theme.text", FontSize: 22, FontWeight: giode.FontWeightBold}
	MutedText = giode.Styles{Color: "theme.muted", FontSize: 12.5}
	LabelText = giode.Styles{
		Color: "theme.faint", FontSize: 11, FontWeight: giode.FontWeightSemiBold, LetterSpacing: 0.8,
		TextTransform: giode.TextTransformUppercase,
	}
)

// Field is how text fields look in forms.
var Field = giode.Styles{
	Background:   "theme.field",
	BorderColor:  "theme.border",
	BorderRadius: 8,
	Color:        "theme.text",
	FontSize:     13.5,
	Padding:      giode.SymmetricInset(12, 9),
}

// Card is the surface items and panels sit on.
var Card = giode.Styles{
	Background:   "theme.surface",
	BorderColor:  "theme.border",
	BorderWidth:  1,
	BorderRadius: 12,
}

var MonoField = Field.With(giode.Styles{FontFamily: MonoFont})
