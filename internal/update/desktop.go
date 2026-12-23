package update

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

// The Desktop app (ADR 0027) is released next to bfc, with the bfc of the
// same tag beside it (ADR 0029). Installed, it sits in bfc's own directory
// and uses that bfc.

// DesktopChecksums is the release asset that lists the SHA-256 of the
// Desktop archives; checksums.txt lists only the bfc archives.
const DesktopChecksums = "checksums-desktop.txt"

// desktopPlatforms are the platforms with a Desktop download, the native
// platforms of GitHub's hosted runners.
var desktopPlatforms = []string{"windows/amd64", "darwin/arm64", "linux/amd64"}

// ErrNoDesktop is returned for a platform without a Desktop download.
var ErrNoDesktop = errors.New("no Desktop app download for this platform")

// ErrNoDesktopDownload is returned for a release without a Desktop
// download for the platform: it has no checksums-desktop.txt, or no line
// for the platform's archive in it.
var ErrNoDesktopDownload = errors.New("no Desktop app download in this release")

// DesktopAsset is the Desktop archive of release tag for goos and goarch:
// bfc-desktop_0.6.0_linux_amd64.tar.gz, .zip on Windows and macOS. On a
// platform without a Desktop download it returns an error that wraps
// ErrNoDesktop and names the supported platforms.
func DesktopAsset(tag, goos, goarch string) (string, error) {
	platform := goos + "/" + goarch
	ext := ""
	switch platform {
	case "windows/amd64", "darwin/arm64":
		ext = ".zip"
	case "linux/amd64":
		ext = ".tar.gz"
	default:
		return "", fmt.Errorf("%w (%s): the Desktop app is released for %s; build it from desktop/ as desktop/README.md says",
			ErrNoDesktop, platform, strings.Join(desktopPlatforms, ", "))
	}
	return fmt.Sprintf("bfc-desktop_%s_%s_%s%s", strings.TrimPrefix(tag, "v"), goos, goarch, ext), nil
}

// DesktopApp is the name of the installed Desktop app on goos:
// bfc-desktop.exe, the bundle bfc-desktop.app, or bfc-desktop.
func DesktopApp(goos string) string {
	switch goos {
	case "windows":
		return "bfc-desktop.exe"
	case "darwin":
		return "bfc-desktop.app"
	}
	return "bfc-desktop"
}

// DesktopInstalled reports whether the Desktop app for goos is in dir.
func DesktopInstalled(dir, goos string) bool {
	fi, err := os.Stat(filepath.Join(dir, DesktopApp(goos)))
	if err != nil {
		return false
	}
	if goos == "darwin" {
		return fi.IsDir()
	}
	return fi.Mode().IsRegular()
}

// DownloadDesktop fetches the Desktop archive of release tag for goos and
// goarch, checks its SHA-256 against the release's checksums-desktop.txt
// and extracts the app (DesktopApp, a directory on macOS) into dir. The
// bfc, LICENSE and README.md beside it in the archive are left out: the
// installed app uses the bfc it is installed next to. It returns the app's
// path; on any error nothing is left in dir. A release without a Desktop
// download for the platform is an error that wraps ErrNoDesktopDownload.
func DownloadDesktop(ctx context.Context, base, tag, goos, goarch, dir string) (string, error) {
	name, err := DesktopAsset(tag, goos, goarch)
	if err != nil {
		return "", err
	}
	base = strings.TrimSuffix(base, "/") + "/releases/download/" + tag + "/"

	sums, err := fetch(ctx, base+DesktopChecksums)
	if errors.Is(err, errNotFound) {
		return "", fmt.Errorf("%w: bfc %s (no %s)", ErrNoDesktopDownload, tag, base+DesktopChecksums)
	}
	if err != nil {
		return "", fmt.Errorf("download %s of bfc %s: %w", DesktopChecksums, tag, err)
	}
	want, ok := checksum(sums, name)
	if !ok {
		return "", fmt.Errorf("%w: %s of bfc %s has no line for %s", ErrNoDesktopDownload, DesktopChecksums, tag, name)
	}
	archive, err := fetch(ctx, base+name)
	if errors.Is(err, errNotFound) {
		return "", fmt.Errorf("release bfc %s has no Desktop archive %s", tag, name)
	}
	if err != nil {
		return "", fmt.Errorf("download %s: %w", name, err)
	}
	sum := sha256.Sum256(archive)
	if got := hex.EncodeToString(sum[:]); got != want {
		return "", fmt.Errorf("checksum mismatch for %s: expected %s, got %s", name, want, got)
	}

	app := DesktopApp(goos)
	dst := filepath.Join(dir, app)
	if strings.HasSuffix(name, ".zip") {
		err = unzipApp(archive, app, dir)
	} else {
		err = untarApp(archive, app, dir)
	}
	if err == nil {
		if _, serr := os.Lstat(dst); serr != nil {
			err = fmt.Errorf("no %s in the archive", app)
		}
	}
	if err != nil {
		_ = os.RemoveAll(dst)
		return "", fmt.Errorf("unpack %s: %w", name, err)
	}
	return dst, nil
}

