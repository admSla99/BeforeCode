package bfccli

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// writeExe writes an executable file at path, creating its directory.
func writeExe(t *testing.T, path string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("bfc"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// onPath is a lookPath that finds bfc at path, or nothing when path is "".
func onPath(path string) func(string) (string, error) {
	return func(name string) (string, error) {
		if name != "bfc" {
			return "", errors.New("looked up " + name)
		}
		if path == "" {
			return "", errors.New("executable file not found in $PATH")
		}
		return path, nil
	}
}

// AC-1: the bfc next to the executable wins over the one on PATH.
func TestFindNextToTheExecutable(t *testing.T) {
	t.Parallel()
	for _, goos := range []string{"windows", "linux", "darwin"} {
		dir := t.TempDir()
		name := "bfc"
		exe := "bfc-desktop"
		if goos == "windows" {
			name, exe = "bfc.exe", "bfc-desktop.exe"
		}
		want := writeExe(t, filepath.Join(dir, name))
		got, err := find(filepath.Join(dir, exe), goos, onPath("/usr/local/bin/bfc"))
		if err != nil || got != want {
			t.Errorf("%s: %q, %v; want %q", goos, got, err, want)
		}
	}
}

// AC-1: on macOS the bfc beside bfc-desktop.app is found.
func TestFindBesideTheAppBundle(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	want := writeExe(t, filepath.Join(dir, "bfc"))
	exe := writeExe(t, filepath.Join(dir, "bfc-desktop.app", "Contents", "MacOS", "bfc-desktop"))
	got, err := find(exe, "darwin", onPath("/opt/homebrew/bin/bfc"))
	if err != nil || got != want {
		t.Errorf("%q, %v; want %q", got, err, want)
	}
	// Outside macOS the bundle is not a place to look.
	if got, err := find(exe, "linux", onPath("/usr/bin/bfc")); err != nil || got != "/usr/bin/bfc" {
		t.Errorf("linux: %q, %v", got, err)
	}
}

// AC-1: a bfc inside the bundle's MacOS directory comes before the one
// beside the bundle.
func TestFindPrefersTheExecutablesDirectory(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeExe(t, filepath.Join(dir, "bfc"))
	macos := filepath.Join(dir, "bfc-desktop.app", "Contents", "MacOS")
	want := writeExe(t, filepath.Join(macos, "bfc"))
	got, err := find(filepath.Join(macos, "bfc-desktop"), "darwin", onPath(""))
	if err != nil || got != want {
		t.Errorf("%q, %v; want %q", got, err, want)
	}
}

// AC-2: with no bfc next to the executable, the one on PATH.
func TestFindOnPath(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	got, err := find(filepath.Join(dir, "bfc-desktop"), "linux", onPath("/usr/local/bin/bfc"))
	if err != nil || got != "/usr/local/bin/bfc" {
		t.Errorf("%q, %v", got, err)
	}
}

// AC-2: with neither, ErrNotFound names the places it looked.
func TestFindNowhere(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "bfc-desktop.app", "Contents", "MacOS", "bfc-desktop")
	_, err := find(exe, "darwin", onPath(""))
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("error %v", err)
	}
	for _, place := range []string{filepath.Dir(exe), dir, "PATH"} {
		if !strings.Contains(err.Error(), place) {
			t.Errorf("%q does not name %q", err, place)
		}
	}
}

// AC-3: a directory named bfc next to the executable is skipped.
func TestFindSkipsADirectory(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "bfc"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := find(filepath.Join(dir, "bfc-desktop"), "linux", onPath("/usr/bin/bfc"))
	if err != nil || got != "/usr/bin/bfc" {
		t.Errorf("%q, %v", got, err)
	}
}

// AC-3: outside Windows, a bfc without the executable bit is skipped.
func TestFindSkipsANonExecutableFile(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("Windows files have no executable bit")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bfc"), []byte("bfc"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := find(filepath.Join(dir, "bfc-desktop"), runtime.GOOS, onPath("/usr/bin/bfc"))
	if err != nil || got != "/usr/bin/bfc" {
		t.Errorf("%q, %v", got, err)
	}
}

// AC-2: Run on a Runner New could not fill reports where it looked.
func TestRunReportsWhereNewLooked(t *testing.T) {
	t.Parallel()
	_, nf := find(filepath.Join(t.TempDir(), "bfc-desktop"), "linux", onPath(""))
	r := &Runner{NotFound: nf}
	if _, err := r.Run(t.Context(), ".", "version"); !errors.Is(err, ErrNotFound) || err.Error() != nf.Error() {
		t.Errorf("Run: %v", err)
	}
	if _, err := r.Stream(t.Context(), ".", func(string) {}, "version"); err == nil || err.Error() != nf.Error() {
		t.Errorf("Stream: %v", err)
	}
}
