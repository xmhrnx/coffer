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

	"software.sslmate.com/src/go-pkcs12"
)

func makeCert(t *testing.T, subject pkix.Name, parent *x509.Certificate, parentKey *ecdsa.PrivateKey, ca bool, aia []string) (*x509.Certificate, *ecdsa.PrivateKey) {
	t.Helper()

	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)

	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: subject,
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IsCA: ca, BasicConstraintsValid: true, IssuingCertificateURL: aia, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
	}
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
	t.Parallel()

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

func TestRewrapKeepsTheIdentityUnderANewPassword(t *testing.T) {
	t.Parallel()
	leaf, key := makeCert(t, pkix.Name{CommonName: "Apple Distribution: Acme"}, nil, nil, false, nil)

	p12, err := pkcs12.Modern.Encode(key, leaf, nil, "user's own password")
	if err != nil {
		t.Fatal(err)
	}

	p, err := parse(Request{Data: p12, Password: "user's own password", IsP12: true}) //nolint:gosec // G101: a test password
	if err != nil {
		t.Fatal(err)
	}

	data, password, err := p.rewrap()
	if err != nil {
		t.Fatal(err)
	}

	if password == "" || strings.Contains(password, "own") {
		t.Fatalf("password = %q, want a random one", password)
	}

	gotKey, gotLeaf, _, err := pkcs12.DecodeChain(data, password)
	if err != nil {
		t.Fatal(err)
	}

	if !gotLeaf.Equal(leaf) || !key.Equal(gotKey) {
		t.Fatal("the rewrapped .p12 holds a different identity")
	}
}
