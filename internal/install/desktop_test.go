package install_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// assertNamesTheDownloadPage checks the note that the scripts give with the
// Desktop option: where the Desktop app of the installed release is.
func assertNamesTheDownloadPage(t *testing.T, out, url string) {
	t.Helper()
	for _, w := range []string{"Windows x64 and Linux x64", url + "/releases/tag/v0.2.0"} {
		if !strings.Contains(out, w) {
			t.Errorf("output lacks %q:\n%s", w, out)
		}
	}
}

// assertOnlyBfc checks that dir holds only bfc and that nothing of the
// Desktop app was asked for.
func assertOnlyBfc(t *testing.T, dir string, requests []string) {
	t.Helper()
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("%s holds %v, want only bfc", dir, entries)
	}
	for _, p := range requests {
		if strings.Contains(p, "desktop") || strings.Contains(p, "BeforeCode-") {
			t.Errorf("requested %s", p)
		}
	}
}

// bfc-efwv: --desktop and BFC_DESKTOP=1 install bfc as before and name the
// download page of the Desktop app, also on a platform without a download.
func TestShDesktopNamesTheDownloadPage(t *testing.T) {
	t.Parallel()
	goos, goarch := shTarget()
	other, otherArch := "aarch64", "arm64"
	if goos == "darwin" {
		other, otherArch = "x86_64", "amd64"
	}
	for name, tc := range map[string]struct {
		args               []string
		env, uname, goarch string
	}{
		"--desktop":        {args: []string{"--desktop"}, goarch: goarch},
		"BFC_DESKTOP=1":    {env: "1", goarch: goarch},
		"another platform": {args: []string{"--desktop"}, uname: other, goarch: otherArch},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			srv := fakeRelease(t, "v0.2.0", release{Tag: "v0.2.0", GOOS: goos, GOARCH: tc.goarch})
			r := newShRun(t, srv)
			r.uname = tc.uname
			r.env["BFC_DESKTOP"] = tc.env
			dir := r.installDir()
			res := r.run(tc.args...)
			if res.code != 0 {
				t.Fatalf("install.sh: exit %d\n%s", res.code, res.out)
			}
			assertInstalled(t, filepath.Join(dir, "bfc"), fakeBinary(t, goos, "v0.2.0"))
			assertNamesTheDownloadPage(t, res.out, srv.URL)
			assertOnlyBfc(t, dir, srv.Requests())
		})
	}
}

// bfc-efwv: without the option nothing is said about the Desktop app.
func TestShWithoutTheDesktopOption(t *testing.T) {
	t.Parallel()
	srv := fakeRelease(t, "v0.2.0", shRelease(release{Tag: "v0.2.0"}))
	r := newShRun(t, srv)
	r.env["BFC_DESKTOP"] = ""
	dir := r.installDir()
	res := r.run()
	if res.code != 0 {
		t.Fatalf("install.sh: exit %d\n%s", res.code, res.out)
	}
	if strings.Contains(res.out, "Desktop app") {
		t.Errorf("output names the Desktop app:\n%s", res.out)
	}
	assertOnlyBfc(t, dir, srv.Requests())
}

// bfc-efwv: install.ps1 with BFC_DESKTOP=1 installs bfc.exe as before and
// names the download page; without it says nothing about the app.
func TestPsDesktopNamesTheDownloadPage(t *testing.T) {
	t.Parallel()
	for _, shell := range powerShells(t) {
		t.Run(shell, func(t *testing.T) {
			t.Parallel()
			srv := fakeRelease(t, "v0.2.0", winRelease("v0.2.0"))
			r := newPsRun(t, shell, srv)
			r.env["BFC_DESKTOP"] = ""
			dir := r.installDir()
			res := r.run()
			if res.code != 0 {
				t.Fatalf("install.ps1: exit %d\n%s", res.code, res.out)
			}
			if strings.Contains(res.out, "Desktop app") {
				t.Errorf("output names the Desktop app:\n%s", res.out)
			}
			r.env["BFC_DESKTOP"] = "1"
			res = r.run()
			if res.code != 0 {
				t.Fatalf("install.ps1 BFC_DESKTOP=1: exit %d\n%s", res.code, res.out)
			}
			assertInstalled(t, filepath.Join(dir, "bfc.exe"), fakeBinary(t, "windows", "v0.2.0"))
			assertNamesTheDownloadPage(t, res.out, srv.URL)
			assertOnlyBfc(t, dir, srv.Requests())
		})
	}
}
