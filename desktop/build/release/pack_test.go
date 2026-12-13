// Package release holds the tests of pack.sh, the script that writes the
// Desktop downloads of a release.
package release

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// buildFake builds testdata/fakebfc, printing "bfc <tag>", into dir.
func buildFake(t *testing.T, tag, dir string) string {
	t.Helper()
	out := filepath.Join(dir, "fakebfc")
	if runtime.GOOS == "windows" {
		out += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", out, "-ldflags", "-X main.version="+tag, "./testdata/fakebfc")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, b)
	}
	return out
}

// fakeDist writes dist/bfc_<version>_<goos>_<arch> with bfc, LICENSE and
// README.md, and returns the bytes of its bfc.
func fakeDist(t *testing.T, dist, goos, bfcBinary string) []byte {
	t.Helper()
	bin, err := os.ReadFile(bfcBinary)
	if err != nil {
		t.Fatal(err)
	}
	files := []struct {
		name string
		data []byte
		mode int64
	}{{"bfc", bin, 0o755}, {"LICENSE", []byte("Apache-2.0\n"), 0o644}, {"README.md", []byte("# BeforeCode\n"), 0o644}}
	if err := os.MkdirAll(dist, 0o755); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	var name string
	switch goos {
	case "windows":
		files[0].name = "bfc.exe"
		name = "bfc_9.9.9_windows_amd64.zip"
		zw := zip.NewWriter(&buf)
		for _, f := range files {
			w, err := zw.Create(f.name)
			if err != nil {
				t.Fatal(err)
			}
			_, _ = w.Write(f.data)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
	default:
		arch := map[string]string{"linux": "amd64", "darwin": "arm64"}[goos]
		name = "bfc_9.9.9_" + goos + "_" + arch + ".tar.gz"
		gz := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gz)
		for _, f := range files {
			if err := tw.WriteHeader(&tar.Header{Name: f.name, Mode: f.mode, Size: int64(len(f.data))}); err != nil {
				t.Fatal(err)
			}
			_, _ = tw.Write(f.data)
		}
		if err := tw.Close(); err != nil {
			t.Fatal(err)
		}
		if err := gz.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dist, name), buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return bin
}

// fakeApp writes the built app for goos into dir.
func fakeApp(t *testing.T, dir, goos string) string {
	t.Helper()
	var app, file string
	switch goos {
	case "windows":
		app = filepath.Join(dir, "bfc-desktop.exe")
		file = app
	case "darwin":
		app = filepath.Join(dir, "bfc-desktop.app")
		file = filepath.Join(app, "Contents", "MacOS", "bfc-desktop")
	default:
		app = filepath.Join(dir, "bfc-desktop")
		file = app
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("app"), 0o755); err != nil {
		t.Fatal(err)
	}
	return app
}

// pack runs pack.sh with args.
func pack(t *testing.T, args ...string) (string, error) {
	t.Helper()
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh on PATH")
	}
	out, err := exec.Command(sh, append([]string{"pack.sh"}, args...)...).CombinedOutput()
	return string(out), err
}

// entries lists an archive's files (directories left out) with their bytes.
func entries(t *testing.T, path string) map[string][]byte {
	t.Helper()
	got := map[string][]byte{}
	if strings.HasSuffix(path, ".zip") {
		zr, err := zip.OpenReader(path)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = zr.Close() }()
		for _, f := range zr.File {
			if f.FileInfo().IsDir() {
				continue
			}
			rc, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			b, _ := io.ReadAll(rc)
			_ = rc.Close()
			got[strings.TrimPrefix(f.Name, "./")] = b
		}
		return got
	}
	fh, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = fh.Close() }()
	gz, err := gzip.NewReader(fh)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if h.Typeflag == tar.TypeDir {
			continue
		}
		b, _ := io.ReadAll(tr)
		got[strings.TrimPrefix(h.Name, "./")] = b
	}
	return got
}

// targets are the Desktop platforms. The bundled bfc is a host binary,
// which sh runs under the name each platform gives it.
func targets() []string {
	return []string{"linux", "darwin", "windows"}
}

// AC-4, AC-6: the Desktop archive holds the app, the bfc of the GoReleaser
// archive (same SHA-256), LICENSE and README.md at its top level.
func TestPackBundlesBfc(t *testing.T) {
	t.Parallel()
	bin := buildFake(t, "v9.9.9", t.TempDir())
	for _, goos := range targets() {
		t.Run(goos, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			dist := filepath.Join(dir, "dist")
			wantBfc := fakeDist(t, dist, goos, bin)
			app := fakeApp(t, filepath.Join(dir, "build"), goos)
			out, err := pack(t, "v9.9.9", goos, app, dist)
			if err != nil {
				t.Fatalf("pack.sh: %v\n%s", err, out)
			}
			want := map[string]struct{ archive, bfc, app string }{
				"linux":   {"bfc-desktop_9.9.9_linux_amd64.tar.gz", "bfc", "bfc-desktop"},
				"darwin":  {"bfc-desktop_9.9.9_darwin_arm64.zip", "bfc", "bfc-desktop.app/Contents/MacOS/bfc-desktop"},
				"windows": {"bfc-desktop_9.9.9_windows_amd64.zip", "bfc.exe", "bfc-desktop.exe"},
			}[goos]
			name, bfc, appName := want.archive, want.bfc, want.app
			got := entries(t, filepath.Join(dist, name))
			names := make([]string, 0, len(got))
			for n := range got {
				names = append(names, n)
			}
			slices.Sort(names)
			wantNames := []string{appName, bfc, "LICENSE", "README.md"}
			slices.Sort(wantNames)
			if !slices.Equal(names, wantNames) {
				t.Fatalf("archive holds %q, want %q", names, wantNames)
			}
			if sha256.Sum256(got[bfc]) != sha256.Sum256(wantBfc) {
				t.Error("the bundled bfc is not the one from the GoReleaser archive")
			}
			if string(got[appName]) != "app" {
				t.Errorf("app is %q", got[appName])
			}
		})
	}
}

// AC-4: a bfc that prints another version fails the script, and no
// Desktop archive is written.
func TestPackRefusesAnotherVersion(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	goos := targets()[0]
	dist := filepath.Join(dir, "dist")
	fakeDist(t, dist, goos, buildFake(t, "v1.0.0", t.TempDir()))
	app := fakeApp(t, filepath.Join(dir, "build"), goos)
	outDir := filepath.Join(dir, "out")
	out, err := pack(t, "v9.9.9", goos, app, dist, outDir)
	if err == nil || !strings.Contains(out, "bfc v1.0.0") {
		t.Errorf("pack.sh: %v\n%s", err, out)
	}
	if files, _ := os.ReadDir(outDir); len(files) != 0 {
		t.Errorf("wrote %v", files)
	}
}

// A platform without a Desktop download is refused.
func TestPackRefusesAnotherPlatform(t *testing.T) {
	t.Parallel()
	out, err := pack(t, "v9.9.9", "freebsd", "app", t.TempDir())
	if err == nil || !strings.Contains(out, "windows_amd64, darwin_arm64 and linux_amd64") {
		t.Errorf("pack.sh: %v\n%s", err, out)
	}
}
