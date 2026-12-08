//go:build darwin

package keychain

import (
	"bytes"
	"context"
	"crypto/x509"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Install puts the request's identity and its Apple intermediate into
// the login keychain, removes manual trust overrides, and checks that
// codesign lists the identity as valid. report is called after each
// step; Install stops at the first step that fails.
func Install(ctx context.Context, req Request, report func(Step)) error {
	step := "Read the certificate"
	fail := func(err error) error {
		report(Step{Title: step, Err: err})
		return err
	}
	p, err := parse(req)
	if err != nil {
		return fail(err)
	}
	step = "Prepare the files to import"
	dir, err := os.MkdirTemp("", "coffer-install-")
	if err != nil {
		return fail(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	kc := loginKeychain(ctx)

	step = "Find Apple's intermediate certificate"
	issuer, how, err := findIssuer(ctx, p, download)
	if err != nil {
		return fail(err)
	}
	report(Step{Title: "Found " + name(issuer), Detail: how})

	step = "Add " + name(issuer) + " to the login keychain"
	issuerFile := filepath.Join(dir, "issuer.cer")
	if err := os.WriteFile(issuerFile, issuer.Raw, 0o600); err != nil {
		return fail(err)
	}
	if err := importInto(ctx, kc, issuerFile); err != nil {
		return fail(err)
	}
	report(Step{Title: "Added " + name(issuer) + " to the login keychain"})

	step = "Import " + name(p.leaf)
	if err := importIdentity(ctx, kc, dir, req, p); err != nil {
		return fail(err)
	}
	what := "certificate"
	if req.IsP12 {
		what = "identity, codesign allowed to use its key"
	}
	report(Step{Title: "Imported " + name(p.leaf), Detail: what})

	step = "Clear manual trust settings"
	cleared := 0
	for i, c := range []*x509.Certificate{p.leaf, issuer} {
		f := filepath.Join(dir, fmt.Sprintf("trust-%d.cer", i))
		if err := os.WriteFile(f, c.Raw, 0o600); err != nil {
			return fail(err)
		}
		if _, err := run(ctx, "security", "remove-trusted-cert", f); err == nil {
			cleared++
		}
	}
	detail := "none were set"
	if cleared > 0 {
		detail = fmt.Sprintf("removed %d “Always Trust” override(s); Apple's own chain decides now", cleared)
	}
	report(Step{Title: "Cleared manual trust settings", Detail: detail})

	if !req.IsP12 {
		report(Step{Title: "Imported the public certificate only", Detail: "a .cer has no private key — add the .p12 to sign with it"})
		return nil
	}
	step = "Check codesign sees a valid identity"
	if err := checkIdentity(ctx, kc, p.leaf); err != nil {
		return fail(err)
	}
	report(Step{Title: "codesign lists it as a valid signing identity", Detail: Fingerprint(p.leaf)})
	return nil
}

// Supported reports whether Install can run here.
func Supported() bool { return true }

func loginKeychain(ctx context.Context) string {
	out, err := run(ctx, "security", "login-keychain")
	if p := strings.Trim(strings.TrimSpace(out), `"`); err == nil && p != "" {
		return p
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "Keychains", "login.keychain-db")
}

func importInto(ctx context.Context, kc, file string) error {
	out, err := run(ctx, "security", "import", file, "-k", kc)
	if err != nil && !strings.Contains(out, "already exists") {
		return commandError(out, err)
	}
	return nil
}

func importIdentity(ctx context.Context, kc, dir string, req Request, p parsed) error {
	if !req.IsP12 {
		f := filepath.Join(dir, "leaf.cer")
		if err := os.WriteFile(f, p.leaf.Raw, 0o600); err != nil {
			return err
		}
		return importInto(ctx, kc, f)
	}
	data, password, err := p.rewrap()
	if err != nil {
		return err
	}
	f := filepath.Join(dir, "identity.p12")
	if err := os.WriteFile(f, data, 0o600); err != nil {
		return err
	}
	out, err := run(ctx, "security", "import", f, "-k", kc, "-f", "pkcs12", "-P", password,
		"-T", "/usr/bin/codesign", "-T", "/usr/bin/productsign", "-T", "/usr/bin/productbuild", "-T", "/usr/bin/security")
	if err != nil && !strings.Contains(out, "already exists") {
		return commandError(out, err)
	}
	return nil
}

// checkIdentity looks for leaf among codesign's valid identities, and
// says why macOS rejects it if it isn't.
func checkIdentity(ctx context.Context, kc string, leaf *x509.Certificate) error {
	fp := Fingerprint(leaf)
	valid, err := run(ctx, "security", "find-identity", "-v", "-p", "codesigning")
	if err != nil {
		return commandError(valid, err)
	}
	if strings.Contains(valid, fp) {
		return nil
	}
	all, err := run(ctx, "security", "find-identity", "-p", "codesigning")
	if err != nil {
		return commandError(all, err)
	}
	for line := range strings.SplitSeq(all, "\n") {
		if strings.Contains(line, fp) {
			return fmt.Errorf("macOS still rejects it: %s", reason(line))
		}
	}
	return fmt.Errorf("the identity isn't in %s — the private key may be missing", filepath.Base(kc))
}

func reason(line string) string {
	switch {
	case strings.Contains(line, "CSSMERR_TP_CERT_EXPIRED"):
		return "the certificate has expired"
	case strings.Contains(line, "CSSMERR_TP_CERT_REVOKED"):
		return "the certificate was revoked — create a new one in the developer portal"
	case strings.Contains(line, "CSSMERR_TP_NOT_TRUSTED"):
		return "its chain isn't trusted — check Keychain Access for a stale Apple intermediate set to “Never Trust”"
	}
	return strings.TrimSpace(line)
}

func run(ctx context.Context, name string, args ...string) (string, error) {
	var buf bytes.Buffer
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout, cmd.Stderr = &buf, &buf
	err := cmd.Run()
	return buf.String(), err
}

// commandError is a failed command's error, led by the first line it
// printed, which says more than its exit status.
func commandError(out string, err error) error {
	if s := strings.TrimSpace(out); s != "" {
		return fmt.Errorf("%s: %w", strings.SplitN(s, "\n", 2)[0], err)
	}
	return err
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

	defer func() { _ = res.Body.Close() }()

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
