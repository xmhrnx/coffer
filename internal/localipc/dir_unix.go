//go:build linux || darwin

package localipc

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

func privateDir() (string, error) {
	// Fixed, short path (Darwin limits sun_path to 104 bytes). Never use
	// TMPDIR, which a project or launching shell could redirect.
	dir := fmt.Sprintf("/tmp/coffer-orchard-%d", os.Geteuid())
	if err := os.Mkdir(dir, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return "", err
	}
	if !privateDirectory(dir) {
		return "", ErrPeer
	}
	return dir, nil
}

func privateDirectory(path string) bool {
	info, err := os.Lstat(path)
	if err != nil || !info.IsDir() || info.Mode().Perm() != 0700 {
		return false
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && st.Uid == uint32(os.Geteuid())
}
