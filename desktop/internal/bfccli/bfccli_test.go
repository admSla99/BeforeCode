package bfccli

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// fakeBfc is the path of testdata/fakebfc, built once in TestMain.
var fakeBfc string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "fakebfc")
	if err != nil {
		panic(err)
	}
	fakeBfc = filepath.Join(dir, "bfc")
	if runtime.GOOS == "windows" {
		fakeBfc += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", fakeBfc, "./testdata/fakebfc").CombinedOutput(); err != nil {
		panic(string(out))
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func TestRunInTheDirectory(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	r := &Runner{Path: fakeBfc}
	out, err := r.Run(context.Background(), dir, "args", "list", "--json")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	got, _ := filepath.EvalSymlinks(lines[0])
	want, _ := filepath.EvalSymlinks(dir)
	if !strings.EqualFold(got, want) || strings.Join(lines[1:], " ") != "list --json" {
		t.Errorf("ran %q", lines)
	}
}

func TestJSONDecodes(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "list_--json.json"), []byte(`[{"short_id":"bfc-1abc","title":"Pay"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	type plan struct {
		ShortID string `json:"short_id"`
		Title   string `json:"title"`
	}
	got, err := JSON[[]plan](context.Background(), &Runner{Path: fakeBfc}, dir, "list", "--json")
	if err != nil || len(got) != 1 || got[0].ShortID != "bfc-1abc" || got[0].Title != "Pay" {
		t.Errorf("JSON: %+v, %v", got, err)
	}
	if _, err := JSON[[]plan](context.Background(), &Runner{Path: fakeBfc}, dir, "args"); err == nil || !strings.Contains(err.Error(), "no valid JSON") {
		t.Errorf("not JSON: %v", err)
	}
}

func TestAFailedRunCarriesStderr(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "list_--json.err"), []byte("Error: not a git repository; run bfc in a clone\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := (&Runner{Path: fakeBfc}).Run(context.Background(), dir, "list", "--json")
	var e *Error
	if !errors.As(err, &e) || e.ExitCode != 1 || err.Error() != "not a git repository; run bfc in a clone" {
		t.Errorf("error %#v: %v", err, err)
	}
}

func TestMissingBfc(t *testing.T) {
	t.Parallel()
	for _, r := range []*Runner{nil, {}, {Path: filepath.Join(t.TempDir(), "no-bfc")}} {
		if _, err := r.Run(context.Background(), t.TempDir(), "version"); err == nil {
			t.Errorf("runner %+v ran", r)
		}
	}
	if _, err := (&Runner{}).Run(context.Background(), ".", "version"); !errors.Is(err, ErrNotFound) {
		t.Errorf("empty path: %v", err)
	}
}

func TestTimeout(t *testing.T) {
	t.Parallel()
	start := time.Now()
	_, err := (&Runner{Path: fakeBfc, Timeout: 200 * time.Millisecond}).Run(context.Background(), t.TempDir(), "sleep")
	if err == nil || !strings.Contains(err.Error(), "took longer") || time.Since(start) > 5*time.Second {
		t.Errorf("timeout: %v after %s", err, time.Since(start))
	}
}
