package localipc

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

func verifyPeer(fd uintptr, name string) bool {
	cred, err := unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
	if err != nil || cred.Uid != uint32(os.Geteuid()) || cred.Pid <= 0 {
		return false
	}
	// Check the running image, not argv, comm, or a path in the peer's
	// mount namespace. Also reject an image replaced during an upgrade.
	proc := fmt.Sprintf("/proc/%d/exe", cred.Pid)
	image, err := os.Stat(proc)
	if err != nil {
		return false
	}
	for _, dir := range []string{"/usr/bin", "/usr/local/bin"} {
		if trustedImage(image, filepath.Join(dir, strings.ToLower(name))) {
			return true
		}
	}
	return false
}

func trustedImage(image os.FileInfo, path string) bool {
	for current := path; ; current = filepath.Dir(current) {
		info, err := os.Lstat(current)
		if err != nil || info.Mode().Perm()&0022 != 0 || info.Sys().(*syscall.Stat_t).Uid != 0 {
			return false
		}
		if current == path {
			if !info.Mode().IsRegular() || !os.SameFile(image, info) {
				return false
			}
		} else if !info.IsDir() {
			return false
		}
		if current == "/" {
			return true
		}
	}
}
