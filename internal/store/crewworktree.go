package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// CrewWorktreesDir is where the worktrees of the Crewmates for a question lie,
// beneath WorktreesRoot (ADR 0060). No Short ID has this name.
const CrewWorktreesDir = "crew"

// crewID is the ID of a Crewmate for a question. It keeps every other name,
// such as one with a .., out of the path that RemoveCrewWorktree deletes.
var crewID = regexp.MustCompile(`^crew-[0-9a-z]{4}$`)

// IsCrewID reports whether id is the ID of a Crewmate for a question.
func IsCrewID(id string) bool { return crewID.MatchString(id) }

// CrewWorktree is the worktree of a Crewmate for a question.
type CrewWorktree struct {
	Path string // absolute, with forward slashes
	ID   string // crew-<4 characters>
}

// CrewWorktreePath returns where the worktree of the Crewmate id goes.
func (s *Store) CrewWorktreePath(ctx context.Context, id string) (string, error) {
	if !IsCrewID(id) {
		return "", fmt.Errorf("%q is not the ID of a crewmate for a question", id)
	}
	root, err := s.TaskWorktreesRoot(ctx)
	if err != nil {
		return "", err
	}
	return root + "/" + CrewWorktreesDir + "/" + id, nil
}

// CrewWorktrees returns the worktrees that bfc made for questions, in git's
// order. Those of Tasks, of a review and of the developer are not among them.
func (s *Store) CrewWorktrees(ctx context.Context) ([]CrewWorktree, error) {
	root, err := s.TaskWorktreesRoot(ctx)
	if err != nil {
		return nil, err
	}
	dir := realSlash(root) + "/" + CrewWorktreesDir + "/"
	out, err := s.git(ctx, nil, nil, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	var all []CrewWorktree
	for line := range strings.Lines(string(out)) {
		path, ok := strings.CutPrefix(strings.TrimRight(line, "\r\n"), "worktree ")
		if !ok {
			continue
		}
		if id, ok := strings.CutPrefix(realSlash(path), dir); ok && IsCrewID(id) {
			all = append(all, CrewWorktree{Path: filepath.ToSlash(path), ID: id})
		}
	}
	return all, nil
}

// AddCrewWorktree makes the worktree of the Crewmate id at the commit start,
// with a detached HEAD: it makes no branch and changes no other checkout.
func (s *Store) AddCrewWorktree(ctx context.Context, id, start string) (CrewWorktree, error) {
	path, err := s.CrewWorktreePath(ctx, id)
	if err != nil {
		return CrewWorktree{}, err
	}
	if _, err := s.git(ctx, nil, nil, "worktree", "add", "--quiet", "--detach", path, start); err != nil {
		return CrewWorktree{}, err
	}
	return CrewWorktree{Path: path, ID: id}, nil
}

// RemoveCrewWorktree removes the worktree of the Crewmate id with every change
// in it. It never removes another one: the place follows from the ID, and what
// lies there must be a worktree of this clone. One that is gone already is no
// error. After a failure, such as a file in use, it can be called again.
func (s *Store) RemoveCrewWorktree(ctx context.Context, id string) error {
	path, err := s.CrewWorktreePath(ctx, id)
	if err != nil {
		return err
	}
	all, err := s.CrewWorktrees(ctx)
	if err != nil {
		return err
	}
	registered := false
	for _, w := range all {
		registered = registered || w.ID == id
	}
	dir := filepath.FromSlash(path)
	info, err := os.Lstat(dir)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return err
	case !registered || !info.IsDir():
		return fmt.Errorf("%s is no worktree of this clone, so it is not removed", path)
	default:
		// The files go first, and only then what git knows of them: git worktree
		// remove forgets the worktree also when it could not delete a file, and
		// nothing would find the rest again.
		if err := os.RemoveAll(dir); err != nil {
			return fmt.Errorf("cannot remove %s: %w", path, err)
		}
	}
	if !registered {
		return nil
	}
	_, err = s.git(ctx, nil, nil, "worktree", "remove", "--force", path)
	return err
}
