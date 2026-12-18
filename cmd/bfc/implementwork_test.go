package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/tui"
)

// Issue #217, ADR 0036: i works every open or Paused Task in a worktree of
// its own and merges its commits into the plan branch in memory.

// sessionScript is what the fake Claude Code does as the session of a Task:
// inside a Task's worktree it appends to a file named for the directory,
// commits it and records where it ran. Anywhere else, such as the last
// session in the developer's checkout, it only records.
func sessionScript(record string) string {
	return `case "$PWD" in */worktrees/*) n=$(basename "$PWD"); echo run >> "$n.txt"; git add "$n.txt"; git commit -qm "work on $n"; esac; echo "$PWD" >> '` + filepath.ToSlash(record) + `'`
}

// implementedRepo is implementRepo with a commit, as bfc worktree add needs
// one, and the fake sessions of sessionScript. It returns the file that
// records where each session ran.
func implementedRepo(t *testing.T) (dir, short string, id ulid.ULID, argsFile, record string) {
	t.Helper()
	dir, short, id, argsFile = implementRepo(t)
	record = filepath.Join(t.TempDir(), "sessions")
	setEnv(t, "FAKECLAUDE_EXEC", sessionScript(record))
	return dir, short, id, argsFile, record
}

// checkoutOf is everything a run must leave alone in the developer's
// checkout: the branch, the commit, the index and the working tree.
func checkoutOf(t *testing.T, dir string) string {
	t.Helper()
	return strings.Join([]string{
		gitIn(t, dir, "rev-parse", "HEAD"),
		gitTryOut(dir, "symbolic-ref", "--short", "HEAD"),
		gitIn(t, dir, "ls-files", "-s"),
		gitIn(t, dir, "status", "--porcelain", "--untracked-files=all"),
	}, "\n--\n")
}

func gitTryOut(dir string, args ...string) string {
	out, _ := gitTry(dir, args...)
	return strings.TrimSpace(out)
}

// sessionDirs returns the directories the sessions ran in, in order.
func sessionDirs(t *testing.T, record string) []string {
	t.Helper()
	data, err := os.ReadFile(record)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(data))
}

// taskStates returns the state of each Task of the plan by Task ID.
func taskStates(t *testing.T, dir string, id ulid.ULID) map[string]core.TaskState {
	t.Helper()
	out := map[string]core.TaskState{}
	for _, e := range events(t, dir, id) {
		switch e.Type {
		case core.Claimed:
			out[e.Task] = core.TaskClaimed
		case core.Released:
			out[e.Task] = core.TaskPaused
		case core.Completed:
			out[e.Task] = core.TaskCompleted
		}
	}
	return out
}

// planFiles lists the files of the plan branch.
func planFiles(t *testing.T, dir, branch string) []string {
	t.Helper()
	return strings.Fields(gitIn(t, dir, "ls-tree", "-r", "--name-only", branch))
}

// prepareAndRun prepares the run and runs it to its end.
func prepareAndRun(t *testing.T, dir, short string) (tui.ImplementRun, tui.ImplementEvent) {
	t.Helper()
	im := implementIn(t, dir)
	r, err := im.Prepare(context.Background(), short)
	if err != nil {
		t.Fatal(err)
	}
	got := runImplement(t, im, r)
	if len(got) != 1 {
		t.Fatalf("events = %+v, want one", got)
	}
	return r, got[0]
}

