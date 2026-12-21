// Package bfccli runs the bfc command line for the Desktop app. The app
// reaches plans only through bfc with --json (ADR 0008, ADR 0027): every
// call to bfc goes through this package.
package bfccli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// DefaultTimeout bounds one call to bfc.
const DefaultTimeout = 30 * time.Second

// interruptGrace is how long a cancelled Stream lets bfc end after the
// interrupt before it kills it.
const interruptGrace = 10 * time.Second

// ErrNotFound is returned when there is no bfc command to run.
var ErrNotFound = errors.New("bfc was not found next to the app or on PATH")

// Runner runs one bfc executable.
type Runner struct {
	// Path is the bfc executable.
	Path string
	// Timeout bounds each call; 0 means DefaultTimeout.
	Timeout time.Duration
	// NotFound is the error New met when it found no bfc; Run and Stream
	// return it while Path is empty.
	NotFound error
}

// New returns a Runner for the bfc next to the running executable, on
// macOS also beside its .app bundle, else the one on PATH. When there is
// none it returns ErrNotFound, naming the places it looked, and a Runner
// whose calls return that error.
func New() (*Runner, error) {
	exe, err := os.Executable()
	if err == nil {
		if resolved, rerr := filepath.EvalSymlinks(exe); rerr == nil {
			exe = resolved
		}
	} else {
		exe = ""
	}
	p, err := find(exe, runtime.GOOS, exec.LookPath)
	if err != nil {
		return &Runner{NotFound: err}, err
	}
	return &Runner{Path: p}, nil
}

// find looks for bfc in the directory of the executable exe, on macOS
// (goos "darwin") also in the directory that holds its .app bundle, then
// with lookPath. A candidate must be a regular file, and outside Windows
// executable. The error wraps ErrNotFound and names the places it looked.
func find(exe, goos string, lookPath func(string) (string, error)) (string, error) {
	name := "bfc"
	if goos == "windows" {
		name = "bfc.exe"
	}
	var dirs []string
	if exe != "" {
		dir := filepath.Dir(exe)
		dirs = append(dirs, dir)
		// bfc-desktop.app/Contents/MacOS/bfc-desktop: look beside the bundle.
		contents := filepath.Dir(dir)
		bundle := filepath.Dir(contents)
		if goos == "darwin" && filepath.Base(dir) == "MacOS" && filepath.Base(contents) == "Contents" &&
			strings.HasSuffix(bundle, ".app") {
			dirs = append(dirs, filepath.Dir(bundle))
		}
	}
	for _, dir := range dirs {
		if p := filepath.Join(dir, name); isExecutable(p) {
			return p, nil
		}
	}
	p, err := lookPath("bfc")
	if err == nil {
		return p, nil
	}
	return "", fmt.Errorf("%w: looked in %s", ErrNotFound, strings.Join(append(dirs[:len(dirs):len(dirs)], "PATH"), ", "))
}

// isExecutable says whether path is a regular file that this system can
// run: on Windows any regular file, elsewhere one with an executable bit.
// It asks the file system the process runs on, whatever goos find was given.
func isExecutable(path string) bool {
	fi, err := os.Stat(path)
	if err != nil || !fi.Mode().IsRegular() {
		return false
	}
	return runtime.GOOS == "windows" || fi.Mode().Perm()&0o111 != 0
}

// notFound is the error of a call on a Runner without a bfc.
func (r *Runner) notFound() error {
	if r != nil && r.NotFound != nil {
		return r.NotFound
	}
	return ErrNotFound
}

// Error is a bfc run that exited with an error. Its text is what bfc wrote
// to stderr, without bfc's "Error: " prefix.
type Error struct {
	Args     []string
	ExitCode int
	Stderr   string
}

func (e *Error) Error() string {
	msg := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(e.Stderr), "Error:"))
	if msg == "" {
		msg = fmt.Sprintf("bfc %s exited with code %d", strings.Join(e.Args, " "), e.ExitCode)
	}
	return msg
}

// command builds every bfc call: bfc at path with args, run in dir, and on
// Windows without a console window (hideConsole).
func command(ctx context.Context, path, dir string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = dir
	hideConsole(cmd)
	return cmd
}

// Run runs bfc with args in dir and returns its stdout. A non-zero exit
// becomes an *Error with bfc's stderr; a run past the timeout is stopped.
func (r *Runner) Run(ctx context.Context, dir string, args ...string) ([]byte, error) {
	if r == nil || r.Path == "" {
		return nil, r.notFound()
	}
	timeout := r.Timeout
	if timeout == 0 {
		timeout = DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := command(ctx, r.Path, dir, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return nil, fmt.Errorf("bfc %s took longer than %s", strings.Join(args, " "), timeout)
	}
	var exit *exec.ExitError
	switch {
	case errors.As(err, &exit):
		return nil, &Error{Args: args, ExitCode: exit.ExitCode(), Stderr: stderr.String()}
	case errors.Is(err, exec.ErrNotFound):
		return nil, fmt.Errorf("%w: %v", ErrNotFound, err)
	case err != nil:
		return nil, err
	}
	return stdout.Bytes(), nil
}

// Stream runs bfc with args in dir without a timeout, until it ends or
// ctx is cancelled, and passes each line bfc writes to stderr to line as
// it comes, up to bfc's error ("Error: …" and the lines after it). It
// returns stdout; a non-zero exit is an *Error whose text is that error,
// else all of stderr.
func (r *Runner) Stream(ctx context.Context, dir string, line func(string), args ...string) ([]byte, error) {
	if r == nil || r.Path == "" {
		return nil, r.notFound()
	}
	cmd := command(ctx, r.Path, dir, args...)
	// Cancelling interrupts bfc first: a turn of the First mate or the Grill
	// then stops the Claude Code it started, which a kill would leave
	// running. Windows has no interrupt to send; bfc is killed there.
	cmd.Cancel = func() error {
		if err := cmd.Process.Signal(os.Interrupt); err != nil {
			return cmd.Process.Kill()
		}
		time.AfterFunc(interruptGrace, func() { _ = cmd.Process.Kill() })
		return nil
	}
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	pipe, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, fmt.Errorf("%w: %v", ErrNotFound, err)
		}
		return nil, err
	}
	var errLines, all []string
	sc := bufio.NewScanner(pipe)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	inErr := false // bfc's error comes last; its lines are not passed on
	for sc.Scan() {
		l := sc.Text()
		all = append(all, l)
		inErr = inErr || strings.HasPrefix(l, "Error:")
		if inErr {
			errLines = append(errLines, l)
			continue
		}
		line(l)
	}
	err = cmd.Wait()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		text := errLines
		if len(text) == 0 {
			text = all
		}
		return nil, &Error{Args: args, ExitCode: exit.ExitCode(), Stderr: strings.Join(text, "\n")}
	}
	if err != nil {
		return nil, err
	}
	return stdout.Bytes(), nil
}

// JSON runs bfc like Run and decodes its stdout into a T.
func JSON[T any](ctx context.Context, r *Runner, dir string, args ...string) (T, error) {
	var v T
	out, err := r.Run(ctx, dir, args...)
	if err != nil {
		return v, err
	}
	if err := json.Unmarshal(out, &v); err != nil {
		return v, fmt.Errorf("bfc %s printed no valid JSON: %w", strings.Join(args, " "), err)
	}
	return v, nil
}
