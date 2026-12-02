package install_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/update"
	"github.com/admSla99/BeforeCode/internal/update/updatetest"
)

const installPs1 = "../../install.ps1"

// powerShells are the PowerShells on this Windows host: Windows
// PowerShell 5.1 and, when installed, PowerShell 7.
func powerShells(t *testing.T) []string {
	t.Helper()
	if runtime.GOOS != "windows" {
		t.Skip("install.ps1 is for Windows")
	}
	var shells []string
	for _, name := range []string{"powershell", "pwsh"} {
		if _, err := exec.LookPath(name); err == nil {
			shells = append(shells, name)
		}
	}
	if len(shells) == 0 {
		t.Skip("no PowerShell on PATH")
	}
	return shells
}

type psRun struct {
	t     *testing.T
	shell string
	iex   bool // run as `irm … | iex` does, through Invoke-Expression
	env   map[string]string
}

// newPsRun prepares a run of install.ps1 against srv. BFC_SKIP_PATH=1
// keeps the user Path of the machine as it is, and LOCALAPPDATA points
// into a new temporary directory.
func newPsRun(t *testing.T, shell string, srv *updatetest.Server) *psRun {
	t.Helper()
	return &psRun{t: t, shell: shell, env: map[string]string{
		"BFC_BASE_URL":    srv.URL,
		"BFC_VERSION":     "",
		"BFC_INSTALL_DIR": "",
		"BFC_SKIP_PATH":   "1",
		"LOCALAPPDATA":    t.TempDir(),
	}}
}

func (r *psRun) run() result {
	r.t.Helper()
	script, err := filepath.Abs(installPs1)
	if err != nil {
		r.t.Fatal(err)
	}
	args := []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass"}
	if r.iex {
		args = append(args, "-Command", "Get-Content -Raw -LiteralPath '"+script+"' | Invoke-Expression")
	} else {
		args = append(args, "-File", script)
	}
	return run(r.t, r.env, r.shell, args...)
}

func (r *psRun) installDir() string {
	dir := filepath.Join(r.t.TempDir(), "bin")
	r.env["BFC_INSTALL_DIR"] = dir
	return dir
}

func winRelease(tag string) release {
	return release{Tag: tag, GOOS: "windows"}
}

// AC-7, AC-10: the latest release's bfc.exe is installed, run as a file
// and through Invoke-Expression.
func TestPsInstallsLatestRelease(t *testing.T) {
	t.Parallel()
	for _, shell := range powerShells(t) {
		for _, iex := range []bool{false, true} {
			name := shell + "/file"
			if iex {
				name = shell + "/iex"
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				srv := fakeRelease(t, "v0.2.0", winRelease("v0.1.0"), winRelease("v0.2.0"))
				r := newPsRun(t, shell, srv)
				r.iex = iex
				dir := r.installDir()
				res := r.run()
				if res.code != 0 {
					t.Fatalf("install.ps1: exit %d\n%s", res.code, res.out)
				}
				assertInstalled(t, filepath.Join(dir, "bfc.exe"), fakeBinary(t, "windows", "v0.2.0"))
				if !strings.Contains(res.out, "bfc v0.2.0") {
					t.Errorf("output does not show the installed version:\n%s", res.out)
				}
				assertOnlyReleaseRequests(t, srv)
			})
		}
	}
}

// AC-7: BFC_VERSION installs that release, also over an installed bfc.
func TestPsInstallsPinnedVersion(t *testing.T) {
	t.Parallel()
	for _, shell := range powerShells(t) {
		t.Run(shell, func(t *testing.T) {
			t.Parallel()
			srv := fakeRelease(t, "v0.2.0", winRelease("v0.1.0"), winRelease("v0.2.0"))
			r := newPsRun(t, shell, srv)
			dir := r.installDir()
			if res := r.run(); res.code != 0 {
				t.Fatalf("install.ps1: exit %d\n%s", res.code, res.out)
			}
			r.env["BFC_VERSION"] = "v0.1.0"
			if res := r.run(); res.code != 0 {
				t.Fatalf("install.ps1 with BFC_VERSION: exit %d\n%s", res.code, res.out)
			}
			assertInstalled(t, filepath.Join(dir, "bfc.exe"), fakeBinary(t, "windows", "v0.1.0"))
		})
	}
}

