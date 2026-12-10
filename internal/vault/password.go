package vault

import (
	"crypto/rand"
	"errors"
	"fmt"
)

const (
	DefaultPasswordLength = 56
	MaxPasswordLength     = 128
)

// PasswordOptions selects the length and character sets of a generated password.
type PasswordOptions struct {
	Length    int  `json:"length"`
	Lowercase bool `json:"lowercase"`
	Uppercase bool `json:"uppercase"`
	Digits    bool `json:"digits"`
	Symbols   bool `json:"symbols"`
}

func DefaultPasswordOptions() PasswordOptions {
	return PasswordOptions{Length: DefaultPasswordLength, Lowercase: true, Uppercase: true, Digits: true}
}

// PasswordOptions returns the vault-wide generator preferences.
func (d *Data) PasswordOptions() PasswordOptions {
	if d != nil && d.PasswordDefaults != nil && d.PasswordDefaults.Validate() == nil {
		return *d.PasswordDefaults
	}
	return DefaultPasswordOptions()
}

func (o PasswordOptions) sets() []string {
	var sets []string
	if o.Lowercase {
		sets = append(sets, "abcdefghijklmnopqrstuvwxyz")
	}
	if o.Uppercase {
		sets = append(sets, "ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	}
	if o.Digits {
		sets = append(sets, "0123456789")
	}
	if o.Symbols {
		sets = append(sets, "!#$%&()*+,-./:;<=>?@[]^_{|}~")
	}
	return sets
}

func (o PasswordOptions) Validate() error {
	count := len(o.sets())
	if count == 0 {
		return errors.New("select at least one character type")
	}
	if o.Length < count || o.Length > MaxPasswordLength {
		return fmt.Errorf("length must be between %d and %d for the selected character types", count, MaxPasswordLength)
	}
	return nil
}

// GeneratePassword draws uniformly from passwords of the requested length that
// contain at least one character from each enabled set.
func GeneratePassword(o PasswordOptions) (string, error) {
	if err := o.Validate(); err != nil {
		return "", err
	}
	sets := o.sets()
	count := len(sets)
	var alphabet string
	var classes []byte
	for i, set := range sets {
		for range set {
			classes = append(classes, byte(1<<i))
		}
		alphabet += set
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
