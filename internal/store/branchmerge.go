package store

import (
	"context"
	"fmt"
	"strings"
)

// BranchCheckout returns the path of the checkout, the developer's or a
// worktree's, that has the local branch checked out, or "" when none has.
func (s *Store) BranchCheckout(ctx context.Context, branch string) (string, error) {
	out, err := s.git(ctx, nil, nil, "worktree", "list", "--porcelain")
	if err != nil {
		return "", err
	}
	path := ""
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimRight(line, "\r")
		switch {
		case strings.HasPrefix(line, "worktree "):
			path = strings.TrimPrefix(line, "worktree ")
		case line == "branch refs/heads/"+branch:
			return path, nil
		}
	}
	return "", nil
}

// BranchMerge is the outcome of MergeBranch.
type BranchMerge struct {
	// Commit is the plan branch's new tip; "" unless the merge happened.
	Commit string
	// Conflicts names the files both branches changed in ways that do not
	// combine; nothing was changed then.
	Conflicts []string
	// HeldBy is the path of the checkout that has the target branch checked
	// out; nothing was changed then.
	HeldBy string
}

// MergeBranch merges the local branch from into the local branch into in
// memory (git merge-tree --write-tree, commit-tree, update-ref), so that no
// working tree, index or current branch changes (ADR 0036). A branch that
// already contains from is left as it is, and one that from contains moves
// to from's tip. A checkout that holds into makes the merge wait: moving the
// branch under it would leave its index and files behind.
func (s *Store) MergeBranch(ctx context.Context, into, from, message string) (BranchMerge, error) {
	if held, err := s.BranchCheckout(ctx, into); err != nil || held != "" {
		return BranchMerge{HeldBy: held}, err
	}
	ours, err := s.gitLine(ctx, nil, nil, "rev-parse", "--verify", "refs/heads/"+into+"^{commit}")
	if err != nil {
		return BranchMerge{}, err
	}
	theirs, err := s.gitLine(ctx, nil, nil, "rev-parse", "--verify", "refs/heads/"+from+"^{commit}")
	if err != nil {
		return BranchMerge{}, err
	}
	move := func(commit string) (BranchMerge, error) {
		if commit != ours {
			if _, err := s.git(ctx, nil, nil, "update-ref", "-m", "bfc: merge "+from, "refs/heads/"+into, commit, ours); err != nil {
				return BranchMerge{}, err
			}
		}
		return BranchMerge{Commit: commit}, nil
	}
	if in, err := s.IsAncestor(ctx, theirs, ours); err != nil || in {
		return BranchMerge{Commit: ours}, err
	}
	if ff, err := s.IsAncestor(ctx, ours, theirs); err != nil {
		return BranchMerge{}, err
	} else if ff {
		return move(theirs)
	}
	tree, conflicts, err := s.mergeTrees(ctx, ours, theirs)
	if err != nil {
		return BranchMerge{}, err
	}
	if len(conflicts) > 0 {
		out := BranchMerge{}
		for _, c := range conflicts {
			out.Conflicts = append(out.Conflicts, c.Path)
		}
		return out, nil
	}
	commit, err := s.gitLine(ctx, nil, nil, "commit-tree", tree, "-p", ours, "-p", theirs, "-m", message)
	if err != nil {
		return BranchMerge{}, fmt.Errorf("committing the merge of %s into %s: %w", from, into, err)
	}
	return move(commit)
}

// PushBranch pushes the local branch to the remote and makes the remote's
// branch its upstream. It never forces.
func (s *Store) PushBranch(ctx context.Context, remote, branch string) error {
	_, err := s.git(ctx, nil, nil, "push", "--quiet", "--set-upstream", remote, "refs/heads/"+branch+":refs/heads/"+branch)
	return err
}
