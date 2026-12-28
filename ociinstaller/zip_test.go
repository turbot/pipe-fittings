package ociinstaller

import (
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

// writeGzip writes a gzip file whose header names the file it holds as name, as a plugin image's binary does.
func writeGzip(t *testing.T, path, name string, content []byte) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := gzip.NewWriter(f)
	w.Name = name
	if _, err := w.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestUngzipRefusesNameOutsideFolder(t *testing.T) {
	tmp := t.TempDir()
	// the plugin folder sits two levels down, so parent folder steps land on files the test can look for
	destDir := filepath.Join(tmp, "plugins", "aws")
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		t.Fatal(err)
	}
	absolute := filepath.Join(tmp, "absolute.plugin")

	tests := []struct {
		name    string
		outside string // where the file would land if the name were followed, "" for none
	}{
		{"../escaped.plugin", filepath.Join(tmp, "plugins", "escaped.plugin")},
		{"../../escaped.plugin", filepath.Join(tmp, "escaped.plugin")},
		{"sub/../../../escaped2.plugin", filepath.Join(tmp, "escaped2.plugin")},
		{`..\escaped3.plugin`, filepath.Join(tmp, "plugins", "escaped3.plugin")},
		{absolute, absolute},
		{"", ""},
		{".", ""},
		{"..", ""},
	}
	for i, tc := range tests {
		src := filepath.Join(tmp, "src", "bin.gz")
		if err := os.MkdirAll(filepath.Dir(src), 0o755); err != nil {
			t.Fatal(err)
		}
		writeGzip(t, src, tc.name, []byte("not the plugin"))

		got, err := Ungzip(src, destDir)
		if err == nil {
			t.Errorf("case %d: Ungzip with header name %q = %q, want an error", i, tc.name, got)
		}
		if tc.outside != "" {
			if _, statErr := os.Stat(tc.outside); statErr == nil {
				t.Errorf("case %d: Ungzip with header name %q wrote %s, outside the plugin folder", i, tc.name, tc.outside)
				_ = os.Remove(tc.outside)
			}
		}
	}

	// nothing was written into the plugin folder either
	entries, err := os.ReadDir(destDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("plugin folder holds %d entries after refused unpacks, want 0", len(entries))
	}
}

func TestUngzipPlainName(t *testing.T) {
	tmp := t.TempDir()
	destDir := filepath.Join(tmp, "plugins", "aws")
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(tmp, "bin.gz")
	content := []byte("plugin binary")
	writeGzip(t, src, "steampipe-plugin-aws.plugin", content)

	got, err := Ungzip(src, destDir)
	if err != nil {
		t.Fatalf("Ungzip: %v", err)
	}
	if want := filepath.Join(destDir, "steampipe-plugin-aws.plugin"); got != want {
		t.Errorf("Ungzip returned %q, want %q", got, want)
	}
	data, err := os.ReadFile(got)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != string(content) {
		t.Errorf("unpacked content = %q, want %q", data, content)
	}
}
