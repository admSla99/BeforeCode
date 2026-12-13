package doctor

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// fakeBfc builds testdata/fakebfc printing "bfc <version>" into a new
// directory and returns its path.
func fakeBfc(t *testing.T, version string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "bfc")
	if runtime.GOOS == "windows" {
		out += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", out, "-ldflags", "-X main.version="+version, "./testdata/fakebfc")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, b)
	}
	return out
}

// record writes desktop.json under a new config directory with paths.
func record(t *testing.T, paths ...string) string {
	t.Helper()
	dir := t.TempDir()
	file := DesktopFile(dir)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(map[string][]string{"bfc": paths})
	if err := os.WriteFile(file, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func recorded(t *testing.T, configDir string) []string {
	t.Helper()
	data, err := os.ReadFile(DesktopFile(configDir))
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Bfc []string `json:"bfc"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	return f.Bfc
}

// AC-14: no file, or no entries, skips the check.
func TestDesktopCheckSkips(t *testing.T) {
	t.Parallel()
	for name, self := range map[string]Self{
		"no config dir": {Version: "v0.6.0"},
		"no file":       {Version: "v0.6.0", ConfigDir: t.TempDir()},
		"no entries":    {Version: "v0.6.0", ConfigDir: record(t)},
	} {
		if r := checkDesktop(context.Background(), self); r.Status != Skip {
			t.Errorf("%s: %+v", name, r)
		}
	}
}

// AC-14: a recorded bfc at the running version passes.
func TestDesktopCheckPasses(t *testing.T) {
	t.Parallel()
	bfc := fakeBfc(t, "v0.6.0")
	r := checkDesktop(context.Background(), Self{Version: "v0.6.0", ConfigDir: record(t, bfc)})
	if r.Status != Pass || !strings.Contains(r.Detail, bfc) {
		t.Errorf("%+v", r)
	}
}

// AC-14: a recorded bfc at another version warns with both paths and
// versions and the update command for that bfc.
func TestDesktopCheckWarns(t *testing.T) {
	t.Parallel()
	other := fakeBfc(t, "v0.5.0")
	self := filepath.Join(t.TempDir(), "bfc")
	r := checkDesktop(context.Background(), Self{Version: "v0.6.0", Path: self, ConfigDir: record(t, other)})
	if r.Status != Warn || len(r.Items) != 1 {
		t.Fatalf("%+v", r)
	}
	for _, w := range []string{other + " v0.5.0", "this bfc is v0.6.0", `"` + other + `" update`} {
		if !strings.Contains(r.Items[0], w) {
			t.Errorf("%q lacks %q", r.Items[0], w)
		}
	}
	// Next to the running bfc, the fix is bfc update.
	r = checkDesktop(context.Background(), Self{Version: "v0.6.0", Path: filepath.Join(filepath.Dir(other), "bfc-other"), ConfigDir: record(t, other)})
	if r.Status != Warn || !strings.HasSuffix(r.Items[0], "run bfc update") {
		t.Errorf("next to this bfc: %+v", r)
	}
	// A dev build is named as such.
	r = checkDesktop(context.Background(), Self{Version: "dev", ConfigDir: record(t, other)})
	if r.Status != Warn || !strings.Contains(r.Detail, "dev (a local build)") {
		t.Errorf("dev: %+v", r)
	}
}

// AC-20: an entry whose file is gone is dropped from the file without a
// warning.
func TestDesktopCheckDropsMissingEntries(t *testing.T) {
	t.Parallel()
	bfc := fakeBfc(t, "v0.6.0")
	gone := filepath.Join(t.TempDir(), "bfc")
	config := record(t, gone, bfc)
	r := checkDesktop(context.Background(), Self{Version: "v0.6.0", ConfigDir: config})
	if r.Status != Pass {
		t.Errorf("%+v", r)
	}
	if got := recorded(t, config); !slices.Equal(got, []string{bfc}) {
		t.Errorf("recorded %q", got)
	}
	config = record(t, gone)
	if r := checkDesktop(context.Background(), Self{Version: "v0.6.0", ConfigDir: config}); r.Status != Skip {
		t.Errorf("only missing: %+v", r)
	}
	if got := recorded(t, config); len(got) != 0 {
		t.Errorf("recorded %q", got)
	}
}
