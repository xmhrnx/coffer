package apple

import (
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
	"time"

	"software.sslmate.com/src/go-pkcs12"
)

// Certificate describes a signing certificate.
type Certificate struct {
	CommonName string // "Apple Distribution: Acme Inc (ABCDE12345)"
	Kind       string // "Apple Distribution", "Developer ID Application", ...
	TeamID     string
	Serial     string
	HasKey     bool // the file carries the private key (a .p12)
	Expires    time.Time
}

// ErrWrongPassword is returned when a .p12's password doesn't open it.
var ErrWrongPassword = errors.New("wrong password")

// ParseP12 opens a PKCS #12 file with its password and describes the
// leaf certificate. It fails with ErrWrongPassword when the password
// doesn't decrypt it.
func ParseP12(data []byte, password string) (Certificate, error) {
	_, leaf, _, err := pkcs12.DecodeChain(data, password)
	if err != nil {
		if errors.Is(err, pkcs12.ErrIncorrectPassword) {
			return Certificate{}, ErrWrongPassword
		}

		return Certificate{}, fmt.Errorf("read .p12: %w", err)
	}

	c := describe(leaf)
	c.HasKey = true

	return c, nil
}

// ParseCER reads a DER or PEM encoded certificate.
func ParseCER(data []byte) (Certificate, error) {
	if b, _ := pem.Decode(data); b != nil {
		data = b.Bytes
	}

	cert, err := x509.ParseCertificate(data)
	if err != nil {
		return Certificate{}, fmt.Errorf("read certificate: %w", err)
	}

	return describe(cert), nil
}

func describe(cert *x509.Certificate) Certificate {
	c := Certificate{
		CommonName: cert.Subject.CommonName,
		Serial:     strings.ToUpper(cert.SerialNumber.Text(16)),
		Expires:    cert.NotAfter,
	}
	if len(cert.Subject.OrganizationalUnit) > 0 {
		c.TeamID = cert.Subject.OrganizationalUnit[0]
	}

	c.Kind, _, _ = strings.Cut(c.CommonName, ":")

	return c
}
