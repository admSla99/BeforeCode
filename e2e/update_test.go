package e2e

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/admSla99/BeforeCode/internal/update/updatetest"
)

// This file proves plan bfc-4a0h AC-3 and AC-7 with real binaries: a bfc
// built as release v0.1.0 updates itself in place to a v0.2.0 served by a
// local fake release server, and a wrong checksum leaves it untouched.

var releaseBuilds struct {
	once     sync.Once
	dir, err string
}

// releaseBinary returns a bfc built with -X main.version=version, built
// once per test run.
func releaseBinary(t *testing.T, version string) string {
	t.Helper()
	releaseBuilds.once.Do(func() {
		// Next to bfcBin, in the directory TestMain removes.
		dir := filepath.Join(filepath.Dir(bfcBin), "releases")
		releaseBuilds.dir = dir
		for _, v := range []string{"v0.1.0", "v0.2.0"} {
			out, err := exec.Command("go", "build", "-o", filepath.Join(dir, v, exeName()), "-ldflags", "-X main.version="+v, "github.com/admSla99/BeforeCode/cmd/bfc").CombinedOutput()
			if err != nil {
				releaseBuilds.err = "go build " + v + ": " + err.Error() + "\n" + string(out)
				return
			}
		}
	})
	if releaseBuilds.err != "" {
		t.Fatal(releaseBuilds.err)
	}
	return filepath.Join(releaseBuilds.dir, version, exeName())
}

func exeName() string {
	if runtime.GOOS == "windows" {
		return "bfc.exe"
	}
	return "bfc"
}

// installRelease copies the release build of version into a new directory,
// as an installed bfc.
func installRelease(t *testing.T, version string) string {
	t.Helper()
	data, err := os.ReadFile(releaseBinary(t, version))
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(t.TempDir(), exeName())
	if err := os.WriteFile(exe, data, 0o755); err != nil { //nolint:gosec // a binary must be executable
		t.Fatal(err)
	}
	return exe
}

func runBin(t *testing.T, exe string, env []string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(exe, args...)
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), env...)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	return out.String(), err
}

func wantVersion(t *testing.T, exe, want string) {
	t.Helper()
	out, err := runBin(t, exe, nil, "--version")
	if err != nil {
		t.Fatalf("bfc --version: %v\n%s", err, out)
	}
	if out != "bfc "+want+"\n" {
		t.Errorf("bfc --version printed %q, want bfc %s", out, want)
	}
}

func newRelease(t *testing.T, badChecksum bool) []string {
	t.Helper()
	bin, err := os.ReadFile(releaseBinary(t, "v0.2.0"))
	if err != nil {
		t.Fatal(err)
	}
	srv := updatetest.New(t, "v0.2.0", updatetest.Release{Tag: "v0.2.0", Binary: bin, BadChecksum: badChecksum})
	return []string{"BFC_RELEASES_URL=" + srv.URL}
}

// AC-3: bfc update replaces the running binary on Linux, macOS and
// Windows.
func TestUpdateReplacesRunningBinary(t *testing.T) {
	t.Parallel()
	env := newRelease(t, false)
	exe := installRelease(t, "v0.1.0")
	wantVersion(t, exe, "v0.1.0")

	out, err := runBin(t, exe, env, "update")
	if err != nil {
		t.Fatalf("bfc update: %v\n%s", err, out)
	}
	if !strings.Contains(out, "updated bfc v0.1.0 -> v0.2.0") {
		t.Errorf("bfc update printed:\n%s", out)
	}
	wantVersion(t, exe, "v0.2.0")

	// A second update finds the latest installed and removes a leftover
	// .old of the first one.
	out, err = runBin(t, exe, env, "update")
	if err != nil || !strings.Contains(out, "bfc v0.2.0 is already installed") {
		t.Errorf("second bfc update: %v\n%s", err, out)
	}
}

// AC-7: a checksum mismatch leaves v0.1.0 in place.
func TestUpdateChecksumMismatchKeepsBinary(t *testing.T) {
	t.Parallel()
	env := newRelease(t, true)
	exe := installRelease(t, "v0.1.0")

	out, err := runBin(t, exe, env, "update")
	if err == nil {
		t.Fatalf("bfc update with a wrong checksum succeeded:\n%s", out)
	}
	if !strings.Contains(out, "checksum mismatch") {
		t.Errorf("bfc update does not say why:\n%s", out)
	}
	wantVersion(t, exe, "v0.1.0")
	entries, err := os.ReadDir(filepath.Dir(exe))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("files next to the binary: %v", entries)
	}
}
