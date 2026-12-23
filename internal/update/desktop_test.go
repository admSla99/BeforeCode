package update_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/update"
	"github.com/admSla99/BeforeCode/internal/update/updatetest"
)

func TestDesktopAsset(t *testing.T) {
	t.Parallel()
	for platform, want := range map[[2]string]string{
		{"windows", "amd64"}: "bfc-desktop_0.6.0_windows_amd64.zip",
		{"darwin", "arm64"}:  "bfc-desktop_0.6.0_darwin_arm64.zip",
		{"linux", "amd64"}:   "bfc-desktop_0.6.0_linux_amd64.tar.gz",
	} {
		got, err := update.DesktopAsset("v0.6.0", platform[0], platform[1])
		if err != nil || got != want {
			t.Errorf("%v: %q, %v; want %q", platform, got, err, want)
		}
	}
}

// AC-13: a platform without a Desktop download is refused with the
// supported platforms and building from desktop/.
func TestDesktopAssetUnsupported(t *testing.T) {
	t.Parallel()
	for _, platform := range [][2]string{{"linux", "arm64"}, {"darwin", "amd64"}, {"windows", "arm64"}, {"freebsd", "amd64"}} {
		_, err := update.DesktopAsset("v0.6.0", platform[0], platform[1])
		if !errors.Is(err, update.ErrNoDesktop) {
			t.Fatalf("%v: %v", platform, err)
		}
		for _, w := range []string{platform[0] + "/" + platform[1], "windows/amd64", "darwin/arm64", "linux/amd64", "desktop/"} {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%v: %q lacks %q", platform, err, w)
			}
		}
	}
}

// desktopPlatforms are the platforms whose app this host can extract; a
// macOS bundle holds a symbolic link, which Windows may refuse.
func desktopPlatforms() [][2]string {
	p := [][2]string{{"windows", "amd64"}, {"linux", "amd64"}}
	if runtime.GOOS != "windows" {
		p = append(p, [2]string{"darwin", "arm64"})
	}
	return p
}

// appBinary is the path of the executable inside an extracted app.
func appBinary(app, goos string) string {
	if goos == "darwin" {
		return filepath.Join(app, "Contents", "MacOS", "bfc-desktop")
	}
	return app
}

func TestDownloadDesktopExtractsTheApp(t *testing.T) {
	t.Parallel()
	for _, platform := range desktopPlatforms() {
		goos, goarch := platform[0], platform[1]
		srv := updatetest.New(t, "v0.6.0", updatetest.Release{Tag: "v0.6.0", GOOS: goos, GOARCH: goarch, Binary: []byte("bfc"), Desktop: []byte("new app")})
		dir := t.TempDir()
		app, err := update.DownloadDesktop(context.Background(), srv.URL, "v0.6.0", goos, goarch, dir)
		if err != nil {
			t.Fatalf("%s: %v", goos, err)
		}
		if filepath.Base(app) != update.DesktopApp(goos) {
			t.Errorf("%s: app at %s", goos, app)
		}
		data, err := os.ReadFile(appBinary(app, goos))
		if err != nil || string(data) != "new app" {
			t.Errorf("%s: app holds %q, %v", goos, data, err)
		}
		if goos != "windows" && runtime.GOOS != "windows" {
			if fi, err := os.Stat(appBinary(app, goos)); err != nil || fi.Mode().Perm()&0o100 == 0 {
				t.Errorf("%s: the app is not executable: %v", goos, fi.Mode())
			}
		}
		if goos == "darwin" {
			if target, err := os.Readlink(filepath.Join(app, "Contents", "Resources", "current")); err != nil || target != "../MacOS" {
				t.Errorf("link: %q, %v", target, err)
			}
		}
		// Only the app: the bfc beside it in the archive is not extracted.
		if entries, _ := os.ReadDir(dir); len(entries) != 1 {
			t.Errorf("%s: dir holds %v", goos, entries)
		}
	}
}

