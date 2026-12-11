package install_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/update"
)

// desktopRelease is a release for the platform install.sh detects, with a
// Desktop archive whose app holds "app <tag>".
func desktopRelease(tag string) release {
	return shRelease(release{Tag: tag, Desktop: []byte("app " + tag)})
}

// installedApp reads the Desktop app's executable installed in dir.
func installedApp(t *testing.T, dir, goos string) string {
	t.Helper()
	p := filepath.Join(dir, update.DesktopApp(goos))
	if goos == "darwin" {
		p = filepath.Join(p, "Contents", "MacOS", "bfc-desktop")
	}
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("installed app: %v", err)
	}
	return string(data)
}

// shDesktopSupported reports whether install.sh's platform has a Desktop
// download.
func shDesktopSupported(t *testing.T) {
	t.Helper()
	goos, goarch := shTarget()
	if _, err := update.DesktopAsset("v0.2.0", goos, goarch); err != nil {
		t.Skipf("no Desktop download for %s/%s", goos, goarch)
	}
}

// AC-15: --desktop and BFC_DESKTOP=1 install bfc and the Desktop app into
// the same directory, checked against checksums-desktop.txt.
func TestShInstallsTheDesktopApp(t *testing.T) {
	t.Parallel()
	shDesktopSupported(t)
	goos, _ := shTarget()
	for name, flag := range map[string]bool{"--desktop": true, "BFC_DESKTOP=1": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			srv := fakeRelease(t, "v0.2.0", desktopRelease("v0.2.0"))
			r := newShRun(t, srv)
			dir := r.installDir()
			var args []string
			if flag {
				args = []string{"--desktop"}
			} else {
				r.env["BFC_DESKTOP"] = "1"
			}
			res := r.run(args...)
			if res.code != 0 {
				t.Fatalf("install.sh: exit %d\n%s", res.code, res.out)
			}
			assertInstalled(t, filepath.Join(dir, "bfc"), fakeBinary(t, goos, "v0.2.0"))
			if got := installedApp(t, dir, goos); got != "app v0.2.0" {
				t.Errorf("app holds %q", got)
			}
			// Again, over the installed app.
			if res := r.run(args...); res.code != 0 {
				t.Fatalf("second install.sh: exit %d\n%s", res.code, res.out)
			}
			entries, _ := os.ReadDir(dir)
			if len(entries) != 2 {
				t.Errorf("%s holds %v, want bfc and the app", dir, entries)
			}
			assertOnlyReleaseRequests(t, srv)
		})
	}
}

