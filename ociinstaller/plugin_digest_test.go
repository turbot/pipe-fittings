package ociinstaller

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/opencontainers/go-digest"
	specs "github.com/opencontainers/image-spec/specs-go"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/turbot/pipe-fittings/v2/app_specific"
	"github.com/turbot/pipe-fittings/v2/versionfile"
)

const (
	fakeRepoPath     = "turbot/steampipe/plugins/turbot/net"
	fakeLayerType    = "application/vnd.test.plugin.linux-amd64.layer.v1+gzip"
	fakeConfigType   = "application/vnd.test.plugin.config.v1+json"
	fakePluginBinary = "net.plugin"
)

type fakeMediaTypes struct{}

func (fakeMediaTypes) MediaTypeForPlatform(ImageType) ([]string, error) {
	return []string{fakeLayerType}, nil
}
func (fakeMediaTypes) SharedMediaTypes(ImageType) []string { return nil }
func (fakeMediaTypes) ConfigMediaTypes() []string          { return []string{fakeConfigType} }

// fakeRegistry serves one plugin image, by digest only, and records what it was asked for
type fakeRegistry struct {
	server         *httptest.Server
	manifest       []byte
	manifestDigest string
	blobs          map[string][]byte

	mu       sync.Mutex
	requests []string
}

func newFakeRegistry(t *testing.T, version string) *fakeRegistry {
	t.Helper()

	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	zw.Name = fakePluginBinary
	_, _ = zw.Write([]byte("#!/bin/sh\necho net plugin\n"))
	_ = zw.Close()

	config, err := json.Marshal(map[string]any{"schemaVersion": "2020-11-18", "plugin": map[string]any{"version": version}})
	if err != nil {
		t.Fatal(err)
	}
	blobs := map[string][]byte{}
	describe := func(mediaType string, data []byte, annotations map[string]string) ocispec.Descriptor {
		d := digest.FromBytes(data)
		blobs[d.String()] = data
		return ocispec.Descriptor{MediaType: mediaType, Digest: d, Size: int64(len(data)), Annotations: annotations}
	}
	manifest := ocispec.Manifest{
		Versioned: specs.Versioned{SchemaVersion: 2},
		MediaType: ocispec.MediaTypeImageManifest,
		Config:    describe(fakeConfigType, config, nil),
		Layers: []ocispec.Descriptor{
			describe(fakeLayerType, gz.Bytes(), map[string]string{ocispec.AnnotationTitle: fakePluginBinary + ".gz"}),
		},
	}
	manifestBytes, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}

	r := &fakeRegistry{
		manifest:       manifestBytes,
		manifestDigest: fmt.Sprintf("sha256:%x", sha256.Sum256(manifestBytes)),
		blobs:          blobs,
	}
	r.server = httptest.NewServer(http.HandlerFunc(r.handle))
	t.Cleanup(r.server.Close)
	return r
}

func (r *fakeRegistry) host() string { return strings.TrimPrefix(r.server.URL, "http://") }

// manifestRefs returns what was asked for from /manifests/, in order
func (r *fakeRegistry) manifestRefs() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var refs []string
	for _, req := range r.requests {
		if i := strings.Index(req, "/manifests/"); i >= 0 {
			refs = append(refs, req[i+len("/manifests/"):])
		}
	}
	return refs
}

