package theme

import (
	"github.com/xmhrnx/giode/v2"
)

var SecretsCard = Card.With(giode.Styles{Width: -1, Gap: 0})
var StatTile = Card.With(giode.Styles{Padding: giode.UniformInset(14), Gap: 6, Width: -1})
var ItemCard = Card.With(giode.Styles{Width: -1, Padding: giode.UniformInset(16), Gap: 14})

func AccentColor(i int) string             { return AccentFor(i).From }
func Gradient(i int) *giode.LinearGradient { return AccentFor(i).Gradient(135) }
