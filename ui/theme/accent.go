package theme

import (
	"github.com/xmhrnx/giode/v2"
)

// accent is a pair of colors an app's monogram and the window frame are
// painted with while the app is selected.
type Accent struct{ From, To string }

// Accents are the colors an app can pick; App.Color indexes them.
var Accents = []Accent{
	{"#6366F1", "#A855F7"}, // indigo
	{"#0EA5E9", "#6366F1"}, // sky
	{"#10B981", "#14B8A6"}, // emerald
	{"#F59E0B", "#EF4444"}, // ember
	{"#EC4899", "#8B5CF6"}, // orchid
	{"#06B6D4", "#3B82F6"}, // lagoon
	{"#F43F5E", "#F97316"}, // coral
	{"#84CC16", "#10B981"}, // lime
}

func AccentFor(i int) Accent {
	if i < 0 || i >= len(Accents) {
		return Accents[0]
	}

	return Accents[i]
}

func (a Accent) Gradient(angle float32) *giode.LinearGradient {
	return giode.Linear(angle, a.From, a.To)
}

func AccentColor(i int) string             { return AccentFor(i).From }
func Gradient(i int) *giode.LinearGradient { return AccentFor(i).Gradient(135) }

func AvatarShadow(color int) giode.BoxShadow {
	return giode.BoxShadow{Y: 8, Blur: 22, Color: AccentColor(color) + "55"}
}
