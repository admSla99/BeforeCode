package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/mod/semver"

	bfcupdate "github.com/admSla99/BeforeCode/internal/update"
)

// releasesEnv replaces bfcupdate.DefaultBase, for tests and mirrors.
const releasesEnv = "BFC_RELEASES_URL"

// goInstall is how a bfc built from source is updated.
const goInstall = "go install github.com/admSla99/BeforeCode/cmd/bfc@latest"

func newUpdateCmd(version string) *cobra.Command {
	var check, asJSON, desktop bool
	cmd := &cobra.Command{
		Use:   "update [<version>]",
		Short: "Install the latest bfc release, or the named one, in place of this binary",
		Long: `Install the latest bfc release, or the named one, in place of this binary.

bfc update finds the latest release of admSla99/BeforeCode on GitHub,
downloads the archive for this system, checks it against the release's
checksums.txt and replaces the running binary. A named <version> is
installed even when it is older (roll back) or a pre-release.

When the Desktop app (bfc-desktop) is next to this bfc, bfc update
updates it too, from the release's Desktop archive checked against
checksums-desktop.txt; --desktop installs it there. Both archives are
downloaded and checked before either is replaced, and when one cannot be
replaced neither changes. The Desktop app is released for windows/amd64,
darwin/arm64 and linux/amd64. When the release has no such archive, bfc is
updated alone and a note says where the new Desktop app is.

--check only reports: it exits 0 when this binary is the latest release,
1 when a newer one exists and 2 when the lookup fails.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runUpdate(cmd, version, args, updateOptions{check: check, asJSON: asJSON, desktop: desktop})
		},
	}
	cmd.Flags().BoolVar(&check, "check", false, "only report whether a newer release exists")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the result as JSON")
	cmd.Flags().BoolVar(&desktop, "desktop", false, "also install the Desktop app next to this bfc")
	return cmd
}

type updateOptions struct {
	check, asJSON, desktop bool
}

// desktopStatus is the Desktop app next to bfc, in --json.
type desktopStatus struct {
	Installed bool `json:"installed"`
	// Version is the version of the bfc it runs, the one next to it.
	Version string `json:"version"`
	Updated bool   `json:"updated"`
}

// updatePlatform is the goos and goarch whose release bfc update installs.
func updatePlatform(cmd *cobra.Command) (string, string) {
	if goos, goarch, ok := strings.Cut(placeOf(cmd).platform, "/"); ok {
		return goos, goarch
	}
	return runtime.GOOS, runtime.GOARCH
}

func runUpdate(cmd *cobra.Command, current string, args []string, opt updateOptions) error {
	check, asJSON := opt.check, opt.asJSON
	// GoReleaser is the only build that sets the version; any other build
	// is updated the way it was installed.
	if current == "dev" {
		err := fmt.Errorf("bfc update: this bfc (dev) was built from source or with go install, so bfc update does not replace it; update it with:\n  %s", goInstall)
		if check {
			return &exitCodeError{code: 2, err: err}
		}
		return err
	}
	if !check {
		if err := checkPerson(cmd); err != nil {
			return fmt.Errorf("bfc update: %w; bfc update --check works inside an agent", err)
		}
	}
	goos, goarch := updatePlatform(cmd)
	_, noDesktop := bfcupdate.DesktopAsset("v0.0.0", goos, goarch)
	if opt.desktop && noDesktop != nil {
		return fmt.Errorf("bfc update --desktop: %w", noDesktop)
	}
	named := ""
	if len(args) == 1 {
		named = args[0]
		if !strings.HasPrefix(named, "v") {
			named = "v" + named
		}
		if !semver.IsValid(named) {
			return fmt.Errorf("bfc update: %q is not a version such as v0.2.0", args[0])
		}
	}

	// The Desktop app next to bfc; a hand-built one on a platform without
	// a Desktop download is left alone.
	var desk desktopStatus
	exe, exeErr := executable(cmd)
	if exeErr == nil && noDesktop == nil && bfcupdate.DesktopInstalled(filepath.Dir(exe), goos) {
		desk = desktopStatus{Installed: true, Version: current}
	}

	base := bfcupdate.DefaultBase
	if v, ok := lookupEnv(cmd, releasesEnv); ok && v != "" {
		base = v
	}
	target := named
	if target == "" {
		latest, err := bfcupdate.Latest(cmd.Context(), base)
		if err != nil {
			if check {
				return &exitCodeError{code: 2, err: err}
			}
			return err
		}
		target = latest
	}
	comparable := semver.IsValid(current)
	newer := comparable && semver.Compare(target, current) > 0
	w := cmd.OutOrStdout()

	if check {
		if !comparable {
			return &exitCodeError{code: 2, err: fmt.Errorf("bfc update --check: the version %q of this bfc cannot be compared with %s", current, target)}
		}
		if err := printCheck(w, current, target, newer, desk, asJSON); err != nil {
			return err
		}
		if newer {
			// The output says it; the exit code tells scripts.
			cmd.SilenceErrors = true
			return &exitCodeError{code: 1, err: fmt.Errorf("bfc %s is newer than bfc %s", target, current)}
		}
		return nil
	}

	sameBfc := target == current || (comparable && semver.Compare(target, current) == 0)
	// --desktop installs the app of the target version also when bfc is
	// current; an installed app is updated with bfc.
	newApp := opt.desktop && !desk.Installed
	doDesktop := newApp || (desk.Installed && !sameBfc)
	if sameBfc && !doDesktop {
		if asJSON {
			return printUpdateJSON(w, current, target, false, false, desk, "")
		}
		_, err := fmt.Fprintf(w, "bfc %s is already installed\n", current)
		return err
	}
	if exeErr != nil {
		return fmt.Errorf("bfc update: find this binary: %w", exeErr)
	}
	dir, err := os.MkdirTemp("", "bfc-update-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()

	// Download and check everything before anything is replaced.
	unchanged := fmt.Sprintf("bfc %s is unchanged", current)
	if desk.Installed {
		unchanged = fmt.Sprintf("bfc and bfc-desktop %s are unchanged", current)
	}
	installDesktop := bfcupdate.InstallDesktop
	if f := placeOf(cmd).installDesktop; f != nil {
		installDesktop = f
	}
	var bin, app, note string
	if !sameBfc {
		if bin, err = bfcupdate.Download(cmd.Context(), base, target, goos, goarch, dir); err != nil {
			return fmt.Errorf("bfc update: %w; %s", err, unchanged)
		}
	}
	if doDesktop {
		appDir := filepath.Join(dir, "desktop")
		if err := os.Mkdir(appDir, 0o700); err != nil {
			return err
		}
		app, err = bfcupdate.DownloadDesktop(cmd.Context(), base, target, goos, goarch, appDir)
		noDownload := errors.Is(err, bfcupdate.ErrNoDesktopDownload)
		page := strings.TrimSuffix(base, "/") + "/releases/tag/" + target
		switch {
		case noDownload && desk.Installed:
			// The release has another Desktop app (ADR 0029): update bfc
			// alone. The app runs the bfc next to it, so its version
			// changes with bfc.
			doDesktop = false
			desk.Version = target
			old := filepath.Join(filepath.Dir(exe), bfcupdate.DesktopApp(goos))
			note = fmt.Sprintf("the Desktop app %s is not updated any more; the new Desktop app is on the release page, %s, and you may delete the old one", old, page)
			if comparable && semver.Compare(target, current) < 0 {
				// A roll back, perhaps to before there was a Desktop app.
				note = fmt.Sprintf("bfc %s has no download of the Desktop app, so %s is unchanged", target, old)
			}
		case noDownload:
			return fmt.Errorf("bfc update --desktop: %w; %s; see the release page, %s", err, unchanged, page)
		case err != nil:
			return fmt.Errorf("bfc update: %w; %s", err, unchanged)
		}
	}

	if bin != "" {
		// A copy of this bfc, to put back when the app cannot be replaced.
		backup := filepath.Join(dir, "bfc.backup")
		if doDesktop {
			if err := copyFile(exe, backup); err != nil {
				return fmt.Errorf("bfc update: keep a copy of this bfc: %w; %s", err, unchanged)
			}
		}
		if err := bfcupdate.Replace(exe, bin); err != nil {
			return fmt.Errorf("bfc update: %w; %s", err, unchanged)
		}
		if doDesktop {
			if err := installDesktop(filepath.Dir(exe), app); err != nil {
				if rerr := bfcupdate.Replace(exe, backup); rerr != nil {
					return fmt.Errorf("bfc update: %w; and putting bfc %s back failed: %w", err, current, rerr)
				}
				return fmt.Errorf("bfc update: %w; %s", err, unchanged)
			}
		}
	} else if err := installDesktop(filepath.Dir(exe), app); err != nil {
		return fmt.Errorf("bfc update: %w; %s", err, unchanged)
	}

	appPath := filepath.Join(filepath.Dir(exe), bfcupdate.DesktopApp(goos))
	if doDesktop {
		desk = desktopStatus{Installed: true, Version: target, Updated: true}
	}
	notes := firstRunNotes(goos, appPath, doDesktop)
	if asJSON {
		return printUpdateJSON(w, current, target, newer, true, desk, note)
	}
	var lines []string
	if bin != "" {
		line := fmt.Sprintf("updated bfc %s -> %s", current, target)
		if comparable && semver.Compare(target, current) < 0 {
			line += fmt.Sprintf(" (%s is older than %s)", target, current)
		}
		lines = append(lines, line)
	}
	switch {
	case newApp:
		lines = append(lines, fmt.Sprintf("installed bfc-desktop %s at %s", target, appPath))
	case doDesktop:
		lines = append(lines, fmt.Sprintf("updated bfc-desktop %s -> %s (restart the app if it is open)", current, target))
	}
	if note != "" {
		lines = append(lines, "note: "+note)
	}
	lines = append(lines, notes...)
	_, err = fmt.Fprintln(w, strings.Join(lines, "\n"))
	return err
}

// firstRunNotes clears what would block the first start of the Desktop
// app at appPath, and returns what the user must still do: the quarantine
// attribute on macOS, GTK 4 and WebKitGTK 6.0 on Linux.
func firstRunNotes(goos, appPath string, installed bool) []string {
	if !installed {
		return nil
	}
	var notes []string
	if err := bfcupdate.Unquarantine(goos, appPath); err != nil {
		notes = append(notes, fmt.Sprintf("note: %v; macOS may block the first start: open it with Control-click, Open", err))
	}
	if missing := bfcupdate.MissingLinuxLibs(goos); len(missing) > 0 {
		notes = append(notes, fmt.Sprintf("note: the Desktop app needs %s; install them with:\n  %s",
			strings.Join(missing, " and "), bfcupdate.LinuxLibsCommand))
	}
	return notes
}

// copyFile copies the file src to dst.
func copyFile(src, dst string) error {
	data, err := os.ReadFile(src) //nolint:gosec // this bfc
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o700) //nolint:gosec // a binary
}

func printCheck(w io.Writer, current, latest string, newer bool, desk desktopStatus, asJSON bool) error {
	if asJSON {
		return json.NewEncoder(w).Encode(struct {
			Current string        `json:"current"`
			Latest  string        `json:"latest"`
			Newer   bool          `json:"newer"`
			Desktop desktopStatus `json:"desktop"`
		}{current, latest, newer, desk})
	}
	msg := "this is the latest release"
	if newer {
		msg = "a newer release exists; install it with bfc update"
	}
	app := ""
	if desk.Installed {
		app = fmt.Sprintf("desktop    bfc-desktop %s\n", desk.Version)
	}
	_, err := fmt.Fprintf(w, "installed  bfc %s\n%slatest     bfc %s\n%s\n", current, app, latest, msg)
	return err
}

func printUpdateJSON(w io.Writer, current, latest string, newer, installed bool, desk desktopStatus, note string) error {
	return json.NewEncoder(w).Encode(struct {
		Current   string        `json:"current"`
		Latest    string        `json:"latest"`
		Newer     bool          `json:"newer"`
		Installed bool          `json:"installed"`
		Desktop   desktopStatus `json:"desktop"`
		// Note says why the Desktop app was left alone.
		Note string `json:"note,omitempty"`
	}{current, latest, newer, installed, desk, note})
}