// appEntry says whether the archive entry name belongs to app (the file
// app, or anything under the directory app) and returns its clean path.
func appEntry(name, app string) (string, bool) {
	clean := path.Clean(strings.TrimPrefix(name, "./"))
	if clean != app && !strings.HasPrefix(clean, app+"/") {
		return "", false
	}
	return clean, true
}

// writeEntry writes one extracted file of the app below dir.
func writeEntry(dir, name string, mode fs.FileMode, r io.Reader) error {
	dst := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode.Perm()|0o600) //nolint:gosec // inside the staging directory; names are checked by appEntry
	if err != nil {
		return err
	}
	_, err = io.Copy(f, io.LimitReader(r, maxBinary))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// writeLink makes the symbolic link name below dir, pointing to target,
// which must stay inside the app.
func writeLink(dir, name, target, app string) error {
	if path.IsAbs(target) || !strings.HasPrefix(path.Clean(path.Join(path.Dir(name), target)), app+"/") {
		return fmt.Errorf("link %s points outside %s", name, app)
	}
	dst := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.Symlink(target, dst)
}

func untarApp(archive []byte, app, dir string) error {
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		name, ok := appEntry(h.Name, app)
		if !ok {
			continue
		}
		switch h.Typeflag {
		case tar.TypeDir:
			err = os.MkdirAll(filepath.Join(dir, filepath.FromSlash(name)), 0o755)
		case tar.TypeReg:
			err = writeEntry(dir, name, fs.FileMode(h.Mode), tr) //nolint:gosec // a file mode
		case tar.TypeSymlink:
			err = writeLink(dir, name, h.Linkname, app)
		}
		if err != nil {
			return err
		}
	}
}

func unzipApp(archive []byte, app, dir string) error {
	zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return err
	}
	for _, f := range zr.File {
		name, ok := appEntry(f.Name, app)
		if !ok {
			continue
		}
		mode := f.Mode()
		if err := unzipEntry(f, dir, name, app, mode); err != nil {
			return err
		}
	}
	return nil
}

func unzipEntry(f *zip.File, dir, name, app string, mode fs.FileMode) error {
	if mode.IsDir() {
		return os.MkdirAll(filepath.Join(dir, filepath.FromSlash(name)), 0o755)
	}
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer func() { _ = rc.Close() }()
	if mode&fs.ModeSymlink != 0 {
		target, err := io.ReadAll(io.LimitReader(rc, 4096))
		if err != nil {
			return err
		}
		return writeLink(dir, name, string(target), app)
	}
	if mode.Perm() == 0 {
		// A zip written without Unix modes, as on Windows.
		mode = 0o755
	}
	return writeEntry(dir, name, mode, rc)
}

// InstallDesktop puts the Desktop app at app, as DownloadDesktop extracted
// it, into dir under its name, replacing an installed one the way Replace
// replaces bfc: the old app (a file, or the .app directory) is moved aside
// to <name>.old, which also works for a running .exe on Windows, the new
// one is renamed into place, and on failure the old one is put back.
// <name>.old is removed afterwards where the system allows it, and a
// leftover from an earlier update is removed first.
func InstallDesktop(dir, app string) error {
	return installDesktop(dir, app, os.Rename)
}

