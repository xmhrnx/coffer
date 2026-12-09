package vault

import (
	"crypto/rand"
	"errors"
	"fmt"
)

const (
	DefaultPasswordLength = 32
	MaxPasswordLength     = 128
)

// PasswordOptions selects the length and character sets of a generated password.
type PasswordOptions struct {
	Length                                int
	Lowercase, Uppercase, Digits, Symbols bool
}

// GeneratePassword draws uniformly from passwords of the requested length that
// contain at least one character from each enabled set.
func GeneratePassword(o PasswordOptions) (string, error) {
	var alphabet string
	var classes []byte
	count := 0
	for _, set := range []struct {
		enabled bool
		chars   string
	}{
		{o.Lowercase, "abcdefghijklmnopqrstuvwxyz"},
		{o.Uppercase, "ABCDEFGHIJKLMNOPQRSTUVWXYZ"},
		{o.Digits, "0123456789"},
		{o.Symbols, "!#$%&()*+,-./:;<=>?@[]^_{|}~"},
	} {
		if !set.enabled {
			continue
		}
		bit := byte(1 << count)
		count++
		for range set.chars {
			classes = append(classes, bit)
		}
		alphabet += set.chars
	}
	if alphabet == "" {
		return "", errors.New("select at least one character type")
	}
	if o.Length < count || o.Length > MaxPasswordLength {
		return "", fmt.Errorf("length must be between %d and %d for the selected character types", count, MaxPasswordLength)
	}

	want := byte((1 << count) - 1)
	limit := 256 - 256%len(alphabet)
	password := make([]byte, o.Length)
	for {
		var seen byte
		i := 0
		for i < len(password) {
			r := randomByte()
			if int(r) >= limit {
				continue
			}
			j := int(r) % len(alphabet)
			password[i] = alphabet[j]
			seen |= classes[j]
			i++
		}
		if seen == want {
			return string(password), nil
		}
	}
}

func randomByte() byte {
	var b [1]byte
	rand.Read(b[:])
	return b[0]
}
