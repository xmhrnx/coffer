package localipc

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

func privateDir() (string, error) {
	base, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "CofferIPC")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", ErrPeer
	}
	return dir, nil
}

func verifyPeer(fd uintptr, name string) bool { return checkWindowsPeer(fd, name) == nil }

func checkWindowsPeer(fd uintptr, name string) error {
	// afunix.h: SIO_AF_UNIX_GETPEERPID = _WSAIOR(IOC_VENDOR, 256).
	var pid [4]byte
	var n uint32
	// Windows can return success and fill the ULONG with zero reported
	// output bytes. The zero-initialized output must contain a real PID.
	if err := windows.WSAIoctl(windows.Handle(fd), 0x58000100, nil, 0, &pid[0], 4, &n, nil, 0); err != nil {
		return fmt.Errorf("peer PID: %w", err)
	}
	if (n != 0 && n != 4) || binary.LittleEndian.Uint32(pid[:]) == 0 {
		return fmt.Errorf("invalid peer PID, bytes %d", n)
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, binary.LittleEndian.Uint32(pid[:]))
	if err != nil {
		return fmt.Errorf("open process: %v", err)
	}
	defer windows.CloseHandle(h)
	var token windows.Token
	if err := windows.OpenProcessToken(h, windows.TOKEN_QUERY, &token); err != nil {
		return fmt.Errorf("open token: %v", err)
	}
	defer token.Close()
	peer, err := token.GetTokenUser()
	if err != nil {
		return fmt.Errorf("peer user: %v", err)
	}
	self, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return fmt.Errorf("current user: %w", err)
	}
	if !self.User.Sid.Equals(peer.User.Sid) {
		return errors.New("user mismatch")
	}
	base, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if err != nil {
		return fmt.Errorf("program files: %v", err)
	}
	var path [32768]uint16
	n = uint32(len(path))
	if err := windows.QueryFullProcessImageName(h, 0, &path[0], &n); err != nil {
		return fmt.Errorf("query process: %v", err)
	}
	expected := filepath.Join(base, name, name+".exe")
	image := windows.UTF16ToString(path[:n])
	if name == Orchard && strings.EqualFold(image, filepath.Join(base, name, name+"-arm64.exe")) {
		expected = image
	}
	if !strings.EqualFold(image, expected) {
		return errors.New("unexpected executable")
	}
	real, err := filepath.EvalSymlinks(expected)
	if err != nil || !strings.EqualFold(real, expected) {
		return errors.New("redirected installation")
	}
	return nil
}
