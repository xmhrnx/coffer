package vault

import (
	"strings"
	"testing"
)

func TestGeneratePasswordCharacterTypes(t *testing.T) {
	const lower = "abcdefghijklmnopqrstuvwxyz"
	const upper = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	const digits = "0123456789"
	const symbols = "!#$%&()*+,-./:;<=>?@[]^_{|}~"

	for _, tc := range []struct {
		name    string
		options PasswordOptions
		sets    []string
	}{
		{"lowercase only", PasswordOptions{Length: 1, Lowercase: true}, []string{lower}},
		{"uppercase only", PasswordOptions{Length: 17, Uppercase: true}, []string{upper}},
		{"digits only", PasswordOptions{Length: 8, Digits: true}, []string{digits}},
		{"symbols only", PasswordOptions{Length: 24, Symbols: true}, []string{symbols}},
		{"all types at minimum", PasswordOptions{Length: 4, Lowercase: true, Uppercase: true, Digits: true, Symbols: true}, []string{lower, upper, digits, symbols}},
		{"two types at maximum", PasswordOptions{Length: MaxPasswordLength, Uppercase: true, Digits: true}, []string{upper, digits}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for range 12 {
				password, err := GeneratePassword(tc.options)
				if err != nil || len(password) != tc.options.Length {
					t.Fatalf("got length %d and error %v, want length %d", len(password), err, tc.options.Length)
				}
				allowed := strings.Join(tc.sets, "")
				for _, char := range password {
					if !strings.ContainsRune(allowed, char) {
						t.Fatal("password contains a disabled character type")
					}
				}
				for _, set := range tc.sets {
					if !strings.ContainsAny(password, set) {
						t.Fatal("password is missing an enabled character type")
					}
				}
			}
		})
	}
}

func TestGeneratePasswordRejectsInvalidOptions(t *testing.T) {
	for _, options := range []PasswordOptions{
		{Length: DefaultPasswordLength},
		{Length: 0, Digits: true},
		{Length: 1, Digits: true, Symbols: true},
		{Length: MaxPasswordLength + 1, Lowercase: true},
	} {
		if password, err := GeneratePassword(options); err == nil || password != "" {
			t.Errorf("expected no password and an error for %+v", options)
		}
	}
}
