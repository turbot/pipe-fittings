package plugin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Masterminds/semver/v3"
	"github.com/turbot/pipe-fittings/v2/app_specific"
	"github.com/turbot/pipe-fittings/v2/versionfile"
)

const (
	testHubPrefix  = "hub.steampipe.io/plugins/turbot/"
	testDigestHex  = "4652a1011f1062399a0e88becac8dbbf3a91320c232b8df98df000990e0f1c03"
	pinnedName     = testHubPrefix + "net@sha256-" + testDigestHex
	unpinnedName   = testHubPrefix + "aws@latest"
	otherPinned    = "example.com/org/other@sha256-" + testDigestHex
	versionCheckTo = "hub.steampipe.io:443"
)

// hubRequests counts the requests which tried to reach the Hub: the tests send every
// https request through a proxy which refuses it, and counts the attempt
var hubRequests atomic.Int64

func TestMain(m *testing.M) {
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodConnect && r.Host == versionCheckTo {
			hubRequests.Add(1)
		}
		w.WriteHeader(http.StatusBadGateway)
	}))
	// the proxy settings are read once, at the first request
	os.Setenv("HTTPS_PROXY", proxy.URL)
	os.Setenv("https_proxy", proxy.URL)
	os.Unsetenv("NO_PROXY")
	os.Unsetenv("no_proxy")

	app_specific.AppVersion = semver.MustParse("1.0.0")

	code := m.Run()
	proxy.Close()
	os.Exit(code)
}

// writeVersionFile installs the named plugins in a fresh install dir
func writeVersionFile(t *testing.T, names ...string) map[string]*versionfile.InstalledVersion {
	t.Helper()
	oldInstallDir, oldDisplay := app_specific.InstallDir, app_specific.DefaultImageRepoDisplayURL
	app_specific.InstallDir = t.TempDir()
	app_specific.DefaultImageRepoDisplayURL = "hub.steampipe.io"
	t.Cleanup(func() {
		app_specific.InstallDir = oldInstallDir
		app_specific.DefaultImageRepoDisplayURL = oldDisplay
	})

	v, err := versionfile.LoadPluginVersionFile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		installed := versionfile.EmptyInstalledVersion()
		installed.Name = name
		installed.Version = "1.2.0"
		installed.LastCheckedDate = "2020-01-01T00:00:00Z"
		v.Plugins[name] = installed
	}
	if err := v.Save(); err != nil {
		t.Fatal(err)
	}
	return v.Plugins
}

func TestIsDigestPinned(t *testing.T) {
	for name, want := range map[string]bool{
		pinnedName:  true,
		otherPinned: true,
		testHubPrefix + "net@sha256:" + testDigestHex: true,
		unpinnedName:                     false,
		testHubPrefix + "net@1.2.0":      false,
		testHubPrefix + "net@^1":         false,
		testHubPrefix + "net@sha256-abc": false,
		"local/net":                      false,
	} {
		if got := IsDigestPinned(name); got != want {
			t.Errorf("IsDigestPinned(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestUpdateReportsSkipDigestPinnedPlugins(t *testing.T) {
	plugins := writeVersionFile(t, pinnedName, otherPinned)
	before := hubRequests.Load()

	for name, report := range map[string]map[string]PluginVersionCheckReport{
		"GetUpdateReport":    GetUpdateReport(context.Background(), "test", []*versionfile.InstalledVersion{plugins[pinnedName], plugins[otherPinned]}),
		"GetAllUpdateReport": GetAllUpdateReport(context.Background(), "test", plugins),
	} {
		if len(report) != 0 {
			t.Errorf("%s reported on digest-pinned plugins: %v", name, report)
		}
	}
	if got := hubRequests.Load() - before; got != 0 {
		t.Errorf("the version check made %d Hub requests for digest-pinned plugins, want none", got)
	}

	// nothing was checked, so nothing was marked as checked
	v, err := versionfile.LoadPluginVersionFile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{pinnedName, otherPinned} {
		if got := v.Plugins[name].LastCheckedDate; got != "2020-01-01T00:00:00Z" {
			t.Errorf("last_checked_date of %s = %q, want it unchanged", name, got)
		}
	}
}

func TestUpdateReportsAskTheHubOnlyAboutPluginsWhichAreNotPinned(t *testing.T) {
	plugins := writeVersionFile(t, pinnedName, unpinnedName)
	before := hubRequests.Load()

	// the Hub is unreachable here (the proxy refuses): what matters is that it is asked, once, and about the unpinned plugin only
	reports := GetAllUpdateReport(context.Background(), "test", plugins)
	if got := hubRequests.Load() - before; got != 1 {
		t.Errorf("the version check made %d Hub requests, want 1 (for the plugin which is not pinned)", got)
	}
	for key := range reports {
		if strings.Contains(key, "net") {
			t.Errorf("the pinned plugin was reported on: %s", key)
		}
	}

	v, err := versionfile.LoadPluginVersionFile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got := v.Plugins[pinnedName].LastCheckedDate; got != "2020-01-01T00:00:00Z" {
		t.Errorf("last_checked_date of the pinned plugin = %q, want it unchanged", got)
	}
	if got := v.Plugins[unpinnedName].LastCheckedDate; got == "2020-01-01T00:00:00Z" {
		t.Errorf("last_checked_date of the plugin which is not pinned was not updated")
	}
}

func TestGetPinnedPlugins(t *testing.T) {
	plugins := writeVersionFile(t, pinnedName, otherPinned, unpinnedName)
	pinned := GetPinnedPlugins([]*versionfile.InstalledVersion{plugins[pinnedName], plugins[unpinnedName], plugins[otherPinned]})
	if len(pinned) != 2 || pinned[0].Name != pinnedName || pinned[1].Name != otherPinned {
		t.Errorf("GetPinnedPlugins = %v, want [%s %s]", pinned, pinnedName, otherPinned)
	}
}

func TestLatestVersionOfADigestIsNotAskedOfTheHub(t *testing.T) {
	before := hubRequests.Load()
	for _, constraint := range []string{"sha256-" + testDigestHex, "sha256:" + testDigestHex} {
		_, err := GetLatestPluginVersionByConstraint(context.Background(), "test", "turbot", "net", constraint)
		if err == nil || !strings.Contains(err.Error(), "pinned by digest") {
			t.Errorf("GetLatestPluginVersionByConstraint(%q) error = %v, want one saying the plugin is pinned by digest", constraint, err)
		}
	}
	if got := hubRequests.Load() - before; got != 0 {
		t.Errorf("made %d Hub requests for a digest, want none", got)
	}

	// a version constraint is still asked of the Hub
	_, _ = GetLatestPluginVersionByConstraint(context.Background(), "test", "turbot", "net", "^1")
	if got := hubRequests.Load() - before; got != 1 {
		t.Errorf("made %d Hub requests for a version constraint, want 1", got)
	}
}
