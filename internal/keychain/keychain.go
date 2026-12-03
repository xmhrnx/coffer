// Package keychain installs signing certificates into the Mac's login
// keychain so that codesign trusts them: the identity itself, the Apple
// intermediate certificate that issued it (missing on a fresh Mac, the
// usual reason certificates moved from another Mac show as "not
// trusted"), and no manual trust overrides on either.
package keychain

import (
	"context"
	"crypto/sha1"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"software.sslmate.com/src/go-pkcs12"
)

// Request is what to install.
type Request struct {
	FileName string
	Data     []byte // a .p12 (with Password) or a .cer
	Password string
	IsP12    bool
}

// Step is one stage of an install, reported as it finishes.
type Step struct {
	Title  string
	Detail string
	Err    error
}

// ErrNotSupported is returned off macOS.
var ErrNotSupported = errors.New("installing into a keychain needs macOS")

// parsed is a request's certificates.
type parsed struct {
	leaf  *x509.Certificate
	chain []*x509.Certificate // intermediates the .p12 carries
}

func parse(req Request) (parsed, error) {
	if req.IsP12 {
		_, leaf, chain, err := pkcs12.DecodeChain(req.Data, req.Password)
		if err != nil {
			return parsed{}, fmt.Errorf("open the .p12: %w", err)
		}
		return parsed{leaf: leaf, chain: chain}, nil
	}
	data := req.Data
	if b, _ := pem.Decode(data); b != nil {
		data = b.Bytes
	}
	leaf, err := x509.ParseCertificate(data)
	if err != nil {
		return parsed{}, fmt.Errorf("read the certificate: %w", err)
	}
	return parsed{leaf: leaf}, nil
}

// Fingerprint is the SHA-1 codesign and security list identities by.
func Fingerprint(c *x509.Certificate) string {
	sum := sha1.Sum(c.Raw)
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

const caBase = "https://www.apple.com/certificateauthority/"

// issuerURLs lists where leaf's issuer can be downloaded: the address
// the certificate itself names, then Apple's published file for that
// issuer.
func issuerURLs(leaf *x509.Certificate) []string {
	urls := append([]string{}, leaf.IssuingCertificateURL...)
	ou := ""
	if len(leaf.Issuer.OrganizationalUnit) > 0 {
		ou = leaf.Issuer.OrganizationalUnit[0]
	}
	switch cn := leaf.Issuer.CommonName; {
	case strings.Contains(cn, "Worldwide Developer Relations") && strings.HasPrefix(ou, "G"):
		urls = append(urls, caBase+"AppleWWDRCA"+ou+".cer")
	case strings.Contains(cn, "Worldwide Developer Relations"):
		urls = append(urls, caBase+"AppleWWDRCA.cer")
	case strings.Contains(cn, "Developer ID") && ou == "G2":
		urls = append(urls, caBase+"DeveloperIDG2CA.cer")
	case strings.Contains(cn, "Developer ID"):
		urls = append(urls, caBase+"DeveloperIDCA.cer")
	}
	return urls
}

// findIssuer returns the certificate that signed p.leaf: from the
// .p12's own chain if it's there, else downloaded. A downloaded
// certificate is only used if it really signed the leaf.
func findIssuer(ctx context.Context, p parsed, get func(context.Context, string) ([]byte, error)) (*x509.Certificate, string, error) {
	for _, c := range p.chain {
		if p.leaf.CheckSignatureFrom(c) == nil {
			return c, "carried in the .p12", nil
		}
	}
	var lastErr error = errors.New("the certificate names no issuer to download")
	for _, u := range issuerURLs(p.leaf) {
		data, err := get(ctx, u)
		if err != nil {
			lastErr = err
			continue
		}
		if b, _ := pem.Decode(data); b != nil {
			data = b.Bytes
		}
		c, err := x509.ParseCertificate(data)
		if err != nil {
			lastErr = fmt.Errorf("%s: %w", u, err)
			continue
		}
		if err := p.leaf.CheckSignatureFrom(c); err != nil {
			lastErr = fmt.Errorf("%s didn't sign this certificate", c.Subject.CommonName)
			continue
		}
		return c, "downloaded from " + u, nil
	}
	return nil, "", lastErr
}

var httpClient = &http.Client{Timeout: 20 * time.Second}

func download(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	res, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, 1<<20))
}

func name(c *x509.Certificate) string {
	if c.Subject.CommonName == "" {
		return "the certificate"
	}
	if len(c.Subject.OrganizationalUnit) > 0 && strings.HasPrefix(c.Subject.OrganizationalUnit[0], "G") {
		return c.Subject.CommonName + " (" + c.Subject.OrganizationalUnit[0] + ")"
	}
	return c.Subject.CommonName
}
