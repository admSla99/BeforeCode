package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/update/updatetest"
)

// bfcUpdateOn runs bfc update like bfcUpdate, for the platform
// "<goos>/<goarch>" and with install as the Desktop install when not nil.
func bfcUpdateOn(t *testing.T, platform, version, exe string, install func(dir, app string) error, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	cmd := newRootCmd(version)
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(append([]string{"update"}, args...))
	p := place{dir: t.TempDir(), env: envOf(t), executable: exe, platform: platform, installDesktop: install}
	err := cmd.ExecuteContext(withPlace(context.Background(), p))
	return out.String(), err
}

// desktopReleases serves v0.1.0 and v0.2.0 (latest) for linux/amd64 with
// Desktop archives, v0.3.0 with a bad Desktop checksum and v0.4.0 with a
// bad bfc checksum, and points BFC_RELEASES_URL at it.
func desktopReleases(t *testing.T) *updatetest.Server {
	t.Helper()
	rel := func(tag string) updatetest.Release {
		return updatetest.Release{Tag: tag, GOOS: "linux", GOARCH: "amd64", Binary: []byte("bfc " + tag), Desktop: []byte("app " + tag)}
	}
	badDesktop := rel("v0.3.0")
	badDesktop.DesktopBadChecksum = true
	badBfc := rel("v0.4.0")
	badBfc.BadChecksum = true
	srv := updatetest.New(t, "v0.2.0", rel("v0.1.0"), rel("v0.2.0"), badDesktop, badBfc)
	setEnv(t, "BFC_RELEASES_URL", srv.URL)
	return srv
}

// withDesktop puts a Linux Desktop app holding content next to exe.
func withDesktop(t *testing.T, exe, content string) string {
	t.Helper()
	app := filepath.Join(filepath.Dir(exe), "bfc-desktop")
	if err := os.WriteFile(app, []byte(content), 0o755); err != nil { //nolint:gosec // a fake binary
		t.Fatal(err)
	}
	return app
}

// AC-10: with the Desktop app next to bfc, both are updated.
func TestUpdateUpdatesTheDesktopApp(t *testing.T) {
	t.Parallel()
	desktopReleases(t)
	exe := installed(t, "bfc v0.1.0")
	app := withDesktop(t, exe, "app v0.1.0")
	out, err := bfcUpdateOn(t, "linux/amd64", "v0.1.0", exe, nil)
	if err != nil {
		t.Fatalf("bfc update: %v\n%s", err, out)
	}
	for _, w := range []string{"updated bfc v0.1.0 -> v0.2.0", "updated bfc-desktop v0.1.0 -> v0.2.0"} {
		if !strings.Contains(out, w) {
			t.Errorf("output lacks %q:\n%s", w, out)
		}
	}
	wantFile(t, exe, "bfc v0.2.0")
	wantFile(t, app, "app v0.2.0")
	wantOnlyFiles(t, filepath.Dir(exe), "bfc", "bfc-desktop")
}

// AC-11: without the Desktop app next to bfc, only bfc is updated.
func TestUpdateWithoutTheDesktopApp(t *testing.T) {
	t.Parallel()
	desktopReleases(t)
	exe := installed(t, "bfc v0.1.0")
	out, err := bfcUpdateOn(t, "linux/amd64", "v0.1.0", exe, nil)
	if err != nil {
		t.Fatalf("bfc update: %v\n%s", err, out)
	}
	if strings.Contains(out, "bfc-desktop") {
		t.Errorf("output names the Desktop app:\n%s", out)
	}
	wantOnlyFiles(t, filepath.Dir(exe), "bfc")
}