func (r *fakeRegistry) handle(w http.ResponseWriter, req *http.Request) {
	r.mu.Lock()
	r.requests = append(r.requests, req.URL.Path)
	r.mu.Unlock()

	prefix := "/v2/" + fakeRepoPath
	switch {
	case req.URL.Path == "/v2/" || req.URL.Path == "/v2":
		w.WriteHeader(http.StatusOK)
	case strings.HasPrefix(req.URL.Path, prefix+"/manifests/"):
		ref := strings.TrimPrefix(req.URL.Path, prefix+"/manifests/")
		if ref != r.manifestDigest {
			// the registry knows the image by its digest only: a tag, or any other digest, is unknown
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"errors":[{"code":"MANIFEST_UNKNOWN","message":"manifest unknown"}]}`))
			return
		}
		w.Header().Set("Content-Type", ocispec.MediaTypeImageManifest)
		w.Header().Set("Docker-Content-Digest", r.manifestDigest)
		w.Header().Set("Content-Length", fmt.Sprint(len(r.manifest)))
		if req.Method != http.MethodHead {
			_, _ = w.Write(r.manifest)
		}
	case strings.HasPrefix(req.URL.Path, prefix+"/blobs/"):
		blob, ok := r.blobs[strings.TrimPrefix(req.URL.Path, prefix+"/blobs/")]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Length", fmt.Sprint(len(blob)))
		w.Header().Set("Docker-Content-Digest", digest.FromBytes(blob).String())
		if req.Method != http.MethodHead {
			_, _ = w.Write(blob)
		}
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// installFromFakeRegistry points the installer at the fake registry, in a fresh install dir,
// and installs ref the way a CLI does
func installFromFakeRegistry(t *testing.T, r *fakeRegistry, ref string, constraint string) (*OciImage[*PluginImage, *PluginImageConfig], error) {
	t.Helper()

	// the fake registry stands in for ghcr.io/turbot/steampipe
	setTestImageRepo(t, r.host()+"/turbot/steampipe", "hub.steampipe.io")
	// own the places the installer and the docker credential store read
	installDir := t.TempDir()
	oldInstallDir := app_specific.InstallDir
	app_specific.InstallDir = installDir
	t.Cleanup(func() { app_specific.InstallDir = oldInstallDir })
	t.Setenv("HOME", t.TempDir())
	t.Setenv("DOCKER_CONFIG", t.TempDir())

	// a CLI reads the beacons while the install runs
	sub := make(chan struct{}, 16)
	return InstallPlugin(context.Background(), ref, constraint, sub, r.host(), fakeMediaTypes{}, func(c *pluginInstallConfig) {
		c.plainHTTP = true
		c.skipConfigFile = true
	})
}

func TestInstallPluginByDigest(t *testing.T) {
	r := newFakeRegistry(t, "1.2.0")
	digestRef := "net@" + r.manifestDigest

	image, err := installFromFakeRegistry(t, r, digestRef, "")
	if err != nil {
		t.Fatalf("InstallPlugin(%q) failed: %s", digestRef, err)
	}

	// the manifest was fetched by its digest, never by a tag
	refs := r.manifestRefs()
	if len(refs) == 0 {
		t.Fatal("no manifest was requested")
	}
	for _, ref := range refs {
		if ref != r.manifestDigest {
			t.Errorf("manifest requested as %q, want only the digest %q (all: %v)", ref, r.manifestDigest, refs)
		}
	}

	if got := string(image.OCIDescriptor.Digest); got != r.manifestDigest {
		t.Errorf("image digest = %q, want %q", got, r.manifestDigest)
	}

	// the record is keyed by the digest form, keeps the digest and takes the version from the image config
	versions, err := versionfile.LoadPluginVersionFile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	key := "hub.steampipe.io/plugins/turbot/net@sha256-" + strings.TrimPrefix(r.manifestDigest, "sha256:")
	installed, ok := versions.Plugins[key]
	if !ok {
		t.Fatalf("versions.json has no record %q: %v", key, versions.Plugins)
	}
	if installed.ImageDigest != r.manifestDigest {
		t.Errorf("image_digest = %q, want %q", installed.ImageDigest, r.manifestDigest)
	}
	if installed.Version != "1.2.0" {
		t.Errorf("version = %q, want 1.2.0", installed.Version)
	}
	if want := r.host() + "/turbot/steampipe/plugins/turbot/net@" + r.manifestDigest; installed.InstalledFrom != want {
		t.Errorf("installed_from = %q, want %q", installed.InstalledFrom, want)
	}

	// the binary is installed where the record's name says
	if _, err := os.Stat(filepath.Join(app_specific.InstallDir, "plugins", filepath.FromSlash(key), fakePluginBinary)); err != nil {
		t.Errorf("the plugin binary was not installed under the record's name: %s", err)
	}
}

func TestInstallPluginByDigestIgnoresTheConstraint(t *testing.T) {
	r := newFakeRegistry(t, "1.2.0")

	// a CLI which has no version to resolve for a digest passes whatever it has
	if _, err := installFromFakeRegistry(t, r, "net@"+r.manifestDigest, "latest"); err != nil {
		t.Fatalf("InstallPlugin failed: %s", err)
	}
	versions, err := versionfile.LoadPluginVersionFile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for name := range versions.Plugins {
		if strings.HasSuffix(name, "@latest") {
			t.Errorf("a digest install was recorded as %q", name)
		}
	}
	if len(versions.Plugins) != 1 {
		t.Errorf("want one record, got %v", versions.Plugins)
	}
}

func TestInstallPluginByDigestNotInTheRegistry(t *testing.T) {
	r := newFakeRegistry(t, "1.2.0")
	missing := "sha256:" + strings.Repeat("0", 64)

	_, err := installFromFakeRegistry(t, r, "net@"+missing, "")
	if err == nil {
		t.Fatal("InstallPlugin of a digest the registry does not hold succeeded")
	}
	if !strings.Contains(err.Error(), missing) {
		t.Errorf("error %q does not name the digest %s", err, missing)
	}
	for _, ref := range r.manifestRefs() {
		if ref != missing {
			t.Errorf("manifest requested as %q, want only the digest %q", ref, missing)
		}
	}
}

func TestInstallPluginByMalformedDigest(t *testing.T) {
	r := newFakeRegistry(t, "1.2.0")

	for _, ref := range []string{"net@sha256:abc", "net@sha512:" + strings.Repeat("a", 128), "net@sha256:" + strings.Repeat("A", 64)} {
		_, err := installFromFakeRegistry(t, r, ref, "")
		if err == nil || !strings.Contains(err.Error(), "sha256:<64 lowercase hex digits>") {
			t.Errorf("InstallPlugin(%q) error = %v, want one naming the expected form", ref, err)
		}
	}
	if refs := r.manifestRefs(); len(refs) != 0 {
		t.Errorf("a malformed digest reached the registry: %v", refs)
	}
}

func TestInstallPluginByTagStillPullsByTag(t *testing.T) {
	r := newFakeRegistry(t, "1.2.0")

	// the fake registry holds no tags: the pull must ask for the tag, and fail as a tag pull does
	_, err := installFromFakeRegistry(t, r, "net@1.2.0", "1.2.0")
	if err == nil {
		t.Fatal("a tag the registry does not hold was installed")
	}
	if strings.Contains(err.Error(), "digest") {
		t.Errorf("a tag pull failed with a digest error: %s", err)
	}
	if refs := r.manifestRefs(); len(refs) == 0 || refs[0] != "1.2.0" {
		t.Errorf("manifest requested as %v, want the tag 1.2.0", refs)
	}
}
