// Package localipc authenticates the process on the other end of a local
// stream. Keep these checks identical in Orchard and Coffer.
package localipc

import (
	"errors"
	"net"
	"path/filepath"
)

const (
	Orchard = "Orchard"
	Coffer  = "Coffer"
)

var ErrPeer = errors.New("could not verify the installed local app")

func Path() (string, error) {
	dir, err := privateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "v3.sock"), nil
}

// Verify must succeed on this exact connection before either app sends data.
// The name is chosen by the caller, never taken from a message or environment.
func Verify(c net.Conn, name string) error {
	u, ok := c.(*net.UnixConn)
	if !ok || (name != Orchard && name != Coffer) {
		return ErrPeer
	}
	raw, err := u.SyscallConn()
	if err != nil {
		return ErrPeer
	}
	var trusted bool
	err = raw.Control(func(fd uintptr) { trusted = verifyPeer(fd, name) })
	if err != nil || !trusted {
		return ErrPeer
	}
	return nil
}
