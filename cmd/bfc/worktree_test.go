package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/store"
)

// worktreeSuffix ends the path the output of bfc worktree add must name: the
// worktree of the Task beneath the worktrees root of the clone (ADR 0036,
// ADR 0048).
func worktreeSuffix(short, task string) string {
	return "/" + short + "/" + task
}

// worktreesRootOf is the directory beneath which the clone dir keeps the
// worktrees of its Tasks, with forward slashes.
func worktreesRootOf(t *testing.T, dir string) string {
	t.Helper()
	common := gitIn(t, dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	root, err := store.WorktreesRoot(common, envOf(t))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// branchExists says whether the local branch exists in dir.
func branchExists(t *testing.T, dir, branch string) bool {
	t.Helper()
	return gitIn(t, dir, "branch", "--list", branch) != ""
}

// approvedWithCommit is an approved plan of two Tasks in a repository with
// one commit, and the branch bfc start would make for it.
func approvedWithCommit(t *testing.T) (dir, short, planBranch string) {
	t.Helper()
	dir = newLocalRepo(t)
	short, _ = approvedTwoTasks(t, dir, "Payments")
	commit(t, dir)
	return dir, short, short + "-payments"
}

// Issue #216 AC-1, ADR 0036: bfc worktree add makes the worktree of the Task
// on <plan branch>--T-<n> without the plan branch existing, prints only its
// path, and leaves the checkout, the index and the current branch as they
// were.
func TestWorktreeAddMakesTheWorktreeAndTouchesNoCheckout(t *testing.T) {
	t.Parallel()
	dir, short, plan := approvedWithCommit(t)
	writeFile(t, filepath.Join(dir, "mine.txt"), "uncommitted work of the developer\n")
	gitIn(t, dir, "add", "mine.txt")
	writeFile(t, filepath.Join(dir, "untracked.txt"), "x\n")
	head := gitIn(t, dir, "rev-parse", "HEAD")
	status := gitIn(t, dir, "status", "--porcelain")

	out := mustBfc(t, dir, "worktree", "add", short, "T-2")

	path := strings.TrimSpace(out)
	if !strings.HasSuffix(path, worktreeSuffix(short, "T-2")) {
		t.Fatalf("printed %q, want a path ending in %s", out, worktreeSuffix(short, "T-2"))
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("the printed path is no directory: %v", err)
	}
	if got := gitIn(t, path, "symbolic-ref", "--short", "HEAD"); got != plan+"--T-2" {
		t.Errorf("worktree branch = %s, want %s--T-2", got, plan)
	}
	if got := gitIn(t, path, "rev-parse", "HEAD"); got != head {
		t.Errorf("worktree starts at %s, want the plan branch at HEAD %s", got, head)
	}
	if !branchExists(t, dir, plan) {
		t.Errorf("the plan branch %s was not made", plan)
	}
	if got := gitIn(t, dir, "symbolic-ref", "--short", "HEAD"); got != "main" {
		t.Errorf("current branch = %s, want main", got)
	}
	if got := gitIn(t, dir, "status", "--porcelain"); got != status {
		t.Errorf("git status changed:\n%s\nwas:\n%s", got, status)
	}
}

// Issue #216 AC-1: --json names the plan, Task, branches and path.
func TestWorktreeAddJSON(t *testing.T) {
	t.Parallel()
	dir, short, plan := approvedWithCommit(t)
	var got worktreeJSON

	out := mustBfc(t, dir, "worktree", "add", short, "T-1", "--json")

	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if got.ShortID != short || got.Task != "T-1" || got.Branch != plan+"--T-1" || got.PlanBranch != plan ||
		!got.Created || !strings.HasSuffix(got.Path, worktreeSuffix(short, "T-1")) || got.Plan == "" {
		t.Errorf("worktree add --json = %+v", got)
	}
}

// ADR 0036: the Task branch grows from the branch bfc start names, which may
// be ahead of HEAD, and a later bfc start still finds one plan branch.
func TestWorktreeAddStartsFromTheBranchOfBfcStart(t *testing.T) {
	t.Parallel()
	dir, short, plan := approvedWithCommit(t)
	mustBfc(t, dir, "start", short)
	writeFile(t, filepath.Join(dir, "plan-branch.txt"), "on the plan branch\n")
	gitIn(t, dir, "add", "plan-branch.txt")
	gitIn(t, dir, "commit", "-q", "-m", "work on the plan branch")
	gitIn(t, dir, "switch", "-q", "main")

	path := strings.TrimSpace(mustBfc(t, dir, "worktree", "add", short, "T-1"))

	if _, err := os.Stat(filepath.Join(path, "plan-branch.txt")); err != nil {
		t.Errorf("the worktree lacks the commit of the plan branch: %v", err)
	}
	if n := len(strings.Fields(gitIn(t, dir, "branch", "--format=%(refname:short)", "--list", short+"-payments"))); n != 1 {
		t.Errorf("worktree add made another plan branch: %s", gitIn(t, dir, "branch"))
	}
	if out := mustBfc(t, dir, "start", short); !strings.Contains(out, "switched to "+plan) {
		t.Errorf("bfc start with a Task branch around:\n%s", out)
	}
}

// Issue #216 AC-1: without T-n it takes the Task bfc claim would take, and
// the worktree of a Paused Task is used again, not made again.
func TestWorktreeAddTakesTheNextTaskAndReusesAPausedOne(t *testing.T) {
	t.Parallel()
	dir, short, _ := approvedWithCommit(t)
	mustBfc(t, dir, "claim", short, "T-1")
	first := strings.TrimSpace(mustBfc(t, dir, "worktree", "add", short, "T-1"))
	writeFile(t, filepath.Join(first, "wip.txt"), "wip\n")
	gitIn(t, first, "add", "wip.txt")
	gitIn(t, first, "commit", "-q", "-m", "wip")
	mustStdin(t, dir, "Paused halfway.\n", "handoff", short, "T-1")

	next := strings.TrimSpace(mustBfc(t, dir, "worktree", "add", short))
	if next != first {
		t.Errorf("T-2 waits for Paused T-1; want its worktree %s reused, got %s", first, next)
	}
	var again worktreeJSON
	out := mustBfc(t, dir, "worktree", "add", short, "T-1", "--json")
	if err := json.Unmarshal([]byte(out), &again); err != nil {
		t.Fatal(err)
	}
	if again.Path != filepath.ToSlash(first) || again.Created {
		t.Errorf("a Paused Task's worktree: %+v, want %s reused", again, first)
	}
	if _, err := os.Stat(filepath.Join(first, "wip.txt")); err != nil {
		t.Errorf("the work of the Paused Task is gone: %v", err)
	}
}

// Issue #216 AC-1: it refuses what has no worktree to make.
func TestWorktreeAddRefusesWhatHasNoWorktree(t *testing.T) {
	t.Parallel()
	dir, short, _ := approvedWithCommit(t)
	mustBfc(t, dir, "claim", short, "T-1")
	mustStdin(t, dir, "Done.\n", "handoff", short, "T-1", "--done", "--no-checks", "no check ran")
	draft, _ := newPlan(t, dir, "Only a draft")

	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"worktree", "add", short, "T-1"}, "T-1 of " + short + " is completed"},
		{[]string{"worktree", "add", short, "T-9"}, "no Task T-9"},
		{[]string{"worktree", "add", short, "one"}, "not a Task ID"},
		{[]string{"worktree", "add", draft}, "approved"},
	} {
		out, err := bfcIn(t, dir, tc.args...)
		if err == nil || !strings.Contains(out+err.Error(), tc.want) {
			t.Errorf("bfc %v: %v\n%s\nwant %q", tc.args, err, out, tc.want)
		}
	}
	if got := gitIn(t, dir, "worktree", "list", "--porcelain"); strings.Count(got, "worktree ") != 1 {
		t.Errorf("a refused add left a worktree:\n%s", got)
	}
}

