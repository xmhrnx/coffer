package updates

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/xmhrnx/giode/autoupdate"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Package owns a private staging directory until installation or cancellation.
type Package struct {
	dir, path string
	release   Release
}

func (p *Package) Discard() {
	if p.dir != "" {
		os.RemoveAll(p.dir)
	}
}

var downloads = &http.Client{Timeout: 10 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
	if len(via) > 3 || req.URL.Scheme != "https" || req.URL.User != nil || req.URL.Host != "release-assets.githubusercontent.com" {
		return errors.New("unexpected update redirect")
	}
	return nil
}}

// Download uses a fixed origin and never follows a URL supplied in the
// release description. Credentials from connected accounts aren't needed.
func (r Release) Download(ctx context.Context, current string, progress func(int)) (*Package, error) {
	if autoupdate.Managed() {
		return nil, errors.New("updates are managed by your store")
	}
	if !r.NewerThan(current) || !r.Available() {
		return nil, errors.New("No compatible update is available.")
	}
	url := "https://github.com/xmhrnx/coffer/releases/download/" + r.Tag + "/" + r.asset.Name
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Coffer")
	resp, err := downloads.Do(req)
	if err != nil {
		return nil, errors.New("Couldn’t download the update. Check your connection and try again.")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Update download failed (HTTP %d).", resp.StatusCode)
	}
	if resp.ContentLength > 0 && resp.ContentLength != r.asset.Size {
		return nil, errors.New("The download size doesn’t match the release. Nothing was installed.")
	}
	return r.stage(resp.Body, progress)
}

func (r Release) stage(src io.Reader, progress func(int)) (*Package, error) {
	dir, err := os.MkdirTemp("", "coffer-update-")
	if err != nil {
		return nil, err
	}
	p := &Package{dir: dir, path: filepath.Join(dir, r.asset.Name), release: r}
	f, err := os.OpenFile(p.path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		p.Discard()
		return nil, err
	}
	err = r.verify(src, f, progress)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		p.Discard()
		return nil, err
	}
	return p, nil
}

// verify streams a bounded download and rechecks the staged file before
// handing it to an installer, even if it sat waiting for user input.
func (r Release) verify(src io.Reader, dst io.Writer, progress func(int)) error {
	h := sha256.New()
	var n int64
	last := 0
	buf := make([]byte, 64<<10)
	reader := io.LimitReader(src, r.asset.Size+1)
	for {
		count, err := reader.Read(buf)
		if count > 0 {
			n += int64(count)
			if n > r.asset.Size {
				return errors.New("Update exceeds its published size.")
			}
			if _, e := dst.Write(buf[:count]); e != nil {
				return e
			}
			h.Write(buf[:count])
			if pct := int(n * 100 / r.asset.Size); progress != nil && pct > last {
				last = pct
				progress(pct)
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return errors.New("Couldn’t read the complete update. Please retry.")
		}
	}
	if n != r.asset.Size || !strings.EqualFold("sha256:"+hex.EncodeToString(h.Sum(nil)), r.asset.Digest) {
		return errors.New("Update verification failed. Nothing was installed.")
	}
	return nil
}

// Relaunch starts the replacement once Giode releases its single-instance lock.
// The Windows installer handles the transition itself.
type Relaunch func() error

func (p *Package) Install(ctx context.Context) (Relaunch, error) {
	if autoupdate.Managed() {
		return nil, errors.New("updates are managed by your store")
	}
	f, err := os.Open(p.path)
	if err != nil {
		return nil, err
	}
	err = p.release.verify(f, io.Discard, nil)
	f.Close()
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return p.install(ctx)
}
