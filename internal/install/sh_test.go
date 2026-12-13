package install_test

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/update"
	"github.com/admSla99/BeforeCode/internal/update/updatetest"
)

const installSh = "../../install.sh"

// shTarget is the OS and arch install.sh detects. On Linux and macOS it is
// the host, from the real uname. On a Windows host the tests run install.sh
// under Git Bash's sh with a fake uname that reports Linux on x86_64.
func shTarget() (goos, goarch string) {
	if runtime.GOOS == "windows" {
		return "linux", "amd64"
	}
	return runtime.GOOS, runtime.GOARCH
}

// shRelease is a fake release for the OS and arch install.sh detects.
func shRelease(r release) release {
	r.GOOS, r.GOARCH = shTarget()
	return r
}

// shPath gives a path to sh in the form it takes on every host.
func shPath(p string) string { return filepath.ToSlash(p) }

type shRun struct {
	t     *testing.T
	shell string            // sh, or dash
	env   map[string]string // on top of the process's environment
	uname string            // fake uname -m output; "" keeps the host's
	fakes map[string]string // more fake commands on PATH: name -> sh script
}

// newShRun prepares a run of install.sh against srv with HOME in a new
// temporary directory and no BFC_* variable from the process.
func newShRun(t *testing.T, srv *updatetest.Server) *shRun {
	t.Helper()
	if runtime.GOOS == "windows" {
		if _, err := exec.LookPath("sh"); err != nil {
			t.Skip("no sh on PATH (Git Bash)")
		}
	} else if !hasSh() {
		t.Skip("no sh on PATH")
	}
	return &shRun{t: t, shell: "sh", env: map[string]string{
		"BFC_BASE_URL":    srv.URL,
		"BFC_VERSION":     "",
		"BFC_INSTALL_DIR": "",
		"HOME":            shPath(t.TempDir()),
	}}
}

func (r *shRun) run(args ...string) result {
	r.t.Helper()
	env := map[string]string{}
	for k, v := range r.env {
		env[k] = v
	}
	if runtime.GOOS == "windows" || r.uname != "" || len(r.fakes) > 0 {
		machine := r.uname
		if machine == "" {
			machine = "x86_64"
		}
		system := "Linux"
		if runtime.GOOS == "darwin" {
			system = "Darwin"
		}
		bin := r.t.TempDir()
		script := "#!/bin/sh\ncase \"$1\" in\n  -m) echo " + machine + " ;;\n  *) echo " + system + " ;;\nesac\n"
		if err := os.WriteFile(filepath.Join(bin, "uname"), []byte(script), 0o755); err != nil {
			r.t.Fatal(err)
		}
		for name, script := range r.fakes {
			if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil {
				r.t.Fatal(err)
			}
		}
		// The directory goes first on PATH inside sh itself: Git for
		// Windows' bin\sh.exe launcher puts /usr/bin, with the real uname,
		// before the PATH it was given. cygpath turns C:\… into /c/… there.
		env["BFC_TEST_FAKE_BIN"] = bin
		wrapper := `d=$(cygpath -u "$BFC_TEST_FAKE_BIN" 2>/dev/null || printf '%s' "$BFC_TEST_FAKE_BIN"); PATH="$d:$PATH"; export PATH; exec ` + r.shell + ` "$@"`
		return run(r.t, env, r.shell, append([]string{"-c", wrapper, r.shell, installSh}, args...)...)
	}
	return run(r.t, env, r.shell, append([]string{installSh}, args...)...)
}

// installDir sets BFC_INSTALL_DIR to a directory that does not exist yet.
func (r *shRun) installDir() string {
	dir := filepath.Join(r.t.TempDir(), "bin")
	r.env["BFC_INSTALL_DIR"] = shPath(dir)
	return dir
}

func assertInstalled(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("installed bfc: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s holds %q, want %q", path, got, want)
	}
	if runtime.GOOS == "windows" {
		return
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o111 != 0o111 {
		t.Errorf("%s has mode %v, want executable", path, info.Mode())
	}
}

func assertNoBfc(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.Contains(e.Name(), "bfc") {
			t.Errorf("%s holds %s after a failed install", dir, e.Name())
		}
	}
}

// assertOnlyReleaseRequests checks AC-10: the script asks the release
// pages only, never the GitHub API.
func assertOnlyReleaseRequests(t *testing.T, srv *updatetest.Server) {
	t.Helper()
	for _, p := range srv.Requests() {
		if p != "/releases/latest" && !strings.HasPrefix(p, "/releases/download/") {
			t.Errorf("install.sh requested %s", p)
		}
	}
}

