//go:build darwin

package keychain

import (
	"bytes"
	"context"
	"crypto/x509"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Install puts the request's identity and its Apple intermediate into
// the login keychain, removes manual trust overrides, and checks that
// codesign lists the identity as valid. report is called after each
// step; Install stops at the first step that fails.
func Install(ctx context.Context, req Request, report func(Step)) error {
	p, err := parse(req)
	if err != nil {
		report(Step{Title: "Read the certificate", Err: err})
		return err
	}
	dir, err := os.MkdirTemp("", "coffer-install-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	kc := loginKeychain(ctx)

	issuer, how, err := findIssuer(ctx, p, download)
	if err != nil {
		report(Step{Title: "Find Apple's intermediate certificate", Err: err})
		return err
	}
	report(Step{Title: "Found " + name(issuer), Detail: how})

	issuerFile := filepath.Join(dir, "issuer.cer")
	if err := os.WriteFile(issuerFile, issuer.Raw, 0o600); err != nil {
		return err
	}
	if err := importInto(ctx, kc, issuerFile); err != nil {
		report(Step{Title: "Add " + name(issuer) + " to the login keychain", Err: err})
		return err
	}
	report(Step{Title: "Added " + name(issuer) + " to the login keychain"})

	if err := importIdentity(ctx, kc, dir, req, p.leaf); err != nil {
		report(Step{Title: "Import " + name(p.leaf), Err: err})
		return err
	}
	what := "certificate"
	if req.IsP12 {
		what = "identity, codesign allowed to use its key"
	}
	report(Step{Title: "Imported " + name(p.leaf), Detail: what})

	cleared := 0
	for i, c := range []*x509.Certificate{p.leaf, issuer} {
		f := filepath.Join(dir, fmt.Sprintf("trust-%d.cer", i))
		if err := os.WriteFile(f, c.Raw, 0o600); err != nil {
			return err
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
	if err := checkIdentity(ctx, kc, p.leaf); err != nil {
		report(Step{Title: "Check codesign sees a valid identity", Err: err})
		return err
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
		return fmt.Errorf("%s", firstLine(out, err))
	}
	return nil
}

func importIdentity(ctx context.Context, kc, dir string, req Request, leaf *x509.Certificate) error {
	if !req.IsP12 {
		f := filepath.Join(dir, "leaf.cer")
		if err := os.WriteFile(f, leaf.Raw, 0o600); err != nil {
			return err
		}
		return importInto(ctx, kc, f)
	}
	f := filepath.Join(dir, "identity.p12")
	if err := os.WriteFile(f, req.Data, 0o600); err != nil {
		return err
	}
	out, err := run(ctx, "security", "import", f, "-k", kc, "-f", "pkcs12", "-P", req.Password,
		"-T", "/usr/bin/codesign", "-T", "/usr/bin/productsign", "-T", "/usr/bin/productbuild", "-T", "/usr/bin/security")
	if err != nil && !strings.Contains(out, "already exists") {
		return fmt.Errorf("%s", firstLine(out, err))
	}
	return nil
}

// checkIdentity looks for leaf among codesign's valid identities, and
// says why macOS rejects it if it isn't.
func checkIdentity(ctx context.Context, kc string, leaf *x509.Certificate) error {
	fp := Fingerprint(leaf)
	valid, _ := run(ctx, "security", "find-identity", "-v", "-p", "codesigning")
	if strings.Contains(valid, fp) {
		return nil
	}
	all, _ := run(ctx, "security", "find-identity", "-p", "codesigning")
	for _, line := range strings.Split(all, "\n") {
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

func firstLine(out string, err error) string {
	if s := strings.TrimSpace(out); s != "" {
		return strings.SplitN(s, "\n", 2)[0]
	}
	return err.Error()
}