type listedWorktree struct {
	ShortID     string `json:"short_id"`
	Title       string `json:"title"`
	Task        string `json:"task"`
	TaskState   string `json:"task_state"`
	Branch      string `json:"branch"`
	Path        string `json:"path"`
	Uncommitted bool   `json:"uncommitted"`
}

func listWorktrees(t *testing.T, dir string, args ...string) []listedWorktree {
	t.Helper()
	var got []listedWorktree
	out := mustBfc(t, dir, append([]string{"worktree", "list", "--json"}, args...)...)
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	return got
}

// Issue #216 AC-2: list shows the worktrees bfc made with plan, Task and
// branch, and not the developer's own worktrees; an ID narrows it to a plan.
func TestWorktreeListShowsOnlyTheWorktreesOfBfc(t *testing.T) {
	t.Parallel()
	dir, short, plan := approvedWithCommit(t)
	other, _ := approvedTwoTasks(t, dir, "Other plan")
	mustBfc(t, dir, "claim", short, "T-1")
	mustBfc(t, dir, "worktree", "add", short, "T-1")
	mustBfc(t, dir, "worktree", "add", other, "T-1")
	gitIn(t, dir, "worktree", "add", "-q", "-b", "mine", filepath.Join(t.TempDir(), "bfc-abcd", "T-1"))

	got := listWorktrees(t, dir, short)

	if len(got) != 1 {
		t.Fatalf("list %s = %+v, want one worktree", short, got)
	}
	w := got[0]
	if w.ShortID != short || w.Task != "T-1" || w.Branch != plan+"--T-1" || w.Title != "Payments" || w.TaskState != "claimed" ||
		w.Uncommitted || !strings.HasSuffix(w.Path, worktreeSuffix(short, "T-1")) {
		t.Errorf("listed %+v", w)
	}
	if all := listWorktrees(t, dir); len(all) != 2 {
		t.Errorf("list = %+v, want the two worktrees of bfc and not the developer's", all)
	}
	text := mustBfc(t, dir, "worktree", "list")
	if !strings.Contains(text, plan+"--T-1") || !strings.Contains(text, "Payments") || strings.Contains(text, "bfc-abcd") {
		t.Errorf("list:\n%s", text)
	}
}