// AC-11: --desktop installs the app of the target version, also when bfc
// is already current.
func TestUpdateDesktopInstallsTheApp(t *testing.T) {
	t.Parallel()
	desktopReleases(t)
	for _, current := range []string{"v0.1.0", "v0.2.0"} {
		exe := installed(t, "bfc "+current)
		out, err := bfcUpdateOn(t, "linux/amd64", current, exe, nil, "--desktop")
		if err != nil {
			t.Fatalf("%s: bfc update --desktop: %v\n%s", current, err, out)
		}
		if !strings.Contains(out, "installed bfc-desktop v0.2.0") {
			t.Errorf("%s: output lacks the install:\n%s", current, out)
		}
		wantFile(t, exe, "bfc v0.2.0")
		wantFile(t, filepath.Join(filepath.Dir(exe), "bfc-desktop"), "app v0.2.0")
	}
}

// AC-12: a bad checksum of either archive changes neither.
func TestUpdateDesktopChecksumFailures(t *testing.T) {
	t.Parallel()
	desktopReleases(t)
	for tag, want := range map[string]string{"v0.3.0": "expected", "v0.4.0": "expected"} {
		exe := installed(t, "bfc v0.2.0")
		app := withDesktop(t, exe, "app v0.2.0")
		out, err := bfcUpdateOn(t, "linux/amd64", "v0.2.0", exe, nil, tag)
		if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "unchanged") {
			t.Errorf("%s: err = %v\n%s", tag, err, out)
		}
		wantFile(t, exe, "bfc v0.2.0")
		wantFile(t, app, "app v0.2.0")
		wantOnlyFiles(t, filepath.Dir(exe), "bfc", "bfc-desktop")
	}
}

// AC-12: when replacing the app fails, bfc is put back.
func TestUpdateRestoresBfcWhenTheAppFails(t *testing.T) {
	t.Parallel()
	desktopReleases(t)
	exe := installed(t, "bfc v0.1.0")
	app := withDesktop(t, exe, "app v0.1.0")
	failing := func(string, string) error { return errors.New("the app is locked") }
	out, err := bfcUpdateOn(t, "linux/amd64", "v0.1.0", exe, failing)
	if err == nil || !strings.Contains(err.Error(), "the app is locked") || !strings.Contains(err.Error(), "unchanged") {
		t.Errorf("err = %v\n%s", err, out)
	}
	wantFile(t, exe, "bfc v0.1.0")
	wantFile(t, app, "app v0.1.0")
}

// releasesWithoutDesktop serves, for linux/amd64, v0.2.0 (latest) without
// checksums-desktop.txt and v0.3.0 whose checksums-desktop.txt has no line
// for the platform.
func releasesWithoutDesktop(t *testing.T) *updatetest.Server {
	t.Helper()
	srv := updatetest.New(t, "v0.2.0",
		updatetest.Release{Tag: "v0.2.0", GOOS: "linux", GOARCH: "amd64", Binary: []byte("bfc v0.2.0")},
		updatetest.Release{Tag: "v0.3.0", GOOS: "linux", GOARCH: "amd64", Binary: []byte("bfc v0.3.0"), Desktop: []byte("app v0.3.0"), NoDesktopLine: true})
	setEnv(t, "BFC_RELEASES_URL", srv.URL)
	return srv
}

// bfc-4z9e AC-1, AC-2: a release without a Desktop download for the
// platform updates bfc alone and says where the new app is.
func TestUpdateWithoutADesktopDownload(t *testing.T) {
	t.Parallel()
	srv := releasesWithoutDesktop(t)
	for _, tag := range []string{"v0.2.0", "v0.3.0"} {
		exe := installed(t, "bfc v0.1.0")
		app := withDesktop(t, exe, "app v0.1.0")
		install := func(string, string) error { return errors.New("the app must not be replaced") }
		out, err := bfcUpdateOn(t, "linux/amd64", "v0.1.0", exe, install, tag)
		if err != nil {
			t.Fatalf("%s: bfc update: %v\n%s", tag, err, out)
		}
		for _, w := range []string{"updated bfc v0.1.0 -> " + tag, "note: ", app + " is not updated any more", srv.URL + "/releases/tag/" + tag, "delete"} {
			if !strings.Contains(out, w) {
				t.Errorf("%s: output lacks %q:\n%s", tag, w, out)
			}
		}
		if strings.Contains(out, "updated bfc-desktop") {
			t.Errorf("%s: output says the app was updated:\n%s", tag, out)
		}
		wantFile(t, exe, "bfc "+tag)
		wantFile(t, app, "app v0.1.0")
		wantOnlyFiles(t, filepath.Dir(exe), "bfc", "bfc-desktop")
	}
}

