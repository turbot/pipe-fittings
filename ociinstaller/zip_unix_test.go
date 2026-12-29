//go:build !windows

package ociinstaller

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// With no umask to mask it, the unpacked plugin binary is 0755, never writable by group or others.
func TestUngzipFileMode(t *testing.T) {
	old := syscall.Umask(0)
	defer syscall.Umask(old)

	tmp := t.TempDir()
	src := filepath.Join(tmp, "bin.gz")
	writeGzip(t, src, "steampipe-plugin-aws.plugin", []byte("plugin binary"))

	got, err := Ungzip(src, tmp)
	if err != nil {
		t.Fatalf("Ungzip: %v", err)
	}
	info, err := os.Stat(got)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o755 {
		t.Errorf("unpacked file mode = %o, want 755", perm)
	}
}
