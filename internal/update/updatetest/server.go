// Package updatetest serves fake bfc releases over a local HTTP server,
// laid out like GitHub's release pages, so that tests of bfc update need
// no network.
package updatetest

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/admSla99/BeforeCode/internal/update"
)

// Release is one fake release with one archive.
type Release struct {
	Tag    string // for example v0.2.0
	GOOS   string // runtime.GOOS when empty
	GOARCH string // runtime.GOARCH when empty
	Binary []byte // the bfc binary in the archive

	BadChecksum    bool // checksums.txt names a wrong sum for the archive
	NoChecksumLine bool // checksums.txt lacks the archive's line
	NoArchive      bool // the archive is missing from the release

	// Desktop is the bfc-desktop binary of the Desktop archive, with
	// Binary as its bfc; no Desktop archive when nil, or on a platform
	// without a Desktop download.
	Desktop            []byte
	DesktopBadChecksum bool // checksums-desktop.txt names a wrong sum
	NoDesktopArchive   bool // checksums-desktop.txt is there, the archive is not
	NoDesktopLine      bool // checksums-desktop.txt lacks the archive's line

	// Failing are the assets of the release, by file name, that the server
	// answers with 500 Internal Server Error.
	Failing []string
}

// Server is a fake release server. Its URL is the base URL bfc update
// takes, standing in for https://github.com/admSla99/BeforeCode.
type Server struct {
	URL string

	t        testing.TB
	mu       sync.Mutex
	latest   string
	assets   map[string][]byte // path under /releases/download/ -> content
	failing  map[string]bool   // paths under /releases/download/ answered with 500
	requests []string
}

// New starts a server whose /releases/latest redirects to latest (no
// redirect when latest is empty) and that serves the given releases. A
// request for any other path fails the test.
func New(t testing.TB, latest string, releases ...Release) *Server {
	t.Helper()
	s := &Server{t: t, latest: latest, assets: map[string][]byte{}, failing: map[string]bool{}}
	for _, r := range releases {
		s.add(r)
	}
	srv := httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(srv.Close)
	s.URL = srv.URL
	return s
}

func (s *Server) add(r Release) {
	goos, goarch := r.GOOS, r.GOARCH
	if goos == "" {
		goos = runtime.GOOS
	}
	if goarch == "" {
		goarch = runtime.GOARCH
	}
	for _, f := range r.Failing {
		s.failing[r.Tag+"/"+f] = true
	}
	name := update.ArchiveName(r.Tag, goos, goarch)
	archive := Archive(s.t, goos, r.Binary)
	sum := sha256.Sum256(archive)
	hexSum := hex.EncodeToString(sum[:])
	if r.BadChecksum {
		hexSum = strings.Repeat("0", 64)
	}
	checksums := "1111111111111111111111111111111111111111111111111111111111111111  bfc_other.tar.gz\n"
	if !r.NoChecksumLine {
		checksums += hexSum + "  " + name + "\n"
	}
	s.assets[r.Tag+"/checksums.txt"] = []byte(checksums)
	if !r.NoArchive {
		s.assets[r.Tag+"/"+name] = archive
	}
	desktop, err := update.DesktopAsset(r.Tag, goos, goarch)
	if r.Desktop == nil || err != nil {
		return
	}
	archive = DesktopArchive(s.t, goos, r.Desktop, r.Binary)
	sum = sha256.Sum256(archive)
	hexSum = hex.EncodeToString(sum[:])
	if r.DesktopBadChecksum {
		hexSum = strings.Repeat("0", 64)
	}
	checksums = "2222222222222222222222222222222222222222222222222222222222222222  bfc-desktop_other.zip\n"
	if !r.NoDesktopLine {
		checksums += hexSum + "  " + desktop + "\n"
	}
	s.assets[r.Tag+"/"+update.DesktopChecksums] = []byte(checksums)
	if !r.NoDesktopArchive {
		s.assets[r.Tag+"/"+desktop] = archive
	}
}

