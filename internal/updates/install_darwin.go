package updates

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/mod/semver"
	"golang.org/x/sys/unix"
	"howett.net/plist"
)

func packageKind() string { return "dmg" }

const InstallLabel = "Install & restart"

// Copy out of the disk image onto the installation volume first. Neither a
// partial copy nor a signature failure can change the running bundle.
func (p *Package) install(ctx context.Context) (Relaunch, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	return p.installBundle(ctx, exe)
}

func (p *Package) installBundle(ctx context.Context, exe string) (Relaunch, error) {
	bundle := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
	if !strings.HasSuffix(bundle, ".app") || exe != filepath.Join(bundle, "Contents", "MacOS", "Coffer") {
		return nil, errors.New("Run Coffer from its installed app bundle to update it.")
	}
	staging, err := os.MkdirTemp(filepath.Dir(bundle), ".coffer-update-")
	if err != nil {
		return nil, errors.New("Coffer needs a writable Applications folder. Move it out of the disk image and try again.")
	}
	defer os.RemoveAll(staging)
	candidate := filepath.Join(staging, "Coffer.app")
	if err := p.copyApp(ctx, candidate); err != nil {
		return nil, err
	}
	if err := verifyApp(ctx, bundle, candidate, p.release.Tag); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// An atomic swap leaves the old bundle in staging for cleanup.
	if err := unix.RenamexNp(bundle, candidate, unix.RENAME_SWAP); err != nil {
		return nil, fmt.Errorf("Couldn’t replace Coffer: %w", err)
	}
	return func() error { return exec.Command("/usr/bin/open", "-n", bundle).Start() }, nil
}

func (p *Package) copyApp(ctx context.Context, dst string) error {
	mount, err := os.MkdirTemp("", "coffer-image-")
	if err != nil {
		return err
	}
	defer os.Remove(mount)
	const hdiutil = "/usr/bin/hdiutil"
	if err := exec.CommandContext(ctx, hdiutil, "attach", "-readonly", "-nobrowse", "-noautoopen", "-mountpoint", mount, p.path).Run(); err != nil {
		return errors.New("macOS couldn’t mount the update disk image.")
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		exec.CommandContext(cleanup, hdiutil, "detach", mount).Run()
	}()
	src := filepath.Join(mount, "Coffer.app")
	if info, err := os.Lstat(src); err != nil || !info.IsDir() {
		return errors.New("The update is missing Coffer.app.")
	}
	if err := exec.CommandContext(ctx, "/usr/bin/ditto", src, dst).Run(); err != nil {
		return errors.New("Couldn’t stage Coffer. Check available disk space.")
	}
	return nil
}

// Require the same Apple signing team for Developer ID installations.
// Releases built without a Developer ID use Coffer's ad-hoc signature.
func verifyApp(ctx context.Context, installed, candidate, tag string) error {
	var info struct {
		ID         string `plist:"CFBundleIdentifier"`
		Version    string `plist:"CFBundleShortVersionString"`
		Executable string `plist:"CFBundleExecutable"`
	}
	raw, err := os.ReadFile(filepath.Join(candidate, "Contents", "Info.plist"))
	if err != nil {
		return err
	}
	if _, err := plist.Unmarshal(raw, &info); err != nil || info.ID != "app.coffer" || info.Executable != "Coffer" || version(info.Version) != semver.Canonical(version(tag)) {
		return errors.New("The downloaded app doesn’t match the Coffer release.")
	}
	const codesign = "/usr/bin/codesign"
	details, err := exec.CommandContext(ctx, codesign, "-dv", "--verbose=4", installed).CombinedOutput()
	if err != nil {
		return errors.New("Couldn’t verify the installed Coffer signing identity.")
	}
	requirement := `=identifier "app.coffer"`
	team := ""
	for line := range strings.SplitSeq(string(details), "\n") {
		if value, ok := strings.CutPrefix(line, "TeamIdentifier="); ok {
			team = strings.TrimSpace(value)
		}
	}
	if team != "" && team != "not set" {
		if strings.Trim(team, "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789") != "" {
			return errors.New("Invalid signing team.")
		}
		requirement += ` and anchor apple generic and certificate leaf[subject.OU] = "` + team + `"`
	} else if !strings.Contains(string(details), "Signature=adhoc") {
		return errors.New("Couldn’t determine Coffer’s signing team.")
	}
	if err := exec.CommandContext(ctx, codesign, "--verify", "--deep", "--strict", "--all-architectures", "-R", requirement, candidate).Run(); err != nil {
		return errors.New("The update failed macOS code signature or signing team verification.")
	}
	return nil
}
