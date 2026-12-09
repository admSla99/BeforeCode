// Package bfccli runs the bfc command line for the Desktop app. The app
// reaches plans only through bfc with --json (ADR 0008, ADR 0026): every
// call to bfc goes through this package.
package bfccli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// DefaultTimeout bounds one call to bfc.
const DefaultTimeout = 30 * time.Second

// ErrNotFound is returned when there is no bfc command to run.
var ErrNotFound = errors.New("bfc was not found on PATH")

// Runner runs one bfc executable.
type Runner struct {
	// Path is the bfc executable.
	Path string
	// Timeout bounds each call; 0 means DefaultTimeout.
	Timeout time.Duration
}

// New returns a Runner for the bfc found on PATH, or ErrNotFound.
func New() (*Runner, error) {
	p, err := exec.LookPath("bfc")
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNotFound, err)
	}
	return &Runner{Path: p}, nil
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

// Run runs bfc with args in dir and returns its stdout. A non-zero exit
// becomes an *Error with bfc's stderr; a run past the timeout is stopped.
func (r *Runner) Run(ctx context.Context, dir string, args ...string) ([]byte, error) {
	if r == nil || r.Path == "" {
		return nil, ErrNotFound
	}
	timeout := r.Timeout
	if timeout == 0 {
		timeout = DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, r.Path, args...)
	cmd.Dir = dir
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
		return nil, ErrNotFound
	}
	cmd := exec.CommandContext(ctx, r.Path, args...)
	cmd.Dir = dir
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
