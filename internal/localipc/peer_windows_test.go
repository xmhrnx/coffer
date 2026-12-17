package localipc

import (
	"net"
	"testing"
)

func explain(t *testing.T, c *net.UnixConn, name string) {
	raw, err := c.SyscallConn()
	if err != nil {
		t.Log(err)
		return
	}
	if err := raw.Control(func(fd uintptr) { t.Log("identity check", checkWindowsPeer(fd, name)) }); err != nil {
		t.Log(err)
	}
}
