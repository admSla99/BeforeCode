package bfccli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// DesktopFile is the per-user file, under the user's config directory,
// that lists every bfc a Desktop app has used, for bfc doctor (ADR 0027).
func DesktopFile(configDir string) string {
	return filepath.Join(configDir, "bfc", "desktop.json")
}

// desktopFile is the content of DesktopFile.
type desktopFile struct {
	Bfc []string `json:"bfc"`
}

// Record adds the absolute path of bfc to DesktopFile under configDir,
// creating the file and its directory when needed. A path already listed
// is not added again; a file that is not valid JSON is left alone and
// reported.
func Record(configDir, bfc string) error {
	abs, err := filepath.Abs(bfc)
	if err != nil {
		return err
	}
	path := DesktopFile(configDir)
	var f desktopFile
	data, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return err
	default:
		if err := json.Unmarshal(data, &f); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	if slices.Contains(f.Bfc, abs) {
		return nil
	}
	f.Bfc = append(f.Bfc, abs)
	data, err = json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "desktop-*.json")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(append(data, '\n'))
	if cerr := tmp.Close(); werr == nil {
		werr = cerr
	}
	if werr == nil {
		werr = os.Rename(tmp.Name(), path)
	}
	if werr != nil {
		_ = os.Remove(tmp.Name())
	}
	return werr
}
