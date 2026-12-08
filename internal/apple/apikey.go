package apple

import (
	"crypto/x509"
	"encoding/pem"
	"errors"
	"path/filepath"
	"regexp"
	"strings"
)

// ErrNotAPIKey is returned for a .p8 that holds no private key.
var ErrNotAPIKey = errors.New("not an App Store Connect key")

var authKeyName = regexp.MustCompile(`^AuthKey_([A-Z0-9]{10})\.p8$`)

// ParseAPIKey checks that data is a PKCS #8 private key, as App Store
// Connect hands out, and returns the key ID taken from the file's name
// ("AuthKey_ABCDE12345.p8"), or "" when the name doesn't carry one.
func ParseAPIKey(fileName string, data []byte) (keyID string, err error) {
	b, _ := pem.Decode(data)
	if b == nil || !strings.Contains(b.Type, "PRIVATE KEY") {
		return "", ErrNotAPIKey
	}

	if _, err := x509.ParsePKCS8PrivateKey(b.Bytes); err != nil {
		return "", ErrNotAPIKey
	}

	if m := authKeyName.FindStringSubmatch(filepath.Base(fileName)); m != nil {
		return m[1], nil
	}

	return "", nil
}
