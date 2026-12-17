package updates

import (
	"archive/tar"
	"context"
	"debug/buildinfo"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func packageKind() string {
	if _, err := os.Stat("/etc/debian_version"); err == nil {
		return "deb"
	}
	if _, err := os.Stat("/usr/bin/rpm"); err == nil {
		return "rpm"
	}
	if _, err := os.Stat("/usr/bin/dpkg"); err == nil {
		return "deb"
	}
	return ""
}

const InstallLabel = "Install & restart"

func (p *Package) install(ctx context.Context) (Relaunch, error) {
	if strings.HasSuffix(p.path, ".deb") {
		metadata, err := exec.CommandContext(ctx, "/usr/bin/dpkg-deb", "--field", p.path, "Package", "Version", "Architecture").Output()
		if err != nil || !matchesDeb(string(metadata), p.release.asset.Name) {
			return nil, errors.New("The downloaded package doesn’t match the Coffer release.")
		}
	}
	// A standalone copy in the user's home should update in place, without
	// installing a second copy system-wide or prompting for administrator access.
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	home, err := os.UserHomeDir()
	if err == nil && home != "/" && strings.HasPrefix(exe, filepath.Clean(home)+"/") && filepath.Base(exe) == "coffer" && strings.HasSuffix(p.path, ".deb") {
		return p.replacePortable(ctx, exe)
	}
	// Polkit owns the authentication prompt. Keep all package manager paths
	// and arguments fixed and independent of repository or user settings.
	args := []string{"/usr/bin/dpkg", "--install", p.path}
	if strings.HasSuffix(p.path, ".rpm") {
		args = []string{"/usr/bin/rpm", "--upgrade", p.path}
	}
	if _, err := os.Stat("/usr/bin/pkexec"); err != nil {
		return nil, errors.New("Install polkit (pkexec) to authorize package updates.")
	}
	if err := exec.CommandContext(ctx, "/usr/bin/pkexec", args...).Run(); err != nil {
		return nil, errors.New("Package installation was cancelled or failed. Check administrator access and package dependencies.")
	}
	return func() error { return exec.Command("/usr/bin/coffer").Start() }, nil
}

// Release builds check out a commit SHA, so Go records a pseudo-version.
// The package carries the actual release version, build and architecture.
func matchesDeb(fields, name string) bool {
	values := map[string]string{}
	for line := range strings.Lines(fields) {
		key, value, ok := strings.Cut(strings.TrimSpace(line), ": ")
		if ok {
			values[key] = value
		}
	}
	return values["Package"] == "coffer" && values["Architecture"] == runtime.GOARCH &&
		name == "coffer_"+values["Version"]+"_"+runtime.GOARCH+".deb"
}

// Read only the regular Coffer executable from the verified Debian archive.
// Never unpack arbitrary paths or invoke package scripts for portable copies.
func (p *Package) replacePortable(ctx context.Context, exe string) (Relaunch, error) {
	f, err := os.CreateTemp(filepath.Dir(exe), ".coffer-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(f.Name())
	cmd := exec.CommandContext(ctx, "/usr/bin/dpkg-deb", "--fsys-tarfile", p.path)
	src, err := cmd.StdoutPipe()
	if err != nil {
		f.Close()
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		f.Close()
		return nil, err
	}
	err = extractBinary(src, f)
	src.Close()
	waitErr := cmd.Wait()
	closeErr := f.Close()
	if err != nil || waitErr != nil || closeErr != nil {
		return nil, errors.New("Couldn’t extract the Coffer executable.")
	}
	info, err := buildinfo.ReadFile(f.Name())
	if err != nil || info.Path != "coffer" || info.Main.Path != "coffer" {
		return nil, errors.New("The update contains an unexpected executable.")
	}
	if err := os.Chmod(f.Name(), 0755); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := os.Rename(f.Name(), exe); err != nil {
		return nil, err
	}
	return func() error { return exec.Command(exe).Start() }, nil
}

func extractBinary(src io.Reader, dst io.Writer) error {
	tr := tar.NewReader(src)
	for {
		h, err := tr.Next()
		if err != nil {
			return err
		}
		if h.Name != "./usr/bin/coffer" && h.Name != "usr/bin/coffer" {
			continue
		}
		if h.Typeflag != tar.TypeReg || h.Size <= 0 || h.Size > 128<<20 {
			return errors.New("unexpected Coffer entry")
		}
		if _, err := io.Copy(dst, tr); err != nil {
			return err
		}
		_, err = io.Copy(io.Discard, src)
		return err
	}
}
