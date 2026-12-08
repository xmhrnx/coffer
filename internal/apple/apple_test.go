package apple

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"strings"
	"testing"
	"time"

	"software.sslmate.com/src/go-pkcs12"
)

const profilePlist = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>AppIDName</key><string>Acme</string>
	<key>CreationDate</key><date>2026-01-02T03:04:05Z</date>
	<key>Platform</key><array><string>iOS</string></array>
	<key>Entitlements</key>
	<dict>
		<key>application-identifier</key><string>ABCDE12345.com.acme.app</string>
		<key>aps-environment</key><string>production</string>
		<key>get-task-allow</key><false/>
	</dict>
	<key>ExpirationDate</key><date>2027-01-02T03:04:05Z</date>
	<key>Name</key><string>Acme App Store</string>
	<key>TeamIdentifier</key><array><string>ABCDE12345</string></array>
	<key>TeamName</key><string>Acme Inc</string>
	<key>UUID</key><string>11111111-2222-3333-4444-555555555555</string>
	<key>DER-Encoded-Profile</key><data>AAEC
	AwQ=</data>
	<key>Version</key><integer>1</integer>
</dict>
</plist>`

func TestParseProfile(t *testing.T) {
	t.Parallel()

	// A real profile wraps the plist in a CMS signature.
	data := append([]byte{0x30, 0x80, 0x06, 0x09}, profilePlist...)
	data = append(data, 0x00, 0x00, 0xa0)

	p, err := ParseProfile(data)
	if err != nil {
		t.Fatal(err)
	}

	if p.Name != "Acme App Store" || p.TeamID != "ABCDE12345" || p.BundleID() != "com.acme.app" {
		t.Fatalf("got %+v", p)
	}

	if p.Type != ProfileAppStore || p.Push != "production" {
		t.Fatalf("type %q push %q", p.Type, p.Push)
	}

	if !p.Expires.Equal(time.Date(2027, 1, 2, 3, 4, 5, 0, time.UTC)) {
		t.Fatalf("expires %v", p.Expires)
	}
}

func TestParseProfileRejectsOtherData(t *testing.T) {
	t.Parallel()

	if _, err := ParseProfile([]byte("hello")); !errors.Is(err, ErrNotProfile) {
		t.Fatalf("err = %v", err)
	}
}

func TestParseP12(t *testing.T) {
	t.Parallel()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(0xBEEF),
		Subject: pkix.Name{
			CommonName:         "Apple Distribution: Acme Inc (ABCDE12345)",
			OrganizationalUnit: []string{"ABCDE12345"},
		},
		NotBefore: time.Now().Add(-time.Hour),
		NotAfter:  time.Now().Add(365 * 24 * time.Hour),
	}

	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}

	cert, _ := x509.ParseCertificate(der)

	p12, err := pkcs12.Modern.Encode(key, cert, nil, "s3cret")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := ParseP12(p12, "nope"); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("wrong password: err = %v", err)
	}

	c, err := ParseP12(p12, "s3cret")
	if err != nil {
		t.Fatal(err)
	}

	if c.Kind != "Apple Distribution" || c.TeamID != "ABCDE12345" || c.Serial != "BEEF" || !c.HasKey {
		t.Fatalf("got %+v", c)
	}

	pemCert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	if c, err := ParseCER(pemCert); err != nil || c.HasKey || c.TeamID != "ABCDE12345" {
		t.Fatalf("cer: %+v, %v", c, err)
	}
}

func TestParseAPIKey(t *testing.T) {
	t.Parallel()

	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	der, _ := x509.MarshalPKCS8PrivateKey(key)
	data := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})

	id, err := ParseAPIKey("/tmp/AuthKey_AB12CD34EF.p8", data)
	if err != nil || id != "AB12CD34EF" {
		t.Fatalf("id %q err %v", id, err)
	}

	if _, err := ParseAPIKey("x.p8", []byte("junk")); !errors.Is(err, ErrNotAPIKey) {
		t.Fatalf("junk: err = %v", err)
	}
}

func TestParseProfileRejectsDamagedPlists(t *testing.T) {
	t.Parallel()

	for name, plist := range map[string]string{
		"key without value": `<?xml version="1.0"?><plist><dict><key>UUID</key></dict></plist>`,
		"bad date":          `<?xml version="1.0"?><plist><dict><key>UUID</key><string>u</string><key>ExpirationDate</key><date>soon</date></dict></plist>`,
		"empty":             `<?xml version="1.0"?><plist></plist>`,
	} {
		_, err := ParseProfile([]byte(plist))
		if !errors.Is(err, ErrNotProfile) {
			t.Errorf("%s: err = %v, want ErrNotProfile", name, err)
		}

		if err != nil && strings.HasSuffix(err.Error(), "EOF") {
			t.Errorf("%s: err = %v, says EOF", name, err)
		}
	}
}
