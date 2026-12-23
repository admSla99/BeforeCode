package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/update/updatetest"
)

// bfcUpdateOn runs bfc update like bfcUpdate, for the platform
// "<goos>/<goarch>".
func bfcUpdateOn(t *testing.T, platform, version, exe string, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	cmd := newRootCmd(version)
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(append([]string{"update"}, args...))
	err := cmd.ExecuteContext(withPlace(context.Background(), place{dir: t.TempDir(), env: envOf(t), executable: exe, platform: platform}))
	return out.String(), err
}

// desktopReleases serves v0.2.0 (latest) for linux/goarch and points
// BFC_RELEASES_URL at it.
func desktopReleases(t *testing.T, goarch string) *updatetest.Server {
	t.Helper()
	srv := updatetest.New(t, "v0.2.0", updatetest.Release{Tag: "v0.2.0", GOOS: "linux", GOARCH: goarch, Binary: []byte("bfc v0.2.0")})
	setEnv(t, "BFC_RELEASES_URL", srv.URL)
	return srv
}

// bfc-efwv: --desktop installs bfc as before and names the download page of
// the Desktop app, also when bfc is current and on a platform without a
// download of the app.
func TestUpdateDesktopNamesTheDownloadPage(t *testing.T) {
	t.Parallel()
	for _, goarch := range []string{"amd64", "arm64"} {
		t.Run(goarch, func(t *testing.T) {
			t.Parallel()
			srv := desktopReleases(t, goarch)
			platform := "linux/" + goarch
			for current, said := range map[string]string{"v0.1.0": "updated bfc v0.1.0 -> v0.2.0", "v0.2.0": "bfc v0.2.0 is already installed"} {
				exe := installed(t, "bfc "+current)
				out, err := bfcUpdateOn(t, platform, current, exe, "--desktop")
				if err != nil {
					t.Fatalf("%s %s: bfc update --desktop: %v\n%s", platform, current, err, out)
				}
				for _, w := range []string{said, "Windows x64 and Linux x64", srv.URL + "/releases/tag/v0.2.0"} {
					if !strings.Contains(out, w) {
						t.Errorf("%s %s: output lacks %q:\n%s", platform, current, w, out)
					}
				}
				wantFile(t, exe, "bfc v0.2.0")
				wantOnlyFiles(t, filepath.Dir(exe), "bfc")
			}
		})
	}
}

// bfc-efwv: without --desktop nothing is said about the app, and a file of
// the old app beside bfc is left as it is: the new app offers to remove it.
func TestUpdateLeavesTheOldDesktopApp(t *testing.T) {
	t.Parallel()
	desktopReleases(t, "amd64")
	exe := installed(t, "bfc v0.1.0")
	app := filepath.Join(filepath.Dir(exe), "bfc-desktop")
	if err := os.WriteFile(app, []byte("old app"), 0o755); err != nil { //nolint:gosec // a fake binary
		t.Fatal(err)
	}
	out, err := bfcUpdateOn(t, "linux/amd64", "v0.1.0", exe)
	if err != nil {
		t.Fatalf("bfc update: %v\n%s", err, out)
	}
	if strings.Contains(out, "Desktop") || strings.Contains(out, "bfc-desktop") {
		t.Errorf("output names the Desktop app:\n%s", out)
	}
	wantFile(t, exe, "bfc v0.2.0")
	wantFile(t, app, "old app")
}

// bfc-efwv: --json carries the download page in note, and only with
// --desktop.
func TestUpdateDesktopJSON(t *testing.T) {
	t.Parallel()
	srv := desktopReleases(t, "amd64")
	for _, current := range []string{"v0.1.0", "v0.2.0"} {
		for _, desktop := range []bool{false, true} {
			exe := installed(t, "bfc "+current)
			args := []string{"--json"}
			if desktop {
				args = append(args, "--desktop")
			}
			out, err := bfcUpdateOn(t, "linux/amd64", current, exe, args...)
			if err != nil {
				t.Fatalf("bfc update %v: %v\n%s", args, err, out)
			}
			var got map[string]any
			if err := json.Unmarshal([]byte(out), &got); err != nil {
				t.Fatalf("output is not JSON: %v\n%s", err, out)
			}
			note, _ := got["note"].(string)
			if _, has := got["desktop"]; has {
				t.Errorf("%s: output has desktop: %s", current, out)
			}
			if strings.Contains(note, srv.URL+"/releases/tag/v0.2.0") != desktop || (!desktop && note != "") {
				t.Errorf("%s, --desktop %v: note = %q", current, desktop, note)
			}
		}
	}
}

// wantOnlyFiles checks that dir holds exactly the named files.
func wantOnlyFiles(t *testing.T, dir string, names ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	if strings.Join(got, " ") != strings.Join(names, " ") {
		t.Errorf("%s holds %q, want %q", dir, got, names)
	}
}