// AC-1, AC-10: the latest release, found from the redirect, is installed
// into BFC_INSTALL_DIR, which is created.
func TestShInstallsLatestRelease(t *testing.T) {
	t.Parallel()
	srv := fakeRelease(t, "v0.2.0", shRelease(release{Tag: "v0.1.0"}), shRelease(release{Tag: "v0.2.0"}))
	r := newShRun(t, srv)
	dir := r.installDir()
	res := r.run()
	if res.code != 0 {
		t.Fatalf("install.sh: exit %d\n%s", res.code, res.out)
	}
	goos, _ := shTarget()
	assertInstalled(t, filepath.Join(dir, "bfc"), fakeBinary(t, goos, "v0.2.0"))
	if !strings.Contains(res.out, "bfc v0.2.0") {
		t.Errorf("output does not show the installed version:\n%s", res.out)
	}
	assertOnlyReleaseRequests(t, srv)
}

// AC-2: BFC_VERSION, --version and --dir choose the release and the
// directory.
func TestShInstallsPinnedVersion(t *testing.T) {
	t.Parallel()
	goos, _ := shTarget()
	for name, args := range map[string][]string{
		"BFC_VERSION":     nil,
		"--version":       {"--version", "v0.1.0"},
		"--version= form": {"--version=v0.1.0"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			srv := fakeRelease(t, "v0.2.0", shRelease(release{Tag: "v0.1.0"}), shRelease(release{Tag: "v0.2.0"}))
			r := newShRun(t, srv)
			dir := r.installDir()
			if args == nil {
				r.env["BFC_VERSION"] = "v0.1.0"
			}
			res := r.run(args...)
			if res.code != 0 {
				t.Fatalf("install.sh: exit %d\n%s", res.code, res.out)
			}
			assertInstalled(t, filepath.Join(dir, "bfc"), fakeBinary(t, goos, "v0.1.0"))
		})
	}
}

func TestShDirFlag(t *testing.T) {
	t.Parallel()
	srv := fakeRelease(t, "v0.2.0", shRelease(release{Tag: "v0.2.0"}))
	r := newShRun(t, srv)
	dir := filepath.Join(t.TempDir(), "tools")
	res := r.run("--dir", shPath(dir))
	if res.code != 0 {
		t.Fatalf("install.sh --dir: exit %d\n%s", res.code, res.out)
	}
	goos, _ := shTarget()
	assertInstalled(t, filepath.Join(dir, "bfc"), fakeBinary(t, goos, "v0.2.0"))
}

// Running the script again replaces the installed bfc.
func TestShReplacesInstalledBfc(t *testing.T) {
	t.Parallel()
	srv := fakeRelease(t, "v0.2.0", shRelease(release{Tag: "v0.1.0"}), shRelease(release{Tag: "v0.2.0"}))
	r := newShRun(t, srv)
	dir := r.installDir()
	r.env["BFC_VERSION"] = "v0.1.0"
	if res := r.run(); res.code != 0 {
		t.Fatalf("first install: exit %d\n%s", res.code, res.out)
	}
	r.env["BFC_VERSION"] = ""
	if res := r.run(); res.code != 0 {
		t.Fatalf("second install: exit %d\n%s", res.code, res.out)
	}
	goos, _ := shTarget()
	assertInstalled(t, filepath.Join(dir, "bfc"), fakeBinary(t, goos, "v0.2.0"))
}

// AC-3: a wrong or missing checksum stops the install before anything is
// written, and names the archive.
func TestShRefusesBadChecksum(t *testing.T) {
	t.Parallel()
	goos, goarch := shTarget()
	archive := update.ArchiveName("v0.2.0", goos, goarch)
	for name, rel := range map[string]release{
		"mismatch":     {Tag: "v0.2.0", BadChecksum: true},
		"missing line": {Tag: "v0.2.0", NoChecksumLine: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			srv := fakeRelease(t, "v0.2.0", shRelease(rel))
			r := newShRun(t, srv)
			dir := r.installDir()
			res := r.run()
			if res.code == 0 {
				t.Fatalf("install.sh succeeded:\n%s", res.out)
			}
			if !strings.Contains(res.out, archive) {
				t.Errorf("output does not name %s:\n%s", archive, res.out)
			}
			assertNoBfc(t, dir)
		})
	}
}

