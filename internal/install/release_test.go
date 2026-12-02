// Package install_test tests install.sh and install.ps1 at the root of the
// repository against a fake release served on a local HTTP server, so the
// tests need no network (plan bfc-7eck).
package install_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/admSla99/BeforeCode/internal/update/updatetest"
)

// release is one fake release with one archive; see updatetest.Release.
// A nil Binary becomes fakeBinary for the release's OS and tag.
type release = updatetest.Release

// fakeRelease serves the given releases like GitHub's release pages, with
// /releases/latest redirecting to /releases/tag/<latest>. Its URL is the
// BFC_BASE_URL the scripts take.
func fakeRelease(t *testing.T, latest string, releases ...release) *updatetest.Server {
	t.Helper()
	for i := range releases {
		r := &releases[i]
		if r.Binary == nil {
			goos := r.GOOS
			if goos == "" {
				goos = runtime.GOOS
			}
			r.Binary = fakeBinary(t, goos, r.Tag)
		}
	}
	return updatetest.New(t, latest, releases...)
}

// fakeBinary returns a bfc for goos whose "bfc version" prints
// "bfc <tag>": a shell script on Linux and macOS, a small Go program on a
// Windows host. A Windows binary built on another host only has to differ
// per tag, because nothing runs it there.
func fakeBinary(t *testing.T, goos, tag string) []byte {
	t.Helper()
	if goos != "windows" {
		return []byte("#!/bin/sh\necho 'bfc " + tag + "'\n")
	}
	if runtime.GOOS != "windows" {
		return []byte("MZ fake bfc.exe " + tag + "\n")
	}
	exe, err := fakeExe()
	if err != nil {
		t.Fatal(err)
	}
	return append(append([]byte(nil), exe...), []byte("\nBFCTAG="+tag+"\n")...)
}

var (
	fakeExeOnce  sync.Once
	fakeExeBytes []byte
	fakeExeErr   error
	fakeExeDir   string
)

// fakeExe builds testdata/fakebfc once per test binary.
func fakeExe() ([]byte, error) {
	fakeExeOnce.Do(func() {
		goBin, err := exec.LookPath("go")
		if err != nil {
			fakeExeErr = fmt.Errorf("build the fake bfc.exe: %w", err)
			return
		}
		fakeExeDir, err = os.MkdirTemp("", "bfc-install-test-")
		if err != nil {
			fakeExeErr = err
			return
		}
		out := filepath.Join(fakeExeDir, "fakebfc.exe")
		cmd := exec.Command(goBin, "build", "-o", out, "./testdata/fakebfc")
		if msg, err := cmd.CombinedOutput(); err != nil {
			fakeExeErr = fmt.Errorf("build the fake bfc.exe: %v\n%s", err, msg)
			return
		}
		fakeExeBytes, fakeExeErr = os.ReadFile(out)
	})
	return fakeExeBytes, fakeExeErr
}

func TestMain(m *testing.M) {
	code := m.Run()
	if fakeExeDir != "" {
		_ = os.RemoveAll(fakeExeDir)
	}
	os.Exit(code)
}

func exeName(goos string) string {
	if goos == "windows" {
		return "bfc.exe"
	}
	return "bfc"
}

func hasSh() bool {
	_, err := exec.LookPath("sh")
	return err == nil
}

// result is what a script run left: its exit code and combined output.
type result struct {
	code int
	out  string
}

// run runs name with args, with env set on top of the process's own
// environment (never t.Setenv, so tests stay parallel), and returns the
// exit code and the combined output. It fails the test when the command
// cannot start or runs longer than two minutes.
func run(t *testing.T, env map[string]string, name string, args ...string) result {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = mergeEnv(os.Environ(), env)
	// A child of the script that keeps the output open must not hang the
	// test after the script is killed.
	cmd.WaitDelay = 10 * time.Second
	out, err := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	switch {
	case err == nil:
		return result{0, string(out)}
	case ctx.Err() != nil:
		t.Fatalf("%s %v did not finish: %v\n%s", name, args, ctx.Err(), out)
	case errors.As(err, &exitErr):
		return result{exitErr.ExitCode(), string(out)}
	default:
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return result{}
}

// mergeEnv returns base with the variables in env set; an empty value
// removes the variable. Names compare without case on Windows.
func mergeEnv(base []string, env map[string]string) []string {
	same := func(a, b string) bool {
		if runtime.GOOS == "windows" {
			return strings.EqualFold(a, b)
		}
		return a == b
	}
	merged := make([]string, 0, len(base)+len(env))
	for _, kv := range base {
		name, _, _ := strings.Cut(kv, "=")
		overridden := false
		for k := range env {
			if same(name, k) {
				overridden = true
				break
			}
		}
		if !overridden {
			merged = append(merged, kv)
		}
	}
	for k, v := range env {
		if v != "" {
			merged = append(merged, k+"="+v)
		}
	}
	return merged
}