// AC-15: a wrong checksum installs no Desktop app and exits non-zero.
func TestShRefusesABadDesktopChecksum(t *testing.T) {
	t.Parallel()
	shDesktopSupported(t)
	rel := desktopRelease("v0.2.0")
	rel.DesktopBadChecksum = true
	srv := fakeRelease(t, "v0.2.0", rel)
	r := newShRun(t, srv)
	dir := r.installDir()
	res := r.run("--desktop")
	if res.code == 0 || !strings.Contains(res.out, "checksum mismatch") {
		t.Fatalf("install.sh: exit %d\n%s", res.code, res.out)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 || entries[0].Name() != "bfc" {
		t.Errorf("%s holds %v, want only bfc", dir, entries)
	}
}

// AC-15: without the option nothing of the Desktop app is downloaded.
func TestShWithoutTheDesktopOption(t *testing.T) {
	t.Parallel()
	srv := fakeRelease(t, "v0.2.0", desktopRelease("v0.2.0"))
	r := newShRun(t, srv)
	dir := r.installDir()
	if res := r.run(); res.code != 0 {
		t.Fatalf("install.sh: exit %d\n%s", res.code, res.out)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("%s holds %v, want only bfc", dir, entries)
	}
	for _, p := range srv.Requests() {
		if strings.Contains(p, "desktop") {
			t.Errorf("requested %s", p)
		}
	}
}

// On a platform without a Desktop download, bfc is installed and the
// script fails naming the supported platforms.
func TestShDesktopOnAnUnsupportedPlatform(t *testing.T) {
	t.Parallel()
	goos, _ := shTarget()
	machine, goarch := "aarch64", "arm64"
	if goos == "darwin" {
		machine, goarch = "x86_64", "amd64"
	}
	srv := fakeRelease(t, "v0.2.0", release{Tag: "v0.2.0", GOOS: goos, GOARCH: goarch})
	r := newShRun(t, srv)
	r.uname = machine
	dir := r.installDir()
	res := r.run("--desktop")
	if res.code == 0 || !strings.Contains(res.out, "windows/amd64, darwin/arm64 and linux/amd64") || !strings.Contains(res.out, "desktop/") {
		t.Fatalf("install.sh: exit %d\n%s", res.code, res.out)
	}
	assertInstalled(t, filepath.Join(dir, "bfc"), fakeBinary(t, goos, "v0.2.0"))
}

// AC-16: install.ps1 with BFC_DESKTOP=1 installs bfc.exe and
// bfc-desktop.exe into the same directory; without it only bfc.exe.
func TestPsInstallsTheDesktopApp(t *testing.T) {
	t.Parallel()
	for _, shell := range powerShells(t) {
		t.Run(shell, func(t *testing.T) {
			t.Parallel()
			rel := winRelease("v0.2.0")
			rel.Desktop = []byte("app v0.2.0")
			srv := fakeRelease(t, "v0.2.0", rel)
			r := newPsRun(t, shell, srv)
			dir := r.installDir()
			if res := r.run(); res.code != 0 {
				t.Fatalf("install.ps1: exit %d\n%s", res.code, res.out)
			}
			if entries, _ := os.ReadDir(dir); len(entries) != 1 {
				t.Errorf("without BFC_DESKTOP %s holds %v", dir, entries)
			}
			r.env["BFC_DESKTOP"] = "1"
			res := r.run()
			if res.code != 0 {
				t.Fatalf("install.ps1 BFC_DESKTOP=1: exit %d\n%s", res.code, res.out)
			}
			assertInstalled(t, filepath.Join(dir, "bfc.exe"), fakeBinary(t, "windows", "v0.2.0"))
			if got := installedApp(t, dir, "windows"); got != "app v0.2.0" {
				t.Errorf("app holds %q", got)
			}
		})
	}
}

// install.ps1 with a wrong Desktop checksum installs no app and fails.
func TestPsRefusesABadDesktopChecksum(t *testing.T) {
	t.Parallel()
	for _, shell := range powerShells(t) {
		t.Run(shell, func(t *testing.T) {
			t.Parallel()
			rel := winRelease("v0.2.0")
			rel.Desktop = []byte("app v0.2.0")
			rel.DesktopBadChecksum = true
			srv := fakeRelease(t, "v0.2.0", rel)
			r := newPsRun(t, shell, srv)
			r.env["BFC_DESKTOP"] = "1"
			dir := r.installDir()
			res := r.run()
			if res.code == 0 || !strings.Contains(res.out, "checksum mismatch") {
				t.Fatalf("install.ps1: exit %d\n%s", res.code, res.out)
			}
			if _, err := os.Stat(filepath.Join(dir, "bfc-desktop.exe")); err == nil {
				t.Error("bfc-desktop.exe was installed")
			}
		})
	}
}

// AC-18: on Linux without GTK 4 and WebKitGTK 6.0, install.sh prints the
// command that installs them and still installs the app.
func TestShNamesMissingLinuxLibraries(t *testing.T) {
	t.Parallel()
	if goos, _ := shTarget(); goos != "linux" {
		t.Skip("the library check is for Linux")
	}
	srv := fakeRelease(t, "v0.2.0", release{Tag: "v0.2.0", GOOS: "linux", GOARCH: "amd64", Desktop: []byte("app v0.2.0")})
	for name, ldconfig := range map[string]string{
		"missing": "\tlibgtk-3.so.0 (libc6,x86-64) => /lib/libgtk-3.so.0\n",
		"present": "\tlibgtk-4.so.1 (libc6,x86-64) => /lib/libgtk-4.so.1\n\tlibwebkitgtk-6.0.so.4 (libc6,x86-64) => /lib/libwebkitgtk-6.0.so.4\n",
	} {
		r := newShRun(t, srv)
		r.uname = "x86_64"
		r.fakes = map[string]string{"ldconfig": "#!/bin/sh\nprintf '" + strings.ReplaceAll(ldconfig, "\t", "\\t") + "'\n"}
		dir := r.installDir()
		res := r.run("--desktop")
		if res.code != 0 {
			t.Fatalf("%s: install.sh: exit %d\n%s", name, res.code, res.out)
		}
		if got := installedApp(t, dir, "linux"); got != "app v0.2.0" {
			t.Errorf("%s: app holds %q", name, got)
		}
		hint := strings.Contains(res.out, "sudo apt install libgtk-4-1 libwebkitgtk-6.0-4")
		if hint != (name == "missing") {
			t.Errorf("%s: install hint %v:\n%s", name, hint, res.out)
		}
	}
}