// Issue #216 AC-3: remove deletes the worktree and its branch, and refuses
// one with uncommitted changes, naming it.
func TestWorktreeRemoveDeletesTheWorktreeAndItsBranch(t *testing.T) {
	t.Parallel()
	dir, short, plan := approvedWithCommit(t)
	path := strings.TrimSpace(mustBfc(t, dir, "worktree", "add", short, "T-1"))
	writeFile(t, filepath.Join(path, "dirty.txt"), "not committed\n")

	out, err := bfcIn(t, dir, "worktree", "remove", short, "T-1")

	if err == nil || !strings.Contains(out+err.Error(), path) || !strings.Contains(err.Error(), "uncommitted changes") {
		t.Fatalf("remove of a dirty worktree: %v\n%s", err, out)
	}
	if _, err := os.Stat(path); err != nil || !branchExists(t, dir, plan+"--T-1") {
		t.Fatalf("a refused remove changed something: %v", err)
	}
	if err := os.Remove(filepath.Join(path, "dirty.txt")); err != nil {
		t.Fatal(err)
	}

	mustBfc(t, dir, "worktree", "remove", short, "T-1")

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the worktree is still there: %v", err)
	}
	if branchExists(t, dir, plan+"--T-1") {
		t.Error("the branch of the Task is still there")
	}
	if !branchExists(t, dir, plan) {
		t.Error("remove deleted the plan branch")
	}
	if out, err := bfcIn(t, dir, "worktree", "remove", short, "T-1"); err == nil || !strings.Contains(out+err.Error(), "no worktree of T-1") {
		t.Errorf("remove again: %v\n%s", err, out)
	}
}