// bfc-4z9e: a roll back to a release without a Desktop download, such as
// one from before the Desktop app, updates bfc alone too, but does not
// send anyone there for a new app or call the installed one old.
func TestUpdateRollsBackWithoutADesktopDownload(t *testing.T) {
	t.Parallel()
	releasesWithoutDesktop(t)
	exe := installed(t, "bfc v0.4.0")
	app := withDesktop(t, exe, "app v0.4.0")
	out, err := bfcUpdateOn(t, "linux/amd64", "v0.4.0", exe, nil, "v0.2.0")
	if err != nil {
		t.Fatalf("bfc update v0.2.0: %v\n%s", err, out)
	}
	if want := "note: bfc v0.2.0 has no download of the Desktop app, so " + app + " is unchanged"; !strings.Contains(out, want) {
		t.Errorf("output lacks %q:\n%s", want, out)
	}
	for _, w := range []string{"new Desktop app", "delete"} {
		if strings.Contains(out, w) {
			t.Errorf("output has %q:\n%s", w, out)
		}
	}
	wantFile(t, exe, "bfc v0.2.0")
	wantFile(t, app, "app v0.4.0")
}

// bfc-4z9e AC-3: a Desktop download that is there but cannot be fetched
// or checked changes neither.
func TestUpdateBrokenDesktopDownloadChangesNothing(t *testing.T) {
	t.Parallel()
	const archive = "bfc-desktop_0.2.0_linux_amd64.tar.gz"
	for name, r := range map[string]updatetest.Release{
		"wrong checksum":                {DesktopBadChecksum: true},
		"listed archive missing":        {NoDesktopArchive: true},
		"failing checksums-desktop.txt": {Failing: []string{"checksums-desktop.txt"}},
		"failing archive":               {Failing: []string{archive}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r.Tag, r.GOOS, r.GOARCH = "v0.2.0", "linux", "amd64"
			r.Binary, r.Desktop = []byte("bfc v0.2.0"), []byte("app v0.2.0")
			setEnv(t, "BFC_RELEASES_URL", updatetest.New(t, "v0.2.0", r).URL)
			exe := installed(t, "bfc v0.1.0")
			app := withDesktop(t, exe, "app v0.1.0")
			out, err := bfcUpdateOn(t, "linux/amd64", "v0.1.0", exe, nil)
			if err == nil || !strings.Contains(err.Error(), "bfc and bfc-desktop v0.1.0 are unchanged") {
				t.Errorf("err = %v\n%s", err, out)
			}
			wantFile(t, exe, "bfc v0.1.0")
			wantFile(t, app, "app v0.1.0")
			wantOnlyFiles(t, filepath.Dir(exe), "bfc", "bfc-desktop")
		})
	}
}

// bfc-4z9e AC-4: --desktop without an installed app has nothing to
// install, so it changes nothing, also when bfc is already current.
func TestUpdateDesktopWithoutADesktopDownload(t *testing.T) {
	t.Parallel()
	srv := releasesWithoutDesktop(t)
	for _, tag := range []string{"v0.2.0", "v0.3.0"} {
		for _, current := range []string{"v0.1.0", tag} {
			exe := installed(t, "bfc "+current)
			out, err := bfcUpdateOn(t, "linux/amd64", current, exe, nil, "--desktop", tag)
			if err == nil {
				t.Fatalf("%s -> %s: bfc update --desktop passed:\n%s", current, tag, out)
			}
			for _, w := range []string{srv.URL + "/releases/tag/" + tag, "bfc " + current + " is unchanged"} {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("%s -> %s: err lacks %q: %v", current, tag, w, err)
				}
			}
			wantFile(t, exe, "bfc "+current)
			wantOnlyFiles(t, filepath.Dir(exe), "bfc")
		}
	}
}

