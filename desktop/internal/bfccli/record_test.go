package bfccli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func readRecorded(t *testing.T, configDir string) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(configDir, "bfc", "desktop.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Bfc []string `json:"bfc"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatalf("%s: %v", data, err)
	}
	return f.Bfc
}

// AC-20: the first start creates the file with the bfc's absolute path;
// later starts do not add it again.
func TestRecordAddsThePathOnce(t *testing.T) {
	t.Parallel()
	config := t.TempDir()
	bfc := filepath.Join(t.TempDir(), "bfc")
	for range 2 {
		if err := Record(config, bfc); err != nil {
			t.Fatal(err)
		}
	}
	if got := readRecorded(t, config); !slices.Equal(got, []string{bfc}) {
		t.Errorf("recorded %q", got)
	}
}

// Another Desktop app's bfc stays recorded next to this one.
func TestRecordKeepsOtherEntries(t *testing.T) {
	t.Parallel()
	config := t.TempDir()
	a := filepath.Join(t.TempDir(), "bfc")
	b := filepath.Join(t.TempDir(), "bfc")
	for _, p := range []string{a, b, a} {
		if err := Record(config, p); err != nil {
			t.Fatal(err)
		}
	}
	if got := readRecorded(t, config); !slices.Equal(got, []string{a, b}) {
		t.Errorf("recorded %q", got)
	}
}

// A relative path is recorded as an absolute one.
func TestRecordMakesThePathAbsolute(t *testing.T) {
	t.Parallel()
	config := t.TempDir()
	if err := Record(config, "bfc"); err != nil {
		t.Fatal(err)
	}
	if got := readRecorded(t, config); len(got) != 1 || !filepath.IsAbs(got[0]) {
		t.Errorf("recorded %q", got)
	}
}

// A file that is not valid JSON is left alone and reported.
func TestRecordLeavesABrokenFile(t *testing.T) {
	t.Parallel()
	config := t.TempDir()
	path := filepath.Join(config, "bfc", "desktop.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Record(config, filepath.Join(config, "bfc")); err == nil {
		t.Error("no error")
	}
	if data, _ := os.ReadFile(path); string(data) != "{not json" {
		t.Errorf("file is now %q", data)
	}
}