// AC-8: a wrong or missing checksum fails, names the archive and installs
// nothing.
func TestPsRefusesBadChecksum(t *testing.T) {
	t.Parallel()
	archive := update.ArchiveName("v0.2.0", "windows", runtime.GOARCH)
	for _, shell := range powerShells(t) {
		for name, rel := range map[string]release{
			"mismatch":     {Tag: "v0.2.0", GOOS: "windows", BadChecksum: true},
			"missing line": {Tag: "v0.2.0", GOOS: "windows", NoChecksumLine: true},
		} {
			t.Run(shell+"/"+name, func(t *testing.T) {
				t.Parallel()
				srv := fakeRelease(t, "v0.2.0", rel)
				r := newPsRun(t, shell, srv)
				dir := r.installDir()
				res := r.run()
				if res.code == 0 {
					t.Fatalf("install.ps1 succeeded:\n%s", res.out)
				}
				if !strings.Contains(res.out, archive) {
					t.Errorf("output does not name %s:\n%s", archive, res.out)
				}
				assertNoBfc(t, dir)
			})
		}
	}
}

// AC-9: without BFC_INSTALL_DIR, bfc.exe goes into
// %LOCALAPPDATA%\Programs\bfc. BFC_SKIP_PATH=1 leaves the user Path alone
// and says how to add the directory.
func TestPsDefaultDir(t *testing.T) {
	t.Parallel()
	shell := powerShells(t)[0]
	srv := fakeRelease(t, "v0.2.0", winRelease("v0.2.0"))
	r := newPsRun(t, shell, srv)
	res := r.run()
	if res.code != 0 {
		t.Fatalf("install.ps1: exit %d\n%s", res.code, res.out)
	}
	dir := filepath.Join(r.env["LOCALAPPDATA"], "Programs", "bfc")
	assertInstalled(t, filepath.Join(dir, "bfc.exe"), fakeBinary(t, "windows", "v0.2.0"))
	if !strings.Contains(res.out, "BFC_SKIP_PATH") {
		t.Errorf("output does not say the Path was left alone:\n%s", res.out)
	}
}

// AC-10: a redirect to a pre-release is not taken as the latest release.
func TestPsRefusesPreReleaseAsLatest(t *testing.T) {
	t.Parallel()
	shell := powerShells(t)[0]
	srv := fakeRelease(t, "v0.3.0-rc.1", winRelease("v0.3.0-rc.1"))
	r := newPsRun(t, shell, srv)
	dir := r.installDir()
	res := r.run()
	if res.code == 0 {
		t.Fatalf("install.ps1 installed a pre-release as latest:\n%s", res.out)
	}
	if !strings.Contains(res.out, "v0.3.0-rc.1") {
		t.Errorf("output does not name the pre-release:\n%s", res.out)
	}
	assertNoBfc(t, dir)
}

// An architecture without a release archive is named with the release page.
func TestPsUnsupportedArch(t *testing.T) {
	t.Parallel()
	shell := powerShells(t)[0]
	srv := fakeRelease(t, "v0.2.0", winRelease("v0.2.0"))
	r := newPsRun(t, shell, srv)
	r.env["PROCESSOR_ARCHITECTURE"] = "IA64"
	r.env["PROCESSOR_ARCHITEW6432"] = ""
	dir := r.installDir()
	res := r.run()
	if res.code == 0 {
		t.Fatalf("install.ps1 succeeded:\n%s", res.out)
	}
	for _, want := range []string{"IA64", srv.URL + "/releases"} {
		if !strings.Contains(res.out, want) {
			t.Errorf("output does not name %q:\n%s", want, res.out)
		}
	}
	assertNoBfc(t, dir)
	if srv.Downloaded() {
		t.Error("install.ps1 downloaded an archive for an unsupported arch")
	}
}

// install.ps1 stays ASCII, so Windows PowerShell 5.1 reads it the same
// without a byte order mark.
func TestPsIsASCII(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(installPs1)
	if err != nil {
		t.Fatal(err)
	}
	for i, b := range data {
		if b > 0x7e || (b < 0x20 && b != '\n' && b != '\t' && b != '\r') {
			t.Fatalf("install.ps1 has byte %#x at offset %d", b, i)
		}
	}
}