// AC-4: no archive for the OS and arch, or an arch bfc is not built for,
// names the OS, the arch and the release page.
func TestShMissingArchiveOrUnsupportedArch(t *testing.T) {
	t.Parallel()
	goos, goarch := shTarget()
	t.Run("missing archive", func(t *testing.T) {
		t.Parallel()
		srv := fakeRelease(t, "v0.2.0", shRelease(release{Tag: "v0.2.0", NoArchive: true}))
		r := newShRun(t, srv)
		dir := r.installDir()
		res := r.run()
		if res.code == 0 {
			t.Fatalf("install.sh succeeded:\n%s", res.out)
		}
		for _, want := range []string{goos, goarch, srv.URL + "/releases"} {
			if !strings.Contains(res.out, want) {
				t.Errorf("output does not name %q:\n%s", want, res.out)
			}
		}
		assertNoBfc(t, dir)
	})
	t.Run("unsupported arch", func(t *testing.T) {
		t.Parallel()
		srv := fakeRelease(t, "v0.2.0", shRelease(release{Tag: "v0.2.0"}))
		r := newShRun(t, srv)
		r.uname = "mips64"
		dir := r.installDir()
		res := r.run()
		if res.code == 0 {
			t.Fatalf("install.sh succeeded:\n%s", res.out)
		}
		for _, want := range []string{goos, "mips64", srv.URL + "/releases"} {
			if !strings.Contains(res.out, want) {
				t.Errorf("output does not name %q:\n%s", want, res.out)
			}
		}
		assertNoBfc(t, dir)
		if srv.Downloaded() {
			t.Error("install.sh downloaded an archive for an unsupported arch")
		}
	})
}

// AC-5: without BFC_INSTALL_DIR, bfc goes into $HOME/.local/bin, and a
// directory missing from PATH gets an export line, not a profile edit.
func TestShDefaultDirAndPathHint(t *testing.T) {
	t.Parallel()
	srv := fakeRelease(t, "v0.2.0", shRelease(release{Tag: "v0.2.0"}))
	r := newShRun(t, srv)
	home := r.env["HOME"]
	res := r.run()
	if res.code != 0 {
		t.Fatalf("install.sh: exit %d\n%s", res.code, res.out)
	}
	goos, _ := shTarget()
	assertInstalled(t, filepath.Join(filepath.FromSlash(home), ".local", "bin", "bfc"), fakeBinary(t, goos, "v0.2.0"))
	hint := `export PATH="` + home + `/.local/bin:$PATH"`
	if runtime.GOOS == "windows" {
		hint = `/.local/bin:$PATH"` // Git Bash shows HOME in its own /tmp/... form
	}
	if !strings.Contains(res.out, hint) {
		t.Errorf("output lacks the export PATH line:\n%s", res.out)
	}
	var files []string
	_ = filepath.WalkDir(filepath.FromSlash(home), func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files = append(files, p)
		}
		return nil
	})
	if len(files) != 1 {
		t.Errorf("files under HOME = %v, want only .local/bin/bfc", files)
	}
}

func TestShNoPathHintWhenDirOnPath(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("Git Bash rewrites PATH entries to /c/... form")
	}
	srv := fakeRelease(t, "v0.2.0", shRelease(release{Tag: "v0.2.0"}))
	r := newShRun(t, srv)
	dir := r.installDir()
	r.env["PATH"] = dir + string(os.PathListSeparator) + os.Getenv("PATH")
	res := r.run()
	if res.code != 0 {
		t.Fatalf("install.sh: exit %d\n%s", res.code, res.out)
	}
	if strings.Contains(res.out, "export PATH") {
		t.Errorf("install.sh printed a PATH hint for a directory on PATH:\n%s", res.out)
	}
}

// AC-6: the script runs under dash, the strictest common POSIX sh.
func TestShRunsUnderDash(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("dash"); err != nil {
		t.Skip("no dash on PATH")
	}
	srv := fakeRelease(t, "v0.2.0", shRelease(release{Tag: "v0.2.0"}))
	r := newShRun(t, srv)
	r.shell = "dash"
	dir := r.installDir()
	if res := r.run(); res.code != 0 {
		t.Fatalf("dash install.sh: exit %d\n%s", res.code, res.out)
	}
	goos, _ := shTarget()
	assertInstalled(t, filepath.Join(dir, "bfc"), fakeBinary(t, goos, "v0.2.0"))
}

// AC-10: a redirect to a pre-release is not taken as the latest release,
// and the script never names the GitHub API.
func TestShRefusesPreReleaseAsLatest(t *testing.T) {
	t.Parallel()
	srv := fakeRelease(t, "v0.3.0-rc.1", shRelease(release{Tag: "v0.3.0-rc.1"}))
	r := newShRun(t, srv)
	dir := r.installDir()
	res := r.run()
	if res.code == 0 {
		t.Fatalf("install.sh installed a pre-release as latest:\n%s", res.out)
	}
	if !strings.Contains(res.out, "v0.3.0-rc.1") {
		t.Errorf("output does not name the pre-release:\n%s", res.out)
	}
	assertNoBfc(t, dir)
}

func TestScriptsDoNotCallGitHubAPI(t *testing.T) {
	t.Parallel()
	for _, script := range []string{installSh, installPs1} {
		data, err := os.ReadFile(script)
		if err != nil {
			t.Fatal(err)
		}
		host := "api." + "github.com" // split, so TestNoGitHubAPI in cmd/bfc passes over this file
		if bytes.Contains(data, []byte(host)) {
			t.Errorf("%s names %s", script, host)
		}
	}
}
