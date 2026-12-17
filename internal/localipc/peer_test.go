package localipc

import (
	"io"
	"net"
	"os"
	"os/exec"
	"testing"
	"time"
)

// CI installs two copies of this test binary in fresh VMs. This exercises
// the real kernel credentials and code signing checks across processes.
func TestInstalledPeers(t *testing.T) {
	client := os.Getenv("IPC_TEST_ORCHARD")
	if client == "" {
		t.Skip("requires disposable system installations")
	}
	path, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	addr := &net.UnixAddr{Name: path, Net: "unix"}
	if os.Getenv("IPC_TEST_CHILD") == "1" {
		c, err := net.DialUnix("unix", nil, addr)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		c.SetDeadline(time.Now().Add(10 * time.Second))
		if err := Verify(c, Coffer); err != nil {
			explain(t, c, Coffer)
			t.Fatal("client verification:", err)
		}
		if Verify(c, Orchard) == nil {
			t.Fatal("accepted Coffer as Orchard")
		}
		if _, err = c.Write([]byte{1}); err != nil {
			t.Fatal(err)
		}
		var b [1]byte
		if _, err = io.ReadFull(c, b[:]); err != nil || b[0] != 2 {
			t.Fatalf("client reply: %v", err)
		}
		return
	}
	listener, err := net.ListenUnix("unix", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	listener.SetDeadline(time.Now().Add(15 * time.Second))
	child := exec.CommandContext(t.Context(), client, "-test.run=^TestInstalledPeers$")
	child.Stdout, child.Stderr = os.Stdout, os.Stderr
	child.Env = append(os.Environ(), "IPC_TEST_CHILD=1")
	if err = child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := child.Wait(); err != nil {
			t.Error(err)
		}
	}()
	c, err := listener.AcceptUnix()
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(10 * time.Second))
	if err := Verify(c, Orchard); err != nil {
		explain(t, c, Orchard)
		t.Fatal("server verification:", err)
	}
	if Verify(c, Coffer) == nil {
		t.Fatal("accepted Orchard as Coffer")
	}
	var b [1]byte
	if _, err = io.ReadFull(c, b[:]); err != nil || b[0] != 1 {
		t.Fatalf("server request: %v", err)
	}
	if _, err = c.Write([]byte{2}); err != nil {
		t.Fatal(err)
	}
}

func TestRejectOtherTransports(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	if Verify(a, Orchard) == nil {
		t.Fatal("accepted non-local socket")
	}
}
