package keychain

import (
	"context"
	"crypto/x509"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type issuerTransport func(*http.Request) (*http.Response, error)

func (f issuerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestIssuerDownload(t *testing.T) {
	t.Parallel()

	const legacy = "http://certs.apple.com/wwdrg3.der"

	for _, tc := range []struct {
		name, raw, location string
		size, wantCalls     int
		ok                  bool
	}{
		{name: "legacy upgraded", raw: legacy, size: 1, wantCalls: 1, ok: true},
		{name: "Apple redirect", raw: legacy, location: caBase + "AppleWWDRCAG3.cer", size: 1, wantCalls: 2, ok: true},
		{name: "other origin", raw: "https://certs.apple.com.example.org/foo"},
		{name: "local service", raw: "http://127.0.0.1/foo"},
		{name: "custom port", raw: "https://certs.apple.com:8443/foo"},
		{name: "userinfo", raw: "https://user:pass@certs.apple.com/foo"},
		{name: "untrusted redirect", raw: legacy, location: "https://example.org/foo", wantCalls: 1},
		{name: "insecure redirect", raw: legacy, location: "http://www.apple.com/foo", wantCalls: 1},
		{name: "oversize", raw: legacy, size: (1 << 20) + 1, wantCalls: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			calls := 0
			client := *httpClient
			client.Transport = issuerTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.URL.Scheme != "https" {
					t.Errorf("unexpected scheme %s", r.URL.Scheme)
				}

				status := http.StatusOK
				header := make(http.Header)
				if tc.location != "" && calls == 1 {
					status = http.StatusFound
					header.Set("Location", tc.location)
				}

				body := io.NopCloser(strings.NewReader(strings.Repeat("x", tc.size)))
				return &http.Response{StatusCode: status, Body: body, Header: header}, nil
			})

			data, err := downloadIssuer(t.Context(), &client, tc.raw)
			if calls != tc.wantCalls || (err == nil) != tc.ok || (tc.ok && len(data) != tc.size) {
				t.Fatalf("received %d bytes in %d calls, err = %v", len(data), calls, err)
			}
		})
	}
}

func TestFindIssuerStopsOnCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	leaf := &x509.Certificate{IssuingCertificateURL: []string{caBase + "AppleWWDRCAG3.cer"}}
	_, _, err := findIssuer(ctx, parsed{leaf: leaf}, func(context.Context, string) ([]byte, error) {
		t.Error("tried a download after cancellation")
		return nil, context.Canceled
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
}
