package updates

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Exercise the same disk image and bundle layout as the public release.
// Both the installed app and the replacement live under t.TempDir.
func TestMacUpdate(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	command := func(name string, args ...string) {
		t.Helper()
		if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v %s", name, err, out)
		}
	}
	makeBundle := func(parent, version string) string {
		app := filepath.Join(parent, "Coffer.app")
		exe := filepath.Join(app, "Contents", "MacOS", "Coffer")
		if err := os.MkdirAll(filepath.Dir(exe), 0755); err != nil {
			t.Fatal(err)
		}
		command("/bin/cp", executable, exe)
		info := `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>app.coffer</string>
<key>CFBundleExecutable</key><string>Coffer</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>` + version + `</string>
</dict></plist>`
		if err := os.WriteFile(filepath.Join(app, "Contents", "Info.plist"), []byte(info), 0644); err != nil {
			t.Fatal(err)
		}
		command("/usr/bin/codesign", "--force", "--sign", "-", "--identifier", "app.coffer", app)
		return app
	}
	old := makeBundle(dir, "1.0.0")
	source := filepath.Join(dir, "image")
	makeBundle(source, "1.1.0")
	dmg := filepath.Join(dir, "Coffer.dmg")
	command("/usr/bin/hdiutil", "create", "-srcfolder", source, "-volname", "Coffer", "-format", "UDZO", dmg)
	exe := filepath.Join(old, "Contents", "MacOS", "Coffer")
	pkg := Package{path: dmg, release: Release{Tag: "v1.2.0"}}
	ctx := t.Context()
	if _, err := pkg.installBundle(ctx, exe); err == nil || !strings.Contains(err.Error(), "doesn’t match") {
		t.Fatalf("expected a version mismatch, got %v", err)
	}
	if err := verifyApp(ctx, old, old, "v1.0.0"); err != nil {
		t.Fatalf("failed update affected original: %v", err)
	}
	pkg.release.Tag = "v1.1.0"
	if restart, err := pkg.installBundle(ctx, exe); err != nil || restart == nil {
		t.Fatalf("bundle replacement failed: %v", err)
	}
	if err := verifyApp(ctx, old, old, pkg.release.Tag); err != nil {
		t.Fatal(err)
	}
}
