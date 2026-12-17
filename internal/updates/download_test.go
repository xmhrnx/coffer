package updates

import (
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestStageAndRecheckBeforeInstall(t *testing.T) {
	body := strings.Repeat("test", 100000)
	r := Release{Tag: "v2.0.0", asset: fixture("test.deb", body)}
	var last int
	p, err := r.stage(strings.NewReader(body), func(percent int) {
		if percent <= last || percent > 100 {
			t.Fatalf("invalid progress %d after %d", percent, last)
		}
		last = percent
	})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Discard()
	if last != 100 {
		t.Fatal("download did not complete")
	}
	if err := os.WriteFile(p.path, []byte(strings.Repeat("x", len(body))), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Install(t.Context()); err == nil || !strings.Contains(err.Error(), "verification failed") {
		t.Fatalf("expected to reject changed package, got %v", err)
	}
	p.Discard()
	if _, err := os.Stat(p.dir); !os.IsNotExist(err) {
		t.Fatal("staged package not removed")
	}
}

func TestRejectBadDownloads(t *testing.T) {
	r := Release{Tag: "v2.0.0", asset: fixture("test.deb", "correct")}
	for _, body := range []string{"bad", "invalid", "correct and more"} {
		if err := r.verify(strings.NewReader(body), io.Discard, nil); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
	for _, current := range []string{"", "2.0.0", "v2.0.1"} {
		if p, err := r.Download(t.Context(), current, nil); err == nil || p != nil {
			t.Fatalf("attempted update from %q", current)
		}
	}
}

func TestDownloadSourceAndCancellation(t *testing.T) {
	body := "package"
	r := Release{Tag: "v1.0.8", asset: fixture("Coffer-1.0.8-universal.dmg", body)}
	old := downloads.Transport
	t.Cleanup(func() { downloads.Transport = old })
	downloads.Transport = transportFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != "https://github.com/xmhrnx/coffer/releases/download/v1.0.8/Coffer-1.0.8-universal.dmg" || req.Header.Get("Authorization") != "" {
			t.Fatal("unexpected URL or authorization")
		}
		if req.Context().Err() != nil {
			return nil, req.Context().Err()
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	p, err := r.Download(t.Context(), "1.0.7", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Discard()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := r.Download(ctx, "1.0.7", nil); err == nil {
		t.Fatal("ignored cancellation")
	}
	cdn, _ := http.NewRequest(http.MethodGet, "https://release-assets.githubusercontent.com/package", nil)
	if err := downloads.CheckRedirect(cdn, nil); err != nil {
		t.Fatal(err)
	}
	for _, url := range []string{"http://github.com/update", "https://github.com.evil.test/package", "https://raw.githubusercontent.com/file", "https://user@release-assets.githubusercontent.com/file", "https://release-assets.githubusercontent.com:8443/file"} {
		req, _ := http.NewRequest(http.MethodGet, url, nil)
		if downloads.CheckRedirect(req, nil) == nil {
			t.Fatal("allowed unsafe redirect")
		}
	}
}
