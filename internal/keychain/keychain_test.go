package keychain

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"math/big"
	"strings"
	"testing"
	"time"
)

func makeCert(t *testing.T, subject pkix.Name, parent *x509.Certificate, parentKey *ecdsa.PrivateKey, ca bool, aia []string) (*x509.Certificate, *ecdsa.PrivateKey) {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: subject,
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IsCA: ca, BasicConstraintsValid: true, IssuingCertificateURL: aia, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature}
	if parent == nil {
		parent, parentKey = tmpl, key
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, parent, &key.PublicKey, parentKey)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := x509.ParseCertificate(der)
	return c, key
}

func TestFindIssuerChecksTheSignature(t *testing.T) {
	wwdr := pkix.Name{CommonName: "Apple Worldwide Developer Relations Certification Authority", OrganizationalUnit: []string{"G3"}}
	ca, caKey := makeCert(t, wwdr, nil, nil, true, nil)
	impostor, _ := makeCert(t, wwdr, nil, nil, true, nil)
	leaf, _ := makeCert(t, pkix.Name{CommonName: "Apple Distribution: Acme (ABCDE12345)"}, ca, caKey, false, []string{"http://certs.example/wwdrg3.der"})

	urls := issuerURLs(leaf)
	if len(urls) != 2 || !strings.HasSuffix(urls[1], "AppleWWDRCAG3.cer") {
		t.Fatalf("urls %v", urls)
	}

	var asked []string
	get := func(_ context.Context, u string) ([]byte, error) {
		asked = append(asked, u)
		if strings.Contains(u, "example") {
			return impostor.Raw, nil // the first address serves the wrong certificate
		}
		return ca.Raw, nil
	}
	got, how, err := findIssuer(context.Background(), parsed{leaf: leaf}, get)
	if err != nil || !got.Equal(ca) || !strings.Contains(how, "AppleWWDRCAG3") || len(asked) != 2 {
		t.Fatalf("got %v, %q, %v after %v", got != nil, how, err, asked)
	}

	got, how, err = findIssuer(context.Background(), parsed{leaf: leaf, chain: []*x509.Certificate{ca}},
		func(context.Context, string) ([]byte, error) { return nil, errors.New("offline") })
	if err != nil || !got.Equal(ca) || how != "carried in the .p12" {
		t.Fatalf("chain: %v %q", err, how)
	}
}