// bfc-4z9e AC-5: --json says that the app was not updated, and why.
func TestUpdateJSONWithoutADesktopDownload(t *testing.T) {
	t.Parallel()
	srv := releasesWithoutDesktop(t)
	exe := installed(t, "bfc v0.1.0")
	withDesktop(t, exe, "app v0.1.0")
	out, err := bfcUpdateOn(t, "linux/amd64", "v0.1.0", exe, nil, "--json")
	if err != nil {
		t.Fatalf("bfc update --json: %v\n%s", err, out)
	}
	var got struct {
		Installed bool   `json:"installed"`
		Note      string `json:"note"`
		Desktop   struct {
			Installed bool   `json:"installed"`
			Version   string `json:"version"`
			Updated   *bool  `json:"updated"`
		} `json:"desktop"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out)
	}
	if !got.Installed || !got.Desktop.Installed || got.Desktop.Version != "v0.2.0" || got.Desktop.Updated == nil || *got.Desktop.Updated {
		t.Errorf("got %s", out)
	}
	if !strings.Contains(got.Note, srv.URL+"/releases/tag/v0.2.0") {
		t.Errorf("note = %q", got.Note)
	}
}

// AC-13: --desktop on a platform without a Desktop download fails before
// any request; plain bfc update there ignores a hand-built app.
func TestUpdateDesktopUnsupportedPlatform(t *testing.T) {
	t.Parallel()
	srv := updatetest.New(t, "v0.2.0", updatetest.Release{Tag: "v0.2.0", GOOS: "linux", GOARCH: "arm64", Binary: []byte("bfc v0.2.0")})
	setEnv(t, "BFC_RELEASES_URL", srv.URL)
	exe := installed(t, "bfc v0.1.0")
	out, err := bfcUpdateOn(t, "linux/arm64", "v0.1.0", exe, nil, "--desktop")
	if err == nil || !strings.Contains(err.Error(), "linux/amd64") || !strings.Contains(err.Error(), "desktop/") {
		t.Errorf("err = %v\n%s", err, out)
	}
	if len(srv.Requests()) != 0 {
		t.Errorf("requests: %v", srv.Requests())
	}
	wantFile(t, exe, "bfc v0.1.0")

	app := withDesktop(t, exe, "hand-built app")
	if out, err := bfcUpdateOn(t, "linux/arm64", "v0.1.0", exe, nil); err != nil {
		t.Fatalf("bfc update: %v\n%s", err, out)
	}
	wantFile(t, exe, "bfc v0.2.0")
	wantFile(t, app, "hand-built app")
}

// AC-13: --check --json reports the Desktop app.
func TestUpdateCheckJSONReportsTheDesktopApp(t *testing.T) {
	t.Parallel()
	desktopReleases(t)
	for _, withApp := range []bool{false, true} {
		exe := installed(t, "bfc v0.1.0")
		if withApp {
			withDesktop(t, exe, "app")
		}
		out, err := bfcUpdateOn(t, "linux/amd64", "v0.1.0", exe, nil, "--check", "--json")
		wantExit(t, err, 1, out)
		var got struct {
			Desktop *struct {
				Installed bool   `json:"installed"`
				Version   string `json:"version"`
			} `json:"desktop"`
		}
		if err := json.Unmarshal([]byte(out), &got); err != nil || got.Desktop == nil {
			t.Fatalf("output: %v\n%s", err, out)
		}
		want := ""
		if withApp {
			want = "v0.1.0"
		}
		if got.Desktop.Installed != withApp || got.Desktop.Version != want {
			t.Errorf("app %v: desktop %+v", withApp, *got.Desktop)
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
