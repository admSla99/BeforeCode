package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// WorktreesEnv names the directory that holds the worktrees of Tasks in
// place of ~/.beforecode/worktrees.
const WorktreesEnv = "BFC_WORKTREES"

// LegacyTaskWorktreesDir is where bfc kept the worktrees of Tasks before ADR
// 0048, beneath the git common directory. Claude Code refuses every write
// beneath a .git directory, so a worktree found there is moved before a
// session runs in it.
const LegacyTaskWorktreesDir = "beforecode/worktrees"

// TaskWorktree is a worktree bfc made for one Task of a plan.
type TaskWorktree struct {
	Path    string // absolute, with forward slashes
	ShortID string
	Task    string // "T-<n>"
	Branch  string // "" for a detached HEAD
}

// WorktreesRoot returns the directory beneath which the worktrees of the
// clone whose git common directory is common lie (ADR 0048):
// <base>/<name>-<hash>, where base is $BFC_WORKTREES or
// ~/.beforecode/worktrees, name is the clone's directory and hash tells
// clones of the same name apart. env holds NAME=value variables that win
// over the process's, as for Open; the later of two wins.
func WorktreesRoot(common string, env []string) (string, error) {
	base := lookup(env, WorktreesEnv)
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("no directory for the worktrees of Tasks: %w; set %s", err, WorktreesEnv)
		}
		base = filepath.Join(home, ".beforecode", "worktrees")
	}
	abs, err := filepath.Abs(base)
	if err != nil {
		return "", err
	}
	// The resolved spelling, as git and the edit hook see the place: on
	// Windows a TEMP or home such as C:\Users\RUNNER~1 is a short name.
	abs = realExisting(abs)
	real := realSlash(common)
	sum := sha256.Sum256([]byte(real))
	return filepath.ToSlash(filepath.Join(abs, cloneName(real)+"-"+hex.EncodeToString(sum[:4]))), nil
}

// cloneName is the name of the clone whose git common directory is common:
// the checkout's directory for a .git, else the bare repository's without
// .git.
func cloneName(common string) string {
	name := filepath.Base(filepath.FromSlash(common))
	if strings.EqualFold(name, ".git") {
		name = filepath.Base(filepath.Dir(filepath.FromSlash(common)))
	}
	if trimmed := strings.TrimSuffix(name, ".git"); trimmed != "" {
		name = trimmed
	}
	if name == "" || name == "." || name == string(filepath.Separator) {
		name = "repo"
	}
	return name
}

// lookup returns the value of the variable name: its last entry in env,
// else the process's.
func lookup(env []string, name string) string {
	for i := len(env) - 1; i >= 0; i-- {
		if v, ok := strings.CutPrefix(env[i], name+"="); ok {
			return v
		}
	}
	return os.Getenv(name)
}

// TaskWorktreesRoot is WorktreesRoot for this clone.
func (s *Store) TaskWorktreesRoot(ctx context.Context) (string, error) {
	common, err := s.CommonDir(ctx)
	if err != nil {
		return "", err
	}
	return WorktreesRoot(common, s.env)
}

// TaskWorktreePath returns where the worktree of the Task goes.
func (s *Store) TaskWorktreePath(ctx context.Context, shortID, task string) (string, error) {
	root, err := s.TaskWorktreesRoot(ctx)
	if err != nil {
		return "", err
	}
	return root + "/" + shortID + "/" + task, nil
}

var taskDir = regexp.MustCompile(`^(?i:(bfc-[0-9a-z]+))/(T-[0-9]+)$`)

// TaskWorktrees returns the worktrees bfc made, in git's order. A worktree
// of the developer's own, even one under .git, is not listed.
func (s *Store) TaskWorktrees(ctx context.Context) ([]TaskWorktree, error) {
	common, err := s.CommonDir(ctx)
	if err != nil {
		return nil, err
	}
	root, err := WorktreesRoot(common, s.env)
	if err != nil {
		return nil, err
	}
	roots := []string{realSlash(root) + "/", realSlash(filepath.Join(common, filepath.FromSlash(LegacyTaskWorktreesDir))) + "/"}
	out, err := s.git(ctx, nil, nil, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	var all []TaskWorktree
	var cur *TaskWorktree
	keep := func() {
		if cur == nil {
			return
		}
		for _, root := range roots {
			if rel, ok := strings.CutPrefix(realSlash(cur.Path)+"/", root); ok {
				if m := taskDir.FindStringSubmatch(strings.TrimSuffix(rel, "/")); m != nil {
					cur.ShortID, cur.Task = m[1], strings.ToUpper(m[2])
					all = append(all, *cur)
				}
				break
			}
		}
		cur = nil
	}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimRight(line, "\r")
		switch {
		case strings.HasPrefix(line, "worktree "):
			keep()
			cur = &TaskWorktree{Path: filepath.ToSlash(strings.TrimPrefix(line, "worktree "))}
		case cur != nil && strings.HasPrefix(line, "branch refs/heads/"):
			cur.Branch = strings.TrimPrefix(line, "branch refs/heads/")
		}
	}
	keep()
	return all, nil
}

