package install_test

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/update"
)

// The fake release redirects /releases/latest to the tag page without
// the GitHub API, and serves each archive with its line in checksums.txt.
func TestFakeReleaseServesLatestArchiveAndChecksums(t *testing.T) {
	t.Parallel()
	for _, goos := range []string{"linux", "windows"} {
		srv := fakeRelease(t, "v0.2.0", release{Tag: "v0.2.0", GOOS: goos, GOARCH: "amd64"})
		client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		resp, err := client.Get(srv.URL + "/releases/latest")
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if loc := resp.Header.Get("Location"); !strings.HasSuffix(loc, "/releases/tag/v0.2.0") {
			t.Errorf("%s: /releases/latest redirects to %q, want …/releases/tag/v0.2.0", goos, loc)
		}

		name := update.ArchiveName("v0.2.0", goos, "amd64")
		archive := get(t, srv.URL+"/releases/download/v0.2.0/"+name)
		sum := sha256.Sum256(archive)
		checksums := string(get(t, srv.URL+"/releases/download/v0.2.0/checksums.txt"))
		if want := hex.EncodeToString(sum[:]) + "  " + name; !strings.Contains(checksums, want) {
			t.Errorf("%s: checksums.txt = %q, want a line %q", goos, checksums, want)
		}
		if got, want := binaryIn(t, goos, archive), fakeBinary(t, goos, "v0.2.0"); !bytes.Equal(got, want) {
			t.Errorf("%s: the archive holds %d bytes, want the fake binary of %d bytes", goos, len(got), len(want))
		}
	}
}

// The fake binary for the host runs and names its release, so a script
// can print the installed version.
func TestFakeBinaryRunsOnHost(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "windows" && !hasSh() {
		t.Skip("no sh on PATH")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, exeName(runtime.GOOS))
	if err := os.WriteFile(path, fakeBinary(t, runtime.GOOS, "v0.3.0"), 0o755); err != nil {
		t.Fatal(err)
	}
	res := run(t, nil, path, "version")
	if res.code != 0 || !strings.Contains(res.out, "bfc v0.3.0") {
		t.Errorf("fake bfc version: exit %d, output %q, want 0 and bfc v0.3.0", res.code, res.out)
	}
}

// run passes the environment on top of the process's own, and reports
// the exit code and the combined output.
func TestRunReportsExitCodeOutputAndEnvironment(t *testing.T) {
	t.Parallel()
	if !hasSh() {
		t.Skip("no sh on PATH")
	}
	res := run(t, map[string]string{"BFC_TEST_VALUE": "hello"}, "sh", "-c", `echo "$BFC_TEST_VALUE"; echo oops >&2; exit 3`)
	if res.code != 3 {
		t.Errorf("exit code = %d, want 3", res.code)
	}
	if !strings.Contains(res.out, "hello") || !strings.Contains(res.out, "oops") {
		t.Errorf("output = %q, want hello and oops", res.out)
	}
}

func get(t *testing.T, url string) []byte {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: %s", url, resp.Status)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// binaryIn returns bfc or bfc.exe from a release archive.
func binaryIn(t *testing.T, goos string, archive []byte) []byte {
	t.Helper()
	if goos == "windows" {
		zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range zr.File {
			if f.Name == "bfc.exe" {
				rc, err := f.Open()
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = rc.Close() }()
				data, err := io.ReadAll(rc)
				if err != nil {
					t.Fatal(err)
				}
				return data
			}
		}
		t.Fatal("no bfc.exe in the zip")
	}
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err != nil {
			t.Fatalf("no bfc in the tar.gz: %v", err)
		}
		if h.Name == "bfc" {
			data, err := io.ReadAll(tr)
			if err != nil {
				t.Fatal(err)
			}
			return data
		}
	}
}