// Issue #216 AC-3: prune removes the worktrees of done and closed plans, and
// of no other; one with uncommitted changes stays, is named, and fails the
// command.
func TestWorktreePruneRemovesThoseOfDoneAndClosedPlans(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	live, _ := approvedTwoTasks(t, dir, "Live")
	closed, _ := approvedTwoTasks(t, dir, "Closed")
	done, _ := approvedTwoTasks(t, dir, "Finished")
	dirty, _ := approvedTwoTasks(t, dir, "Dirty")
	commit(t, dir)
	paths := map[string]string{}
	for _, s := range []string{live, closed, done, dirty} {
		paths[s] = strings.TrimSpace(mustBfc(t, dir, "worktree", "add", s, "T-1"))
	}
	mustBfc(t, dir, "claim", done, "T-1")
	mustBfc(t, dir, "done", done)
	mustBfc(t, dir, "close", closed)
	mustBfc(t, dir, "close", dirty)
	writeFile(t, filepath.Join(paths[dirty], "dirty.txt"), "not committed\n")

	out, err := bfcIn(t, dir, "worktree", "prune")

	if err == nil || !strings.Contains(err.Error(), paths[dirty]) {
		t.Fatalf("prune with a dirty worktree: %v\n%s", err, out)
	}
	for s, want := range map[string]bool{live: true, closed: false, done: false, dirty: true} {
		if _, err := os.Stat(paths[s]); (err == nil) != want {
			t.Errorf("worktree of %s exists = %v, want %v", s, err == nil, want)
		}
	}
	if len(listWorktrees(t, dir)) != 2 {
		t.Errorf("worktrees left: %+v", listWorktrees(t, dir))
	}
}

// legacyWorktree makes the worktree of the Task where bfc made it before ADR
// 0048, beneath the git common directory, and returns its path.
func legacyWorktree(t *testing.T, dir, short, task string) string {
	t.Helper()
	made := strings.TrimSpace(mustBfc(t, dir, "worktree", "add", short, task))
	common := gitIn(t, dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	legacy := filepath.ToSlash(filepath.Join(common, "beforecode", "worktrees", short, task))
	if err := os.MkdirAll(filepath.Dir(legacy), 0o755); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "worktree", "move", made, legacy)
	return legacy
}

// ADR 0048: the worktree of a Task lies beneath the worktrees root of the
// clone, outside every .git directory, where Claude Code refuses to write.
func TestWorktreeAddPutsTheWorktreeOutsideTheGitDirectory(t *testing.T) {
	t.Parallel()
	dir, short, _ := approvedWithCommit(t)

	path := strings.TrimSpace(mustBfc(t, dir, "worktree", "add", short, "T-1"))

	if want := worktreesRootOf(t, dir) + "/" + short + "/T-1"; path != want {
		t.Errorf("worktree at %s, want %s", path, want)
	}
	for _, part := range strings.Split(path, "/") {
		if strings.EqualFold(part, ".git") {
			t.Errorf("worktree %s lies beneath a .git directory", path)
		}
	}
	other := newLocalRepo(t)
	if worktreesRootOf(t, other) == worktreesRootOf(t, dir) {
		t.Errorf("two clones share the worktrees root %s", worktreesRootOf(t, dir))
	}
}

// ADR 0048: a worktree an older bfc made beneath .git is listed, and bfc
// worktree add moves it out with its branch and uncommitted changes.
func TestWorktreeAddMovesALegacyWorktreeOutOfTheGitDirectory(t *testing.T) {
	t.Parallel()
	dir, short, plan := approvedWithCommit(t)
	legacy := legacyWorktree(t, dir, short, "T-1")
	writeFile(t, filepath.Join(legacy, "work.txt"), "not committed yet\n")
	if out := mustBfc(t, dir, "worktree", "list"); !strings.Contains(out, legacy) {
		t.Fatalf("bfc worktree list does not list the old worktree %s:\n%s", legacy, out)
	}

	var got worktreeJSON
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "worktree", "add", short, "T-1", "--json")), &got); err != nil {
		t.Fatal(err)
	}

	if want := worktreesRootOf(t, dir) + "/" + short + "/T-1"; got.Path != want || got.Created || got.Branch != plan+"--T-1" {
		t.Errorf("add printed %+v, want the moved worktree at %s on %s--T-1, not created", got, want, plan)
	}
	if data, err := os.ReadFile(filepath.Join(got.Path, "work.txt")); err != nil || string(data) != "not committed yet\n" {
		t.Errorf("the uncommitted file did not move along: %q, %v", data, err)
	}
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Errorf("the old worktree %s is still there: %v", legacy, err)
	}
}
