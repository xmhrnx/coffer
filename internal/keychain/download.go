package keychain

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var httpClient = &http.Client{
	Timeout: 20 * time.Second,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("too many redirects downloading the issuer")
		}

		return checkIssuerURL(req.URL)
	},
}

// The issuer URL is supplied by an unverified certificate. Only contact
// Apple's certificate servers, including after a redirect.
func checkIssuerURL(u *url.URL) error {
	host := strings.ToLower(u.Hostname())
	if (host != "certs.apple.com" && host != "www.apple.com") ||
		u.Scheme != "https" || u.User != nil || (u.Port() != "" && u.Port() != "443") {
		return errors.New("expected an HTTPS address on an Apple certificate server")
	}

	return nil
}

func download(ctx context.Context, raw string) ([]byte, error) {
	return downloadIssuer(ctx, httpClient, raw)
}

func downloadIssuer(ctx context.Context, client *http.Client, raw string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, errors.New("invalid issuer address")
	}

	// Older Apple certificates refer to the same files over plain HTTP.
	if req.URL.Scheme == "http" {
		req.URL.Scheme = "https"
	}

	if err := checkIssuerURL(req.URL); err != nil {
		return nil, err
	}

	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download issuer: %s", res.Status)
	}

	const maxSize = 1 << 20
	data, err := io.ReadAll(io.LimitReader(res.Body, maxSize+1))
	if err != nil {
		return nil, fmt.Errorf("read issuer: %w", err)
	}

	if len(data) > maxSize {
		return nil, errors.New("issuer certificate exceeds 1 MiB")
	}

	return data, nil
}
