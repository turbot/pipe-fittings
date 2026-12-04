package ociinstaller

import (
	"strings"
	"testing"

	"github.com/turbot/pipe-fittings/v2/app_specific"
)

const testDigestHex = "4652a1011f1062399a0e88becac8dbbf3a91320c232b8df98df000990e0f1c03"
const testDigest = "sha256:" + testDigestHex

// setTestImageRepo gives ImageRef the registry settings an app (steampipe) sets at start up
func setTestImageRepo(t *testing.T, actual, display string) {
	t.Helper()
	oldActual, oldDisplay := app_specific.DefaultImageRepoActualURL, app_specific.DefaultImageRepoDisplayURL
	app_specific.DefaultImageRepoActualURL = actual
	app_specific.DefaultImageRepoDisplayURL = display
	t.Cleanup(func() {
		app_specific.DefaultImageRepoActualURL = oldActual
		app_specific.DefaultImageRepoDisplayURL = oldDisplay
	})
}

func TestDigestRefForms(t *testing.T) {
	setTestImageRepo(t, "ghcr.io/turbot/steampipe", "hub.steampipe.io")

	want := "ghcr.io/turbot/steampipe/plugins/turbot/net@" + testDigest
	for _, ref := range []string{
		"net@" + testDigest,
		"turbot/net@" + testDigest,
		"ghcr.io/turbot/steampipe/plugins/turbot/net@" + testDigest,
		// the form an installed plugin is named by
		"hub.steampipe.io/plugins/turbot/net@sha256-" + testDigestHex,
	} {
		t.Run(ref, func(t *testing.T) {
			r := NewImageRef(ref)
			if err := r.Validate(); err != nil {
				t.Fatalf("Validate(%q) = %v, want nil", ref, err)
			}
			if !r.IsDigest() {
				t.Errorf("IsDigest(%q) = false, want true", ref)
			}
			if got := r.Digest(); got != testDigest {
				t.Errorf("Digest(%q) = %q, want %q", ref, got, testDigest)
			}
			if got := r.ActualImageRef(); got != want {
				t.Errorf("ActualImageRef(%q) = %q, want %q", ref, got, want)
			}
			// the display ref (the installed plugin's name) is file-system safe, and reads back as the same ref
			display := r.DisplayImageRef()
			if wantDisplay := "hub.steampipe.io/plugins/turbot/net@sha256-" + testDigestHex; display != wantDisplay {
				t.Errorf("DisplayImageRef(%q) = %q, want %q", ref, display, wantDisplay)
			}
			if got := NewImageRef(display).ActualImageRef(); got != want {
				t.Errorf("ActualImageRef of the display ref %q = %q, want %q", display, got, want)
			}
		})
	}
}

func TestDigestRefIsRefused(t *testing.T) {
	setTestImageRepo(t, "ghcr.io/turbot/steampipe", "hub.steampipe.io")

	for name, ref := range map[string]string{
		"too short":          "net@sha256:4652a1011f10",
		"too long":           "net@" + testDigest + "00",
		"not hex":            "net@sha256:" + strings.Repeat("z", 64),
		"upper case hex":     "net@sha256:" + strings.ToUpper(testDigestHex),
		"sha512":             "net@sha512:" + strings.Repeat("a", 128),
		"empty digest":       "net@sha256:",
		"no algorithm":       "net@" + testDigestHex + ":",
		"short display form": "net@sha256-4652a1011f10",
		"version and digest": "net@1.2.0@" + testDigest,
	} {
		t.Run(name, func(t *testing.T) {
			err := NewImageRef(ref).Validate()
			if err == nil {
				t.Fatalf("Validate(%q) = nil, want an error", ref)
			}
			if !strings.Contains(err.Error(), "sha256:") || !strings.Contains(err.Error(), "hex") {
				t.Errorf("Validate(%q) error %q does not name the expected form", ref, err)
			}
		})
	}
}

func TestNonDigestRefsAreUnchanged(t *testing.T) {
	setTestImageRepo(t, "ghcr.io/turbot/steampipe", "hub.steampipe.io")

	cases := []struct{ ref, actual, display string }{
		{"net", "ghcr.io/turbot/steampipe/plugins/turbot/net:latest", "hub.steampipe.io/plugins/turbot/net@latest"},
		{"net@1.2.0", "ghcr.io/turbot/steampipe/plugins/turbot/net:1.2.0", "hub.steampipe.io/plugins/turbot/net@1.2.0"},
		{"net@v1.2.0", "ghcr.io/turbot/steampipe/plugins/turbot/net:1.2.0", "hub.steampipe.io/plugins/turbot/net@1.2.0"},
		{"turbot/net@^1.2", "ghcr.io/turbot/steampipe/plugins/turbot/net:^1.2", "hub.steampipe.io/plugins/turbot/net@^1.2"},
		{"example.com/org/net@tag", "example.com/org/net:tag", "example.com/org/net@tag"},
		{"example.com/org/net:tag", "example.com/org/net:tag", "example.com/org/net@tag"},
	}
	for _, c := range cases {
		t.Run(c.ref, func(t *testing.T) {
			r := NewImageRef(c.ref)
			if err := r.Validate(); err != nil {
				t.Errorf("Validate(%q) = %v, want nil", c.ref, err)
			}
			if r.IsDigest() || r.Digest() != "" {
				t.Errorf("%q is not a digest ref", c.ref)
			}
			if got := r.ActualImageRef(); got != c.actual {
				t.Errorf("ActualImageRef(%q) = %q, want %q", c.ref, got, c.actual)
			}
			if got := r.DisplayImageRef(); got != c.display {
				t.Errorf("DisplayImageRef(%q) = %q, want %q", c.ref, got, c.display)
			}
		})
	}
}

func TestDigestRefKeepsItsDigestWhenAConstraintIsGiven(t *testing.T) {
	setTestImageRepo(t, "ghcr.io/turbot/steampipe", "hub.steampipe.io")

	got := NewImageRef("net@" + testDigest).DisplayImageRefConstraintOverride("latest")
	if want := "hub.steampipe.io/plugins/turbot/net@sha256-" + testDigestHex; got != want {
		t.Errorf("DisplayImageRefConstraintOverride = %q, want %q", got, want)
	}
	// a ref which is not pinned still takes the constraint
	if got, want := NewImageRef("net@1.2.0").DisplayImageRefConstraintOverride("^1"), "hub.steampipe.io/plugins/turbot/net@^1"; got != want {
		t.Errorf("DisplayImageRefConstraintOverride = %q, want %q", got, want)
	}
}

func TestPullReference(t *testing.T) {
	cases := []struct{ ref, reference, digest string }{
		{"ghcr.io/turbot/steampipe/plugins/turbot/net@" + testDigest, testDigest, testDigest},
		{"127.0.0.1:5000/turbot/net@" + testDigest, testDigest, testDigest},
		{"ghcr.io/turbot/steampipe/plugins/turbot/net:1.2.0", "1.2.0", ""},
		{"ghcr.io/turbot/steampipe/plugins/turbot/net:latest", "latest", ""},
		{"127.0.0.1:5000/turbot/net:1.2.0", "1.2.0", ""},
	}
	for _, c := range cases {
		reference, digest := pullReference(c.ref)
		if reference != c.reference || digest != c.digest {
			t.Errorf("pullReference(%q) = (%q, %q), want (%q, %q)", c.ref, reference, digest, c.reference, c.digest)
		}
	}
}
