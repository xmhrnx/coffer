package updates

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

func packageKind() string { return "setup" }

const InstallLabel = "Run installer"

// Keep the installer accessible after Coffer exits. Replace the cached
// installer on subsequent updates rather than accumulating setup files.
func (p *Package) install(ctx context.Context) (Relaunch, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(cache, "Coffer", "Updates")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	setup := filepath.Join(dir, "Coffer-setup.exe")
	if err := os.Rename(p.path, setup); err != nil {
		return nil, err
	}
	// Preserve Windows attachment and SmartScreen checks on the downloaded installer.
	if err := os.WriteFile(setup+":Zone.Identifier", []byte("[ZoneTransfer]\r\nZoneId=3\r\n"), 0600); err != nil {
		os.Remove(setup)
		return nil, err
	}
	file, err := windows.UTF16PtrFromString(setup)
	if err != nil {
		return nil, err
	}
	if err := windows.ShellExecute(0, nil, file, nil, nil, windows.SW_SHOWNORMAL); err != nil {
		os.Remove(setup)
		return nil, errors.New("Windows Setup was cancelled or couldn’t start.")
	}
	return nil, nil
}
