package store_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/store"
)

// crewClone is a repository with one commit, whose worktrees lie in a
// directory of the test.
func crewClone(t *testing.T) (dir string, s *store.Store, git func(args ...string) string) {
	t.Helper()
	dir = t.TempDir()
	git = func(args ...string) string {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=a", "-c", "user.email=a@example.com"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q", "-b", "main")
	git("commit", "-q", "--allow-empty", "-m", "one")
	s, err := store.Open(dir, store.WorktreesEnv+"="+t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir, s, git
}

// Plan bfc-1716 AC-2, AC-5: the worktree of a question has a detached HEAD, and
// its removal takes every change along, but no branch and no other worktree.
func TestTheWorktreeOfAQuestion(t *testing.T) {
	t.Parallel()
	dir, s, git := crewClone(t)
	ctx := t.Context()
	task, err := s.AddTaskWorktree(ctx, "bfc-7k2m", "T-1", "plan--T-1", "main")
	if err != nil {
		t.Fatal(err)
	}
	review, err := s.AddTaskWorktree(ctx, "bfc-7k2m", "review", "plan--review", "main")
	if err != nil {
		t.Fatal(err)
	}
	own := filepath.Join(t.TempDir(), "crew", "crew-ab12") // the developer's, only named alike
	git("worktree", "add", "-q", "--detach", own)
	branches := git("branch", "--list")

	w, err := s.AddCrewWorktree(ctx, "crew-ab12", "main")
	if err != nil {
		t.Fatal(err)
	}
	if got := git("branch", "--list"); got != branches {
		t.Errorf("branches = %q, want %q", got, branches)
	}
	if out, _ := exec.Command("git", "-C", w.Path, "symbolic-ref", "-q", "HEAD").Output(); len(out) != 0 {
		t.Errorf("HEAD is on %s", out)
	}
	all, err := s.CrewWorktrees(ctx)
	if err != nil || len(all) != 1 || all[0].ID != "crew-ab12" {
		t.Fatalf("CrewWorktrees = %+v, %v", all, err)
	}
	if tasks, err := s.TaskWorktrees(ctx); err != nil || slices.ContainsFunc(tasks, func(w store.TaskWorktree) bool { return strings.Contains(w.Path, "crew") }) {
		t.Errorf("TaskWorktrees = %+v, %v", tasks, err)
	}
	for _, name := range []string{"left.txt", "sub/deep.txt"} {
		path := filepath.Join(filepath.FromSlash(w.Path), filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x"), 0o400); err != nil {
			t.Fatal(err)
		}
	}
	// A link inside, as node_modules may have, does not carry the removal out.
	link := filepath.Join(filepath.FromSlash(w.Path), "link")
	if err := os.Symlink(dir, link); err != nil && runtime.GOOS == "windows" {
		if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, dir).CombinedOutput(); err != nil {
			t.Fatalf("mklink: %v\n%s", err, out)
		}
	}
	keep := filepath.Join(dir, "keep.txt")
	if err := os.WriteFile(keep, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := s.RemoveCrewWorktree(ctx, "crew-ab12"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(w.Path); !os.IsNotExist(err) {
		t.Errorf("the worktree is still there: %v", err)
	}
	if all, err := s.CrewWorktrees(ctx); err != nil || len(all) != 0 {
		t.Errorf("CrewWorktrees = %+v, %v", all, err)
	}
	for _, path := range []string{task.Path, review.Path, own, keep} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("%s is gone: %v", path, err)
		}
	}
	if got := git("branch", "--list"); strings.ReplaceAll(got, "+", " ") != strings.ReplaceAll(branches, "+", " ") {
		t.Errorf("branches = %q, want %q", got, branches)
	}
	if err := s.RemoveCrewWorktree(ctx, "crew-ab12"); err != nil {
		t.Errorf("removed twice: %v", err)
	}
}

// Plan bfc-1716 AC-5: no ID reaches anything but the worktree of a question.
func TestOnlyTheWorktreeOfAQuestionIsRemoved(t *testing.T) {
	t.Parallel()
	dir, s, _ := crewClone(t)
	ctx := t.Context()
	task, err := s.AddTaskWorktree(ctx, "bfc-7k2m", "T-1", "plan--T-1", "main")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"", ".", "..", "../bfc-7k2m/T-1", "bfc-7k2m/T-1", "T-1", "crew-ab12/..", "crew-", "crew-AB12", "crew-ab123", `..\bfc-7k2m`, dir, task.Path, "crew-ab12\n"} {
		if err := s.RemoveCrewWorktree(ctx, id); err == nil {
			t.Errorf("RemoveCrewWorktree(%q) is no error", id)
		}
		if _, err := s.AddCrewWorktree(ctx, id, "main"); err == nil {
			t.Errorf("AddCrewWorktree(%q) is no error", id)
		}
	}
	// What lies at the place of a question but is no worktree of the clone stays.
	path, err := s.CrewWorktreePath(ctx, "crew-ab12")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveCrewWorktree(ctx, "crew-ab12"); err == nil {
		t.Error("a directory that is no worktree was removed")
	}
	for _, p := range []string{task.Path, path, dir} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s is gone: %v", p, err)
		}
	}
}