func installDesktop(dir, app string, rename func(from, to string) error) error {
	target := filepath.Join(dir, filepath.Base(app))
	old := target + ".old"
	if err := os.RemoveAll(old); err != nil {
		return fmt.Errorf("install the Desktop app: remove the leftover %s: %w", old, err)
	}
	tmp, err := os.MkdirTemp(dir, "."+filepath.Base(target)+".new-*")
	if err != nil {
		return fmt.Errorf("install the Desktop app: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	staged := filepath.Join(tmp, filepath.Base(target))
	if err := copyTree(app, staged); err != nil {
		return fmt.Errorf("install the Desktop app: %w", err)
	}

	_, statErr := os.Lstat(target)
	installed := statErr == nil
	if installed {
		if err := rename(target, old); err != nil {
			return fmt.Errorf("install the Desktop app: move %s aside: %w", target, err)
		}
	}
	if err := rename(staged, target); err != nil {
		if installed {
			if rerr := rename(old, target); rerr != nil {
				return fmt.Errorf("install the Desktop app: %w; and putting the old app back failed: %w (it is at %s)", err, rerr, old)
			}
		}
		return fmt.Errorf("install the Desktop app: %w", err)
	}
	// A running .exe cannot be deleted on Windows; the next update removes it.
	_ = os.RemoveAll(old)
	return nil
}

// copyTree copies the file or directory src to dst, keeping file modes and
// symbolic links.
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		to := filepath.Join(dst, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case d.IsDir():
			return os.MkdirAll(to, 0o755)
		case info.Mode()&fs.ModeSymlink != 0:
			target, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(target, to)
		default:
			in, err := os.Open(p) //nolint:gosec // the app bfc update downloaded
			if err != nil {
				return err
			}
			defer func() { _ = in.Close() }()
			return writeEntry(filepath.Dir(to), filepath.Base(to), info.Mode(), in)
		}
	})
}

// Unquarantine removes the com.apple.quarantine attribute that a browser
// download leaves on the app on macOS, so that Gatekeeper does not block
// its first start. On other systems it does nothing.
func Unquarantine(goos, app string) error {
	return unquarantine(goos, app, func(name string, args ...string) ([]byte, error) {
		return exec.Command(name, args...).CombinedOutput() //nolint:gosec // fixed command, the app's path
	})
}

func unquarantine(goos, app string, run func(string, ...string) ([]byte, error)) error {
	if goos != "darwin" {
		return nil
	}
	if out, err := run("xattr", "-dr", "com.apple.quarantine", app); err != nil {
		return fmt.Errorf("remove the quarantine attribute from %s: %w: %s", app, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// LinuxLibs are the libraries the Desktop app needs on Linux: GTK 4 and
// WebKitGTK 6.0.
var LinuxLibs = []string{"libgtk-4.so.1", "libwebkitgtk-6.0.so.4"}

// LinuxLibsCommand is the command that installs LinuxLibs.
const LinuxLibsCommand = "sudo apt install libgtk-4-1 libwebkitgtk-6.0-4 (Debian, Ubuntu) or sudo dnf install gtk4 webkitgtk6.0 (Fedora)"

// MissingLinuxLibs returns the LinuxLibs that ldconfig -p does not list.
// On other systems, or when ldconfig cannot be run, it returns none.
func MissingLinuxLibs(goos string) []string {
	if goos != "linux" {
		return nil
	}
	for _, ldconfig := range []string{"ldconfig", "/sbin/ldconfig", "/usr/sbin/ldconfig"} {
		out, err := exec.Command(ldconfig, "-p").Output() //nolint:gosec // fixed paths
		if err == nil {
			return missingLibs(string(out))
		}
	}
	return nil
}

// missingLibs returns the LinuxLibs absent from the output of ldconfig -p,
// whose lines read "\tlibgtk-4.so.1 (libc6,x86-64) => /lib/…".
func missingLibs(ldconfig string) []string {
	have := map[string]bool{}
	for line := range strings.Lines(ldconfig) {
		if f := strings.Fields(line); len(f) > 0 {
			have[f[0]] = true
		}
	}
	var missing []string
	for _, lib := range LinuxLibs {
		if !have[lib] {
			missing = append(missing, lib)
		}
	}
	return missing
}