// AC-1, AC-2, AC-4: the run claims each Task in the order of plan.md, runs
// Claude Code in the worktree of the Task with the permissions the
// confirmation lists, merges the Task's commits into the plan branch, removes
// the worktree and its branch, hands the Task off as completed, keeps the log
// in the git directory, and leaves the developer's checkout, index and
// branch as they were.
func TestImplementRunWorksEachTaskInItsWorktreeAndMergesIt(t *testing.T) {
	t.Parallel()
	dir, short, id, argsFile, record := implementedRepo(t)
	plan := short + "-payments"
	writeFile(t, filepath.Join(dir, "mine.txt"), "staged work of the developer\n")
	gitIn(t, dir, "add", "mine.txt")
	writeFile(t, filepath.Join(dir, "notes.txt"), "untracked\n")
	before := checkoutOf(t, dir)

	r, ev := prepareAndRun(t, dir, short)

	if ev.Err != nil {
		t.Fatalf("the run failed: %v", ev.Err)
	}
	if got := checkoutOf(t, dir); got != before {
		t.Errorf("the run changed the developer's checkout:\n%s\n--- was ---\n%s", got, before)
	}
	dirs := sessionDirs(t, record)
	if len(dirs) != 2 || !strings.HasSuffix(dirs[0], worktreeSuffix(short, "T-1")) || !strings.HasSuffix(dirs[1], worktreeSuffix(short, "T-2")) {
		t.Errorf("the sessions ran in %q, want the worktrees of T-1 then T-2", dirs)
	}
	files := planFiles(t, dir, plan)
	if !slices.Contains(files, "T-1.txt") || !slices.Contains(files, "T-2.txt") {
		t.Errorf("the plan branch has %q, want the files of both Tasks", files)
	}
	if got := mustBfc(t, dir, "worktree", "list"); !strings.Contains(got, "no worktrees of bfc") {
		t.Errorf("worktrees are left:\n%s", got)
	}
	if got := gitIn(t, dir, "branch", "--list", "*--T-*"); got != "" {
		t.Errorf("Task branches are left: %s", got)
	}
	states := taskStates(t, dir, id)
	if states["T-1"] != core.TaskCompleted || states["T-2"] != core.TaskCompleted {
		t.Errorf("Task states = %v, want both completed", states)
	}
	if _, h := handoffOf(t, dir, id); h.Task != "T-2" || !h.Done || h.Agent != "claude-code" || h.Note != "hi" {
		t.Errorf("the last Handoff = %+v, want T-2 done by claude-code with the session's answer", h)
	}
	for _, want := range []string{"claimed T-1", "T-1 merged into " + plan, "T-2 merged into " + plan, "Sync is off"} {
		if !strings.Contains(ev.Result, want) {
			t.Errorf("the result lacks %q:\n%s", want, ev.Result)
		}
	}
	log := readFile(t, r.Log)
	if !strings.Contains(log, `"kind":"bfc"`) || !strings.Contains(log, `"kind":"result"`) || !strings.HasPrefix(filepath.ToSlash(r.Log), gitIn(t, dir, "rev-parse", "--absolute-git-dir")) {
		t.Errorf("log %s:\n%s", r.Log, log)
	}

	// The last session, T-2's: where it ran and what it may use.
	opts, prompt := claudeArgs(t, argsFile)
	if want := taskPrompt(short, "T-2", plan+"--T-2", plan); prompt != want {
		t.Errorf("prompt = %q, want %q", prompt, want)
	}
	if i := slices.Index(opts, "--allowedTools"); i < 0 || !slices.Equal(opts[i+1:i+1+len(implementTools)], implementTools) {
		t.Errorf("allowed tools = %q, want %q", opts, implementTools)
	}
	if first, _, _ := strings.Cut(readFile(t, argsFile), "\n"); !strings.HasSuffix(filepath.ToSlash(first), worktreeSuffix(short, "T-2")) {
		t.Errorf("claude ran in %s, want the worktree of T-2", first)
	}
}