// DesktopArchive packs a Desktop download as the release workflow does
// (desktop/build/release/pack.sh): the app with bfc beside it, LICENSE and
// README.md; on macOS the app is the bundle bfc-desktop.app with app as
// Contents/MacOS/bfc-desktop and a symbolic link inside it.
func DesktopArchive(t testing.TB, goos string, app, bfc []byte) []byte {
	t.Helper()
	type file struct {
		name string
		data []byte
		mode int64
		link string
	}
	files := []file{{"LICENSE", []byte("Apache-2.0\n"), 0o644, ""}, {"README.md", []byte("# bfc\n"), 0o644, ""}}
	switch goos {
	case "windows":
		files = append(files, file{"bfc-desktop.exe", app, 0o755, ""}, file{"bfc.exe", bfc, 0o755, ""})
	case "darwin":
		files = append(files,
			file{"bfc-desktop.app/Contents/MacOS/bfc-desktop", app, 0o755, ""},
			file{"bfc-desktop.app/Contents/Info.plist", []byte("<plist/>\n"), 0o644, ""},
			file{"bfc-desktop.app/Contents/Resources/current", nil, 0o777, "../MacOS"},
			file{"bfc", bfc, 0o755, ""})
	default:
		files = append(files, file{"bfc-desktop", app, 0o755, ""}, file{"bfc", bfc, 0o755, ""})
	}
	var buf bytes.Buffer
	if goos == "linux" {
		gz := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gz)
		for _, f := range files {
			if err := tw.WriteHeader(&tar.Header{Name: f.name, Mode: f.mode, Size: int64(len(f.data)), Typeflag: tar.TypeReg}); err != nil {
				t.Fatal(err)
			}
			if _, err := tw.Write(f.data); err != nil {
				t.Fatal(err)
			}
		}
		if err := tw.Close(); err != nil {
			t.Fatal(err)
		}
		if err := gz.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	zw := zip.NewWriter(&buf)
	for _, f := range files {
		h := &zip.FileHeader{Name: f.name, Method: zip.Deflate}
		data := f.data
		h.SetMode(os.FileMode(f.mode)) //nolint:gosec // a file mode
		if f.link != "" {
			h.SetMode(os.ModeSymlink | 0o777)
			data = []byte(f.link)
		}
		w, err := zw.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// Archive packs binary as GoReleaser does: bfc in a .tar.gz, bfc.exe in
// a .zip for Windows, next to LICENSE and README.md.
func Archive(t testing.TB, goos string, binary []byte) []byte {
	t.Helper()
	files := []struct {
		name string
		data []byte
		mode int64
	}{{"LICENSE", []byte("Apache-2.0\n"), 0o644}, {"bfc", binary, 0o755}, {"README.md", []byte("# bfc\n"), 0o644}}
	var buf bytes.Buffer
	if goos == "windows" {
		zw := zip.NewWriter(&buf)
		for _, f := range files {
			name := f.name
			if name == "bfc" {
				name = "bfc.exe"
			}
			w, err := zw.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := w.Write(f.data); err != nil {
				t.Fatal(err)
			}
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, f := range files {
		if err := tw.WriteHeader(&tar.Header{Name: f.name, Mode: f.mode, Size: int64(len(f.data)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(f.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// Requests returns the paths requested so far, in order.
func (s *Server) Requests() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.requests...)
}

// Downloaded reports whether an archive (not checksums.txt or
// checksums-desktop.txt) was requested.
func (s *Server) Downloaded() bool {
	for _, p := range s.Requests() {
		if strings.HasPrefix(p, "/releases/download/") && !strings.HasSuffix(p, "/checksums.txt") && !strings.HasSuffix(p, "/"+update.DesktopChecksums) {
			return true
		}
	}
	return false
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.requests = append(s.requests, r.URL.Path)
	s.mu.Unlock()
	switch {
	case r.URL.Path == "/releases/latest":
		if s.latest == "" {
			http.NotFound(w, r)
			return
		}
		// The absolute URL comes from the request, not s.URL: New writes
		// s.URL after the server starts, which races with a client in
		// another process, such as curl in the install script tests.
		http.Redirect(w, r, "http://"+r.Host+"/releases/tag/"+s.latest, http.StatusFound)
	case strings.HasPrefix(r.URL.Path, "/releases/download/"):
		asset := strings.TrimPrefix(r.URL.Path, "/releases/download/")
		if s.failing[asset] {
			http.Error(w, "broken", http.StatusInternalServerError)
			return
		}
		data, ok := s.assets[asset]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(data)
	default:
		s.t.Errorf("bfc update requested %s, want only /releases/latest and /releases/download/…", r.URL.Path)
		http.NotFound(w, r)
	}
}
