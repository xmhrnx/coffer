package settings

import (
	"coffer/ui/theme"

	"github.com/xmhrnx/giode/v2"
)

var settingsRow = giode.Styles{Width: -1, Gap: 16, Wrap: giode.WrapNoWrap, Align: giode.AlignStretch}

var settingsCard = theme.Card.With(giode.Styles{
	FlexGrow: 1, Justify: giode.JustifySpaceBetween, Gap: 10, Padding: giode.UniformInset(14), Background: "theme.raised",
})

var settingsTitle = giode.Styles{Color: "theme.text", FontSize: 14, FontWeight: giode.FontWeightSemiBold}