// AC-3: Prepare names the worktrees and the branch the Tasks are merged
// into, whether or not the plan is the Current plan, creates nothing and
// switches nothing.
func TestImplementPrepareNamesTheWorktreesAndTheBranch(t *testing.T) {
	t.Parallel()
	dir, short, id, _ := implementRepo(t)
	head := gitIn(t, dir, "symbolic-ref", "--short", "HEAD")
	im := implementIn(t, dir)

	r, err := im.Prepare(context.Background(), short)
	if err != nil {
		t.Fatal(err)
	}
	if r.Branch != short+"-payments" || r.BranchKind != "new" {
		t.Errorf("branch %q (%q), want a new %s-payments", r.Branch, r.BranchKind, short)
	}
	if want := "/.git/beforecode/worktrees/" + short; !strings.HasSuffix(filepath.ToSlash(r.Worktrees), want) {
		t.Errorf("worktrees %q, want a directory ending in %s", r.Worktrees, want)
	}
	if r.HeldBy != "" {
		t.Errorf("held by %q on a branch that does not exist", r.HeldBy)
	}
	if got := gitIn(t, dir, "symbolic-ref", "--short", "HEAD"); got != head {
		t.Errorf("Prepare switched to %s", got)
	}
	if branches := gitIn(t, dir, "branch", "--list", "*"+short+"*"); branches != "" {
		t.Errorf("Prepare made a branch: %s", branches)
	}
	if _, err := os.Stat(r.Worktrees); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Prepare made %s: %v", r.Worktrees, err)
	}
	if got := taskStates(t, dir, id); len(got) != 0 {
		t.Errorf("Prepare claimed Tasks: %v", got)
	}

	gitIn(t, dir, "branch", "feat/"+short)
	if r, err = im.Prepare(context.Background(), short); err != nil || r.Branch != "feat/"+short || r.BranchKind != "local" {
		t.Errorf("a local branch: %q (%q), %v", r.Branch, r.BranchKind, err)
	}

	setEnv(t, agentEnv, "1")
	if _, err := implementIn(t, dir).Prepare(context.Background(), short); !errors.Is(err, core.ErrGateForPeople) {
		t.Errorf("inside an agent: %v", err)
	}
}

