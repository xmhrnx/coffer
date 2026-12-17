package updates

import (
	"archive/tar"
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPortableBinaryExtraction(t *testing.T) {
	for _, name := range []string{"./usr/bin/coffer", "usr/bin/coffer", "../usr/bin/coffer", "usr/bin/other"} {
		var buf, out bytes.Buffer
		tw := tar.NewWriter(&buf)
		if err := tw.WriteHeader(&tar.Header{Name: name, Size: 3, Mode: 0755}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte("app")); err != nil {
			t.Fatal(err)
		}
		if err := tw.Close(); err != nil {
			t.Fatal(err)
		}
		err := extractBinary(&buf, &out)
		want := name == "./usr/bin/coffer" || name == "usr/bin/coffer"
		if (err == nil) != want || (out.String() == "app") != want {
			t.Fatalf("extract %q = %q, %v", name, out.String(), err)
		}
	}
}

func TestPortableUpdateFailurePreservesOriginal(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "coffer")
	if err := os.WriteFile(exe, []byte("original"), 0700); err != nil {
		t.Fatal(err)
	}
	p := Package{path: filepath.Join(dir, "missing.deb")}
	if _, err := p.replacePortable(t.Context(), exe); err == nil {
		t.Fatal("accepted missing package")
	}
	got, err := os.ReadFile(exe)
	if err != nil || string(got) != "original" {
		t.Fatal("changed original")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatal("left staging files")
	}
}

func TestDebianPackageIdentity(t *testing.T) {
	fields := "Package: coffer\nVersion: 1.0.7-4\nArchitecture: " + runtime.GOARCH + "\n"
	name := "coffer_1.0.7-4_" + runtime.GOARCH + ".deb"
	if !matchesDeb(fields, name) {
		t.Fatal("expected a matching package")
	}
	for _, s := range []string{"coffer", "1.0.7-4", runtime.GOARCH} {
		if matchesDeb(strings.ReplaceAll(fields, s, "different"), name) {
			t.Errorf("accepted changed %s", s)
		}
	}
}
