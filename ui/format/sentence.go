package format

import (
	"strings"
	"unicode/utf8"
)

// Sentence capitalizes msg's first letter.
func Sentence(msg string) string {
	if msg == "" {
		return msg
	}

	_, n := utf8.DecodeRuneInString(msg)
	return strings.ToUpper(msg[:n]) + msg[n:]
}