// ADR 0036: a Task that conflicts with the plan branch is released with a
// Handoff that names the files; its worktree and branch stay, the plan
// branch is not touched, and the run ends before the next Task.
func TestImplementRunReleasesAConflictingTaskWithItsFiles(t *testing.T) {
	t.Parallel()
	dir, short, id, _, record := implementedRepo(t)
	plan := short + "-payments"
	idx := filepath.ToSlash(filepath.Join(t.TempDir(), "index"))
	// The session commits shared.txt; meanwhile the plan branch gets another
	// shared.txt, as a teammate's merge would.
	setEnv(t, "FAKECLAUDE_EXEC", `echo task > shared.txt; git add shared.txt; git commit -qm task; export GIT_INDEX_FILE='`+idx+`'; git read-tree refs/heads/`+plan+`; `+
		`b=$(echo other | git hash-object -w --stdin); git update-index --add --cacheinfo 100644,$b,shared.txt; tree=$(git write-tree); `+
		`c=$(git commit-tree $tree -p refs/heads/`+plan+` -m other); git update-ref refs/heads/`+plan+` $c; echo "$PWD" >> '`+filepath.ToSlash(record)+`'`)
	before := checkoutOf(t, dir)

	_, ev := prepareAndRun(t, dir, short)

	if ev.Err != nil {
		t.Fatalf("the run failed: %v", ev.Err)
	}
	if got := gitIn(t, dir, "log", "-1", "--format=%s", plan); got != "other" {
		t.Errorf("the plan branch is at %q, want the other commit untouched", got)
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskPaused || got["T-2"] != "" {
		t.Errorf("Task states = %v, want T-1 Paused and T-2 untouched", got)
	}
	if _, h := handoffOf(t, dir, id); h.Task != "T-1" || h.Done || !strings.Contains(h.Note, "shared.txt") || !strings.Contains(h.Note, "git merge "+plan) {
		t.Errorf("the Handoff = %+v, want T-1 released naming shared.txt", h)
	}
	if !strings.Contains(ev.Result, "T-1 conflicts with "+plan+" in shared.txt") {
		t.Errorf("the result does not name the files:\n%s", ev.Result)
	}
	if got := mustBfc(t, dir, "worktree", "list", short); !strings.Contains(got, "T-1") || !branchExists(t, dir, plan+"--T-1") {
		t.Errorf("the worktree or branch of T-1 is gone:\n%s", got)
	}
	if got := checkoutOf(t, dir); got != before {
		t.Errorf("the run changed the developer's checkout:\n%s", got)
	}
}

// ADR 0036: while a checkout holds the plan branch the merge waits: the
// Task is completed and unmerged with its worktree, the run ends and the
// result names the checkout; a later run merges it first, once the branch is
// free.
func TestImplementRunWaitsForTheCheckoutThatHoldsThePlanBranch(t *testing.T) {
	t.Parallel()
	dir, short, id, _, record := implementedRepo(t)
	plan := short + "-payments"
	mustBfc(t, dir, "start", short) // the developer is on the plan branch
	tip := gitIn(t, dir, "rev-parse", plan)
	before := checkoutOf(t, dir)

	r, ev := prepareAndRun(t, dir, short)

	if !sameDir(t, r.HeldBy, dir) {
		t.Errorf("Prepare: held by %q, want %s", r.HeldBy, dir)
	}
	if ev.Err != nil {
		t.Fatalf("the run failed: %v", ev.Err)
	}
	if want := "T-1 is completed but not merged: "; !strings.Contains(ev.Result, want) || !strings.Contains(ev.Result, plan+" checked out") {
		t.Errorf("the result does not say which checkout holds %s:\n%s", plan, ev.Result)
	}
	if got := gitIn(t, dir, "rev-parse", plan); got != tip {
		t.Errorf("the plan branch moved from %s to %s under the checkout", tip, got)
	}
	if got := checkoutOf(t, dir); got != before {
		t.Errorf("the run changed the developer's checkout:\n%s", got)
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskCompleted || got["T-2"] != "" {
		t.Errorf("Task states = %v, want T-1 completed and T-2 untouched", got)
	}
	if len(sessionDirs(t, record)) != 1 {
		t.Errorf("sessions ran in %q, want only T-1's", sessionDirs(t, record))
	}

	gitIn(t, dir, "switch", "-q", "--detach")
	_, ev = prepareAndRun(t, dir, short)

	if ev.Err != nil || !strings.Contains(ev.Result, "T-1 merged into "+plan) || !strings.Contains(ev.Result, "T-2 merged into "+plan) {
		t.Errorf("the next run: %v\n%s", ev.Err, ev.Result)
	}
	if files := planFiles(t, dir, plan); !slices.Contains(files, "T-1.txt") || !slices.Contains(files, "T-2.txt") {
		t.Errorf("the plan branch has %q, want both Tasks", files)
	}
	if len(sessionDirs(t, record)) != 2 {
		t.Errorf("sessions ran in %q: the merged T-1 ran again", sessionDirs(t, record))
	}
}

// ADR 0036: a session that fails releases its Task with a Handoff that says
// why, keeps the worktree, and ends the run with the error; the next run
// continues in the same worktree.
func TestImplementRunKeepsThePausedTaskWorktreeAndContinuesThere(t *testing.T) {
	t.Parallel()
	dir, short, id, _, record := implementedRepo(t)
	plan := short + "-payments"
	setEnv(t, "FAKECLAUDE_FIXTURE", "")
	setEnv(t, "FAKECLAUDE_STDERR", "no credits left")
	setEnv(t, "FAKECLAUDE_EXIT", "1")

	r, ev := prepareAndRun(t, dir, short)

	if ev.Err == nil || !strings.Contains(ev.Err.Error(), "no credits left") {
		t.Fatalf("the run's error = %v, want the session's", ev.Err)
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskPaused || got["T-2"] != "" {
		t.Errorf("Task states = %v, want T-1 Paused and T-2 untouched", got)
	}
	if _, h := handoffOf(t, dir, id); h.Done || !strings.Contains(h.Note, "no credits left") {
		t.Errorf("the Handoff = %+v, want the error as the reason", h)
	}
	if !branchExists(t, dir, plan+"--T-1") || !strings.Contains(mustBfc(t, dir, "worktree", "list"), "T-1") {
		t.Error("the worktree of the Paused Task is gone")
	}
	if !strings.Contains(readFile(t, r.Log), "no credits left") {
		t.Error("the log lacks the error")
	}

	setEnv(t, "FAKECLAUDE_FIXTURE", claudeFixture("hello.jsonl"))
	setEnv(t, "FAKECLAUDE_STDERR", "")
	setEnv(t, "FAKECLAUDE_EXIT", "0")
	_, ev = prepareAndRun(t, dir, short)

	if ev.Err != nil || !strings.Contains(ev.Result, "T-2 merged into "+plan) {
		t.Fatalf("the next run: %v\n%s", ev.Err, ev.Result)
	}
	dirs := sessionDirs(t, record)
	if len(dirs) != 3 || dirs[0] != dirs[1] {
		t.Errorf("sessions ran in %q, want T-1 twice in the same worktree, then T-2", dirs)
	}
}

// ADR 0036: a session that commits nothing has nothing to merge: its Task
// is Paused with a Handoff that says so, not completed.
func TestImplementRunPausesATaskWithoutCommits(t *testing.T) {
	t.Parallel()
	dir, short, id, _, record := implementedRepo(t)
	setEnv(t, "FAKECLAUDE_EXEC", `echo "$PWD" >> '`+filepath.ToSlash(record)+`'`)

	_, ev := prepareAndRun(t, dir, short)

	if ev.Err != nil || !strings.Contains(ev.Result, "T-1 is Paused: its session made no commit") {
		t.Errorf("the run: %v\n%s", ev.Err, ev.Result)
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskPaused || got["T-2"] != "" {
		t.Errorf("Task states = %v, want T-1 Paused and T-2 untouched", got)
	}
}

// ADR 0021, ADR 0036: with a remote, bfc pushes the plan branch after the
// last Task and one more session opens the pull request, in the developer's
// checkout, with only the tools to find or open it.
func TestImplementRunPushesThePlanBranchAndOpensThePullRequest(t *testing.T) {
	t.Parallel()
	ana, _, bare := twoClones(t)
	commit(t, ana)
	gitIn(t, ana, "push", "-q", "origin", "HEAD")
	short, _ := approvedTwoTasks(t, ana, "Payments")
	mustBfc(t, ana, "push")
	plan := short + "-payments"
	writeFile(t, filepath.Join(ana, ".beforecode", "config.yaml"),
		"version: 3\napproval:\n  required_approvals: 1\nsync:\n  enabled: true\n  remote: origin\nclaude:\n  command: '"+fakeClaude(t)+"'\n")
	argsFile := filepath.Join(t.TempDir(), "args")
	record := filepath.Join(t.TempDir(), "sessions")
	setEnv(t, "FAKECLAUDE_ARGS", argsFile)
	setEnv(t, "FAKECLAUDE_FIXTURE", claudeFixture("hello.jsonl"))
	setEnv(t, "FAKECLAUDE_EXEC", sessionScript(record))
	before := checkoutOf(t, ana)

	_, ev := prepareAndRun(t, ana, short)

	if ev.Err != nil {
		t.Fatalf("the run failed: %v", ev.Err)
	}
	if got, want := gitIn(t, bare, "rev-parse", "refs/heads/"+plan), gitIn(t, ana, "rev-parse", plan); got != want {
		t.Errorf("the remote's %s is at %s, want the merged plan branch %s", plan, got, want)
	}
	if got := gitIn(t, ana, "config", "branch."+plan+".remote"); got != "origin" {
		t.Errorf("the plan branch tracks %q, want origin", got)
	}
	if dirs := sessionDirs(t, record); len(dirs) != 3 || !strings.HasSuffix(dirs[0], worktreeSuffix(short, "T-1")) || !strings.HasSuffix(dirs[1], worktreeSuffix(short, "T-2")) {
		t.Errorf("sessions ran in %q, want the worktrees of T-1 and T-2, then the checkout", dirs)
	}
	opts, prompt := claudeArgs(t, argsFile)
	if want := pullRequestPrompt(short, plan); prompt != want {
		t.Errorf("the last session's prompt = %q, want the pull request's", prompt)
	}
	if i := slices.Index(opts, "--allowedTools"); i < 0 || !slices.Equal(opts[i+1:i+1+len(pullRequestTools)], pullRequestTools) {
		t.Errorf("the last session's tools = %q, want %q", opts, pullRequestTools)
	}
	if first, _, _ := strings.Cut(readFile(t, argsFile), "\n"); !sameDir(t, strings.TrimPrefix(first, "dir="), ana) {
		t.Errorf("the last session ran in %s, want the checkout %s", first, ana)
	}
	if lines := strings.Split(ev.Result, "\n"); lines[len(lines)-1] != "hi" || !strings.Contains(ev.Result, "pushed "+plan+" to origin") {
		t.Errorf("the result does not end with the pull request's line:\n%s", ev.Result)
	}
	if got := checkoutOf(t, ana); got != before {
		t.Errorf("the run changed the developer's checkout:\n%s", got)
	}
}

// ADR 0020: cancelling a run that has claimed a Task releases the Task
// with a Handoff that says it was stopped, and keeps its worktree.
func TestImplementRunCancelledReleasesTheClaim(t *testing.T) {
	t.Parallel()
	dir, short, id, argsFile := implementRepo(t)
	setEnv(t, "FAKECLAUDE_HANG", "1")
	im := implementIn(t, dir)
	r, err := im.Prepare(context.Background(), short)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	ch, err := im.Run(ctx, r)
	if err != nil {
		t.Fatal(err)
	}
	waitForFile(t, argsFile)
	cancel()
	for range ch {
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskPaused {
		t.Errorf("Task states = %v, want T-1 Paused", got)
	}
	if !strings.Contains(mustBfc(t, dir, "worktree", "list"), "T-1") {
		t.Error("the worktree is gone")
	}
}

// waitForFile waits until the fake Claude Code has written its arguments,
// which it does first, before it runs and hangs.
func waitForFile(t *testing.T, path string) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		if _, err := os.Stat(path); err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("claude did not start")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// ADR 0039, ADR 0045: bfc writes the completing Handoff of a Task of i, and
// its Evidence is the readings the session made with bfc evidence run in the
// Task's worktree; a session without one completes its Task with the reason
// "the session recorded no reading", since it cannot pass --no-checks.
func TestImplementRunRecordsTheEvidenceOfEachSession(t *testing.T) {
	t.Parallel()
	dir, short, id, _, record := implementedRepo(t)
	script := `case "$PWD" in */T-1) '` + filepath.ToSlash(bfcBinary(t)) + `' evidence run -- git status >/dev/null; esac; ` + sessionScript(record)
	setEnv(t, "FAKECLAUDE_EXEC", script)

	if _, ev := prepareAndRun(t, dir, short); ev.Err != nil {
		t.Fatalf("the run failed: %v", ev.Err)
	}

	handoffs := map[string]core.Handoff{}
	for _, e := range events(t, dir, id) {
		if e.Type != core.Completed {
			continue
		}
		hid := ulid.MustParseStrict(e.Handoff)
		h, err := core.ParseHandoff(hid, []byte(gitIn(t, dir, "show", plansRef+":"+core.HandoffPath(id, hid))))
		if err != nil {
			t.Fatal(err)
		}
		handoffs[e.Task] = h
	}
	t1, t2 := handoffs["T-1"].Evidence, handoffs["T-2"].Evidence
	if len(t1.Checks) != 1 || t1.Checks[0].Command != "git status" || t1.Checks[0].Result != core.CheckPassed || t1.NoChecks != "" {
		t.Errorf("T-1 Evidence = %+v, want the one reading of git status and no reason", t1)
	}
	if len(t2.Checks) != 0 || t2.NoChecks != "the session recorded no reading with bfc evidence run" {
		t.Errorf("T-2 Evidence = %+v, want no reading and the reason", t2)
	}
}
