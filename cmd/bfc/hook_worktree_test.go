package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// taskWorktree is a repository with an approved plan whose config exempts
// docs/, and the worktree bfc made for its Task T-1.
func taskWorktree(t *testing.T) (dir, wt string) {
	t.Helper()
	dir = newLocalRepo(t)
	short, _ := approvedTwoTasks(t, dir, "Payments")
	writeExemptConfig(t, dir)
	gitIn(t, dir, "add", ".beforecode/config.yaml")
	commit(t, dir)
	wt = filepath.FromSlash(strings.TrimSpace(mustBfc(t, dir, "worktree", "add", short, "T-1")))
	return dir, wt
}

func edit(path string) map[string]any {
	return map[string]any{"file_path": path, "old_string": "a", "new_string": "b"}
}

// Issue #218 AC-1, AC-2, AC-3: in a worktree of bfc the hook refuses an edit
// that leads outside the worktree or into its .git, also for a path that
// claude.exempt covers, and the refusal names the path, the worktree and
// what passes; paths inside pass, exempt ones included.
func TestHookInATaskWorktreeAllowsOnlyPathsInsideIt(t *testing.T) {
	t.Parallel()
	dir, wt := taskWorktree(t)
	cases := []struct {
		name, path string
		allow      bool
		want       string // in the reason
	}{
		{"a file of the worktree", filepath.Join(wt, "main.go"), true, ""},
		{"a relative file of the worktree", "main.go", true, ""},
		{"an exempt file of the worktree", filepath.Join(wt, "docs", "guide.md"), true, ""},
		{"a file of the developer's checkout", filepath.Join(dir, "main.go"), false, "outside the worktree"},
		{"an exempt file of the developer's checkout", filepath.Join(dir, "docs", "guide.md"), false, "outside the worktree"},
		{"a path with ..", filepath.Join(wt, "..", "..", "x.go"), false, "outside the worktree"},
		{"a relative path with ..", filepath.Join("..", "x.txt"), false, "outside the worktree"},
		{"the .git file", filepath.Join(wt, ".git"), false, "inside the .git"},
		{"a file under .git", filepath.Join(wt, ".git", "hooks", "pre-commit"), false, "inside the .git"},
	}
	for _, c := range cases {
		r := runHook(t, wt, "Edit", edit(c.path))
		reason, denied := r.denied(t)
		if r.err != nil || denied == c.allow {
			t.Errorf("%s: err = %v, allowed = %t, want %t (%s)", c.name, r.err, !denied, c.allow, reason)
			continue
		}
		if !denied {
			continue
		}
		for _, w := range []string{c.want, filepath.ToSlash(wt), c.path} {
			if !strings.Contains(reason, w) {
				t.Errorf("%s: reason %q lacks %q", c.name, reason, w)
			}
		}
		if !strings.Contains(reason, "can be edited") && !strings.Contains(reason, "edit files of the worktree") {
			t.Errorf("%s: reason %q does not say what passes", c.name, reason)
		}
	}
}

// Issue #218 AC-1: a link inside the worktree that leads out of it does not
// carry the edit out.
func TestHookInATaskWorktreeFollowsLinks(t *testing.T) {
	t.Parallel()
	dir, wt := taskWorktree(t)
	link := filepath.Join(wt, "escape")
	if err := os.Symlink(dir, link); err != nil {
		// Windows without the privilege for symbolic links still has junctions.
		if out, jerr := exec.Command("cmd", "/c", "mklink", "/J", link, dir).CombinedOutput(); runtime.GOOS != "windows" || jerr != nil {
			t.Skipf("cannot make a link here: %v; %s", err, out)
		}
	}

	r := runHook(t, wt, "Write", map[string]any{"file_path": filepath.Join(link, "main.go"), "content": "x"})

	if reason, denied := r.denied(t); !denied || !strings.Contains(reason, "outside the worktree") {
		t.Errorf("an edit through a link out of the worktree: denied = %t, reason = %q", denied, reason)
	}
}

// Issue #218 AC-4: outside a worktree of bfc an edit of a path that is
// elsewhere, even inside a worktree, is judged by the plan state as before.
func TestHookOutsideAWorktreeBehavesAsBefore(t *testing.T) {
	t.Parallel()
	dir, wt := taskWorktree(t)
	outside := filepath.Join(t.TempDir(), "elsewhere.txt")

	if r := runHook(t, dir, "Edit", edit(outside)); r.err != nil || r.stdout != "" {
		t.Errorf("a file outside the repository: err = %v, out = %s", r.err, r.stdout)
	}
	r := runHook(t, dir, "Edit", edit(filepath.Join(wt, "main.go")))
	reason, denied := r.denied(t)
	if !denied || !strings.Contains(reason, "bfc start <id>") || strings.Contains(reason, "outside the worktree") {
		t.Errorf("a file of a worktree edited from the checkout: denied = %t, reason = %q", denied, reason)
	}
}