// realExisting returns path with the symbolic links and short names of its
// longest existing part resolved; the base of the worktrees may not exist
// yet.
func realExisting(path string) string {
	var rest []string
	for p := filepath.Clean(path); ; {
		if r, err := filepath.EvalSymlinks(p); err == nil {
			return filepath.Join(append([]string{r}, rest...)...)
		}
		parent := filepath.Dir(p)
		if parent == p {
			return path
		}
		rest = append([]string{filepath.Base(p)}, rest...)
		p = parent
	}
}

// realSlash returns path with symbolic links resolved where it exists, with
// forward slashes, so that two spellings of one place compare equal.
func realSlash(path string) string {
	if r, err := filepath.EvalSymlinks(path); err == nil {
		path = r
	}
	return filepath.ToSlash(path)
}

// MoveLegacyTaskWorktree moves the worktree of the Task, or of the review,
// that an older bfc made beneath the git common directory to
// TaskWorktreePath, keeping its branch, commits and uncommitted changes. It
// reports whether there was one to move.
func (s *Store) MoveLegacyTaskWorktree(ctx context.Context, shortID, task string) (bool, error) {
	common, err := s.CommonDir(ctx)
	if err != nil {
		return false, err
	}
	old := filepath.Join(common, filepath.FromSlash(LegacyTaskWorktreesDir), shortID, task)
	if _, err := os.Stat(filepath.Join(old, ".git")); errors.Is(err, os.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	path, err := s.TaskWorktreePath(ctx, shortID, task)
	if err != nil {
		return false, err
	}
	// git worktree move does not make the parent of the new path.
	if err := os.MkdirAll(filepath.Dir(filepath.FromSlash(path)), 0o755); err != nil {
		return false, err
	}
	if _, err := s.git(ctx, nil, nil, "worktree", "move", old, path); err != nil {
		return false, fmt.Errorf("cannot move the worktree %s out of the git directory to %s: %w", filepath.ToSlash(old), path, err)
	}
	// The plan's directory is left empty after its last worktree moved.
	_ = os.Remove(filepath.Dir(old))
	return true, nil
}

// HasBranch reports whether the local branch exists.
func (s *Store) HasBranch(ctx context.Context, branch string) (bool, error) {
	_, _, err := s.run(ctx, nil, nil, "rev-parse", "--verify", "--quiet", "refs/heads/"+branch)
	if err == nil {
		return true, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return false, nil
	}
	return false, err
}

// CreateBranch makes the local branch at start without a checkout; it does
// not touch the working tree, the index or the current branch. A remote
// start, such as origin/feature, makes the branch track it.
func (s *Store) CreateBranch(ctx context.Context, branch, start string, track bool) error {
	args := []string{"branch", "--quiet"}
	if track {
		args = append(args, "--track")
	} else {
		args = append(args, "--no-track")
	}
	_, err := s.git(ctx, nil, nil, append(args, branch, start)...)
	return err
}

// AddTaskWorktree makes the worktree of the Task on branch, which it creates
// from base unless it exists. It changes no other checkout.
func (s *Store) AddTaskWorktree(ctx context.Context, shortID, task, branch, base string) (TaskWorktree, error) {
	path, err := s.TaskWorktreePath(ctx, shortID, task)
	if err != nil {
		return TaskWorktree{}, err
	}
	has, err := s.HasBranch(ctx, branch)
	if err != nil {
		return TaskWorktree{}, err
	}
	args := []string{"worktree", "add", "--quiet"}
	if has {
		args = append(args, path, branch)
	} else {
		args = append(args, "--no-track", "-b", branch, path, base)
	}
	if _, err := s.git(ctx, nil, nil, args...); err != nil {
		return TaskWorktree{}, err
	}
	return TaskWorktree{Path: path, ShortID: shortID, Task: task, Branch: branch}, nil
}

// HasChanges reports whether the worktree has staged, modified, deleted or
// untracked files. A worktree whose directory is gone has none.
func (s *Store) HasChanges(ctx context.Context, w TaskWorktree) (bool, error) {
	if _, err := os.Stat(w.Path); errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	out, err := s.git(ctx, nil, nil, "-C", w.Path, "status", "--porcelain", "--untracked-files=normal")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(out)) != "", nil
}

// RemoveTaskWorktree removes the worktree and deletes its branch. It
// refuses a worktree with changes, which the caller has checked, by never
// passing --force. It returns the commit the branch was at.
func (s *Store) RemoveTaskWorktree(ctx context.Context, w TaskWorktree) (tip string, err error) {
	if w.Branch != "" {
		tip, _ = s.gitLine(ctx, nil, nil, "rev-parse", "refs/heads/"+w.Branch)
	}
	if _, statErr := os.Stat(w.Path); errors.Is(statErr, os.ErrNotExist) {
		_, err = s.git(ctx, nil, nil, "worktree", "prune")
	} else {
		_, err = s.git(ctx, nil, nil, "worktree", "remove", w.Path)
	}
	if err != nil {
		return "", err
	}
	if w.Branch != "" {
		if _, err := s.git(ctx, nil, nil, "branch", "--quiet", "-D", w.Branch); err != nil {
			return tip, fmt.Errorf("removed %s, but not its branch: %w", w.Path, err)
		}
	}
	return tip, nil
}
