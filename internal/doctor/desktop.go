package doctor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/store"
)

// Self is the running bfc, for the checks that compare other binaries
// with it.
type Self struct {
	// Version is what bfc version prints after "bfc ", such as v0.6.0, or
	// dev for a local build.
	Version string
	// Path is the running bfc, symlinks resolved.
	Path string
	// ConfigDir is the user's config directory (os.UserConfigDir), ""
	// when there is none.
	ConfigDir string
	// Start starts the turns of the model probes, so that bfc can log what
	// they use. nil starts them directly.
	Start func(ctx context.Context, s *store.Store, a agent.Agent, t agent.Task) (<-chan agent.Event, error)
	// Roles reads the settings of the roles. An error is one of a file that
	// holds them.
	Roles func(ctx context.Context, s *store.Store) (Roles, error)
	// Questions reads the Crewmates for a question of the clone.
	Questions func(ctx context.Context, s *store.Store) (Questions, error)
}

// DesktopFile is the per-user file in which the Desktop app records every
// bfc it has used (ADR 0029): {"bfc": ["<absolute path>", …]}.
func DesktopFile(configDir string) string {
	return filepath.Join(configDir, "bfc", "desktop.json")
}

// desktopVersionTimeout bounds one run of a recorded bfc's version.
const desktopVersionTimeout = 10 * time.Second

// checkDesktop compares the version of each bfc a Desktop app recorded in
// DesktopFile with the running bfc's. An entry whose file is gone is
// dropped from the file without a warning. It has no fix: updating needs
// the network.
func checkDesktop(ctx context.Context, self Self) Result {
	if self.ConfigDir == "" {
		return skip("no user config directory")
	}
	path := DesktopFile(self.ConfigDir)
	data, err := os.ReadFile(path) //nolint:gosec // the user's own config file
	if errors.Is(err, os.ErrNotExist) {
		return skip("no Desktop app has recorded its bfc in " + path)
	}
	if err != nil {
		return warn("cannot read %s: %v", path, err)
	}
	var f struct {
		Bfc []string `json:"bfc"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return warn("%s is not valid JSON: %v", path, err)
	}
	var kept []string
	for _, p := range f.Bfc {
		if _, err := os.Stat(p); errors.Is(err, os.ErrNotExist) {
			continue
		}
		kept = append(kept, p)
	}
	if len(kept) != len(f.Bfc) {
		f.Bfc = kept
		if err := writeDesktopFile(path, f); err != nil {
			return warn("cannot drop the missing entries of %s: %v", path, err)
		}
	}
	if len(kept) == 0 {
		return skip("no Desktop app has recorded a bfc that still exists")
	}

	var items []string
	for _, p := range kept {
		v, err := bfcVersion(ctx, p)
		switch {
		case err != nil:
			items = append(items, fmt.Sprintf("the Desktop app uses %s, which does not run: %v", p, err))
		case v != self.Version:
			items = append(items, fmt.Sprintf("the Desktop app uses %s %s, this bfc is %s; run %s",
				p, describeVersion(v), describeVersion(self.Version), updateCommand(p, self.Path)))
		}
	}
	if len(items) > 0 {
		r := warn("the Desktop app's bfc is not at the version of this bfc (%s)", describeVersion(self.Version))
		r.Items = items
		return r
	}
	return pass("the Desktop app uses bfc %s: %s", describeVersion(self.Version), strings.Join(kept, ", "))
}

// describeVersion names a dev build as such.
func describeVersion(v string) string {
	if v == "dev" {
		return "dev (a local build)"
	}
	return v
}

// updateCommand is the command that updates the bfc at p: bfc update when
// it is next to the running bfc, else that bfc's own update.
func updateCommand(p, self string) string {
	if self != "" && sameDir(filepath.Dir(p), filepath.Dir(self)) {
		return "bfc update"
	}
	return `"` + p + `" update`
}

func sameDir(a, b string) bool {
	if ra, err := filepath.EvalSymlinks(a); err == nil {
		a = ra
	}
	if rb, err := filepath.EvalSymlinks(b); err == nil {
		b = rb
	}
	return filepath.Clean(a) == filepath.Clean(b) || (os.PathSeparator == '\\' && strings.EqualFold(a, b))
}

// bfcVersion runs "<p> version" and returns its version, from the line
// "bfc v0.6.0".
func bfcVersion(ctx context.Context, p string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, desktopVersionTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, p, "version").Output() //nolint:gosec // a bfc the Desktop app recorded
	if err != nil {
		return "", err
	}
	v, ok := strings.CutPrefix(strings.TrimSpace(string(out)), "bfc ")
	if !ok || v == "" {
		return "", fmt.Errorf("bfc version printed %q", strings.TrimSpace(string(out)))
	}
	return v, nil
}

// writeDesktopFile writes f to path through a temporary file.
func writeDesktopFile(path string, f any) error {
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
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
