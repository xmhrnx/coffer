package controls

import (
	"strings"
	"unicode"
)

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