// AC-12: a missing archive, a missing checksum file or a mismatch is an
// error that says why, and nothing is left in dir.
func TestDownloadDesktopFailures(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		release updatetest.Release
		want    string
	}{
		"no Desktop download":  {updatetest.Release{}, "checksums-desktop.txt"},
		"missing archive":      {updatetest.Release{Desktop: []byte("app"), NoDesktopArchive: true}, "bfc-desktop_0.6.0_linux_amd64.tar.gz"},
		"checksum mismatch":    {updatetest.Release{Desktop: []byte("app"), DesktopBadChecksum: true}, "expected " + strings.Repeat("0", 64)},
		"unsupported platform": {updatetest.Release{Desktop: []byte("app"), GOARCH: "arm64"}, "linux/amd64"},
	} {
		r := tc.release
		r.Tag, r.GOOS, r.Binary = "v0.6.0", "linux", []byte("bfc")
		if r.GOARCH == "" {
			r.GOARCH = "amd64"
		}
		srv := updatetest.New(t, "v0.6.0", r)
		dir := t.TempDir()
		_, err := update.DownloadDesktop(context.Background(), srv.URL, "v0.6.0", "linux", r.GOARCH, dir)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want %q", name, err, tc.want)
		}
		if entries, _ := os.ReadDir(dir); len(entries) != 0 {
			t.Errorf("%s: dir holds %v", name, entries)
		}
	}
}

// bfc-4z9e: a release without a Desktop download for the platform is
// ErrNoDesktopDownload; every other failure is not.
func TestDownloadDesktopWithoutADownload(t *testing.T) {
	t.Parallel()
	const archive = "bfc-desktop_0.6.0_linux_amd64.tar.gz"
	app := []byte("app")
	for name, tc := range map[string]struct {
		release    updatetest.Release
		noDownload bool
	}{
		"no checksums-desktop.txt":      {updatetest.Release{}, true},
		"no line for the platform":      {updatetest.Release{Desktop: app, NoDesktopLine: true}, true},
		"listed archive missing":        {updatetest.Release{Desktop: app, NoDesktopArchive: true}, false},
		"checksum mismatch":             {updatetest.Release{Desktop: app, DesktopBadChecksum: true}, false},
		"failing checksums-desktop.txt": {updatetest.Release{Desktop: app, Failing: []string{update.DesktopChecksums}}, false},
		"failing archive":               {updatetest.Release{Desktop: app, Failing: []string{archive}}, false},
	} {
		r := tc.release
		r.Tag, r.GOOS, r.GOARCH, r.Binary = "v0.6.0", "linux", "amd64", []byte("bfc")
		srv := updatetest.New(t, "v0.6.0", r)
		dir := t.TempDir()
		_, err := update.DownloadDesktop(context.Background(), srv.URL, "v0.6.0", "linux", "amd64", dir)
		if err == nil || errors.Is(err, update.ErrNoDesktopDownload) != tc.noDownload {
			t.Errorf("%s: %v, want ErrNoDesktopDownload %v", name, err, tc.noDownload)
		}
		if entries, _ := os.ReadDir(dir); len(entries) != 0 {
			t.Errorf("%s: dir holds %v", name, entries)
		}
	}
}

func TestDesktopInstalled(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for _, goos := range []string{"windows", "darwin", "linux"} {
		if update.DesktopInstalled(dir, goos) {
			t.Errorf("%s: installed in an empty directory", goos)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "bfc-desktop.exe"), []byte("app"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "bfc-desktop.app", "Contents"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "bfc-desktop"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !update.DesktopInstalled(dir, "windows") || !update.DesktopInstalled(dir, "darwin") {
		t.Error("the app is not found")
	}
	if update.DesktopInstalled(dir, "linux") {
		t.Error("a directory bfc-desktop counts as the Linux app")
	}
}
