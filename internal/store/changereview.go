package store

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// ReviewWorktree is the name the Change review's worktree has where a Task's
// has its ID: <worktrees root>/<Short ID>/review (ADR 0040, ADR 0048).
const ReviewWorktree = "review"

// Commit returns the commit that rev names, in full.
func (s *Store) Commit(ctx context.Context, rev string) (string, error) {
	return s.gitLine(ctx, nil, nil, "rev-parse", "--verify", rev+"^{commit}")
}

// MergeBase returns the best common ancestor of two commits.
func (s *Store) MergeBase(ctx context.Context, a, b string) (string, error) {
	return s.gitLine(ctx, nil, nil, "merge-base", a, b)
}

// BaseBranch returns the branch a plan branch is reviewed against: the
// remote's default branch when the clone knows it, else main or master,
// preferring the remote's. It returns a ref name git resolves, such as
// origin/main, and an error that says how to name another one when none of
// them exists.
func (s *Store) BaseBranch(ctx context.Context, remote string) (string, error) {
	var candidates []string
	if remote != "" {
		if head, err := s.gitLine(ctx, nil, nil, "symbolic-ref", "--quiet", "--short", "refs/remotes/"+remote+"/HEAD"); err == nil && head != "" {
			candidates = append(candidates, head)
		}
		candidates = append(candidates, remote+"/main", remote+"/master")
	}
	candidates = append(candidates, "main", "master")
	for _, c := range candidates {
		_, _, err := s.run(ctx, nil, nil, "rev-parse", "--verify", "--quiet", c+"^{commit}")
		if err == nil {
			return c, nil
		}
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			return "", err
		}
	}
	return "", fmt.Errorf("no base branch found (%s); name one with --base", strings.Join(candidates, ", "))
}
