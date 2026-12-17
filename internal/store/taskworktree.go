package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// TaskWorktreesDir is where bfc keeps the worktrees of Tasks, beneath the
// git common directory, so that no checkout lists them (ADR 0036).
const TaskWorktreesDir = "beforecode/worktrees"

// TaskWorktree is a worktree bfc made for one Task of a plan.
type TaskWorktree struct {
	Path    string // absolute, with forward slashes
	ShortID string
	Task    string // "T-<n>"
	Branch  string // "" for a detached HEAD
}

// TaskWorktreePath returns where the worktree of the Task goes.
func (s *Store) TaskWorktreePath(ctx context.Context, shortID, task string) (string, error) {
	common, err := s.CommonDir(ctx)
	if err != nil {
		return "", err
	}
	return filepath.ToSlash(filepath.Join(common, filepath.FromSlash(TaskWorktreesDir), shortID, task)), nil
}

var taskDir = regexp.MustCompile(`^(?i:(bfc-[0-9a-z]+))/(T-[0-9]+)$`)

// TaskWorktrees returns the worktrees bfc made, in git's order. A worktree
// of the developer's own, even one under .git, is not listed.
func (s *Store) TaskWorktrees(ctx context.Context) ([]TaskWorktree, error) {
	common, err := s.CommonDir(ctx)
	if err != nil {
		return nil, err
	}
	root := realSlash(filepath.Join(common, filepath.FromSlash(TaskWorktreesDir))) + "/"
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
		if rel, ok := strings.CutPrefix(realSlash(cur.Path)+"/", root); ok {
			if m := taskDir.FindStringSubmatch(strings.TrimSuffix(rel, "/")); m != nil {
				cur.ShortID, cur.Task = m[1], strings.ToUpper(m[2])
				all = append(all, *cur)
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

// realSlash returns path with symbolic links resolved where it exists, with
// forward slashes, so that two spellings of one place compare equal.
func realSlash(path string) string {
	if r, err := filepath.EvalSymlinks(path); err == nil {
		path = r
	}
	return filepath.ToSlash(path)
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
