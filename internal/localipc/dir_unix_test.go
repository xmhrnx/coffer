//go:build linux || darwin

package localipc

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestRejectUnsafeDirectories(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "private")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if !privateDirectory(dir) {
		t.Fatal("private directory rejected")
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(dir, link); err != nil {
		t.Fatal(err)
	}
	if privateDirectory(link) {
		t.Fatal("accepted symlink")
	}
	if err := os.Chmod(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if privateDirectory(dir) {
		t.Fatal("accepted shared directory")
	}
}

func explain(t *testing.T, c *net.UnixConn, name string) {
	t.Log("verification failed for", name, "on", c.LocalAddr())
}
