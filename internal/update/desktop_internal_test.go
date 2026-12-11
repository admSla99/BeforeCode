package update

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// newApp writes an app named name into a new directory: a file, or for a
// .app a bundle with content as its executable.
func newApp(t *testing.T, name, content string) string {
	t.Helper()
	app := filepath.Join(t.TempDir(), name)
	file := app
	if strings.HasSuffix(name, ".app") {
		file = filepath.Join(app, "Contents", "MacOS", "bfc-desktop")
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	writeBinary(t, file, content, 0o755)
	return app
}

// appContent reads the executable of the app named name in dir.
func appContent(t *testing.T, dir, name string) string {
	t.Helper()
	file := filepath.Join(dir, name)
	if strings.HasSuffix(name, ".app") {
		file = filepath.Join(file, "Contents", "MacOS", "bfc-desktop")
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// AC-11: the first install puts the app into dir.
func TestInstallDesktopInstalls(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"bfc-desktop.exe", "bfc-desktop.app", "bfc-desktop"} {
		dir := t.TempDir()
		writeBinary(t, filepath.Join(dir, "bfc"), "bfc", 0o755)
		if err := InstallDesktop(dir, newApp(t, name, "new app")); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := appContent(t, dir, name); got != "new app" {
			t.Errorf("%s: %q", name, got)
		}
		wantOnly(t, dir, "bfc", name)
	}
}

// AC-17: an installed app, a running .exe on Windows too, is moved aside
// to .old and the new one renamed into place; also for a .app directory.
func TestInstallDesktopMovesTheOldAppAside(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"bfc-desktop.exe", "bfc-desktop.app"} {
		dir := t.TempDir()
		target := filepath.Join(dir, name)
		if err := copyTree(newApp(t, name, "old app"), target); err != nil {
			t.Fatal(err)
		}
		writeBinary(t, target+".old", "leftover", 0o755)
		var renames [][2]string
		rename := func(from, to string) error {
			renames = append(renames, [2]string{from, to})
			return os.Rename(from, to)
		}
		if err := installDesktop(dir, newApp(t, name, "new app"), rename); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := appContent(t, dir, name); got != "new app" {
			t.Errorf("%s: %q", name, got)
		}
		if len(renames) != 2 || renames[0] != [2]string{target, target + ".old"} || renames[1][1] != target {
			t.Errorf("%s: renames %q", name, renames)
		}
		wantOnly(t, dir, name)
	}
}

// AC-17: when renaming the new app into place fails, the old one is put
// back, also for a .app directory.
func TestInstallDesktopRestoresTheOldApp(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"bfc-desktop.exe", "bfc-desktop.app"} {
		dir := t.TempDir()
		target := filepath.Join(dir, name)
		if err := copyTree(newApp(t, name, "old app"), target); err != nil {
			t.Fatal(err)
		}
		failing := func(from, to string) error {
			if to == target && from != target+".old" {
				return errors.New("rename refused")
			}
			return os.Rename(from, to)
		}
		if err := installDesktop(dir, newApp(t, name, "new app"), failing); err == nil {
			t.Fatalf("%s: installed although the rename failed", name)
		}
		if got := appContent(t, dir, name); got != "old app" {
			t.Errorf("%s: %q", name, got)
		}
		wantOnly(t, dir, name)
	}
}

// AC-18: on macOS the quarantine attribute is removed from the whole app;
// elsewhere nothing runs.
func TestUnquarantine(t *testing.T) {
	t.Parallel()
	var ran [][]string
	run := func(name string, args ...string) ([]byte, error) {
		ran = append(ran, append([]string{name}, args...))
		return nil, nil
	}
	if err := unquarantine("linux", "/opt/bfc/bfc-desktop", run); err != nil || len(ran) != 0 {
		t.Errorf("linux: %v, ran %q", err, ran)
	}
	if err := unquarantine("darwin", "/usr/local/bin/bfc-desktop.app", run); err != nil {
		t.Fatal(err)
	}
	if want := []string{"xattr", "-dr", "com.apple.quarantine", "/usr/local/bin/bfc-desktop.app"}; len(ran) != 1 || !slices.Equal(ran[0], want) {
		t.Errorf("ran %q, want %q", ran, want)
	}
	failing := func(string, ...string) ([]byte, error) {
		return []byte("Operation not permitted"), errors.New("exit status 1")
	}
	if err := unquarantine("darwin", "/a/bfc-desktop.app", failing); err == nil || !strings.Contains(err.Error(), "Operation not permitted") {
		t.Errorf("failing: %v", err)
	}
}

// AC-18: the libraries ldconfig -p does not list are missing.
func TestMissingLibs(t *testing.T) {
	t.Parallel()
	both := "1234 libs found in cache `/etc/ld.so.cache'\n" +
		"\tlibwebkitgtk-6.0.so.4 (libc6,x86-64) => /lib/x86_64-linux-gnu/libwebkitgtk-6.0.so.4\n" +
		"\tlibgtk-4.so.1 (libc6,x86-64) => /lib/x86_64-linux-gnu/libgtk-4.so.1\n"
	if got := missingLibs(both); len(got) != 0 {
		t.Errorf("both: missing %q", got)
	}
	gtk3 := "\tlibgtk-3.so.0 (libc6,x86-64) => /lib/x86_64-linux-gnu/libgtk-3.so.0\n"
	if got := missingLibs(gtk3); !slices.Equal(got, LinuxLibs) {
		t.Errorf("none: missing %q", got)
	}
	if MissingLinuxLibs("darwin") != nil {
		t.Error("libraries missing on macOS")
	}
}
