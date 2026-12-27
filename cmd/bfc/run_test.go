package main

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/core"
)

// Issue #222, ADR 0037: bfc run, the runner. The sessions are the fake
// Claude Code of implementedRepo; nothing here reaches a network.

// runDirIn is the runner's directory in the clone at dir.
func runDirIn(t *testing.T, dir string) runDir {
	t.Helper()
	return runDir(filepath.Join(gitIn(t, dir, "rev-parse", "--absolute-git-dir"), "beforecode", "run"))
}

// goRunner runs the runner on the plan in this process until ctx ends; the
// channel gets its error.
func goRunner(ctx context.Context, t *testing.T, dir, short string) <-chan error {
	t.Helper()
	cmd := &cobra.Command{}
	cmd.SetContext(inPlace(t, dir))
	d := runDirIn(t, dir)
	done := make(chan error, 1)
	go func() { done <- runRunner(ctx, cmd, d, short, io.Discard) }()
	return done
}

// waitSession waits until the runner has kept the session ID of the Task:
// the fake Claude Code has then printed its fixture and hangs.
func waitSession(t *testing.T, dir, short, task string) taskRecord {
	t.Helper()
	d := runDirIn(t, dir)
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if rec, ok := d.readRecord(short, task); ok && rec.Session != "" {
			return rec
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("the runner kept no session of %s", task)
	return taskRecord{}
}

// invocation is one start of the fake Claude Code, from FAKECLAUDE_ARGS_LOG.
type invocation struct {
	dir    string
	opts   []string
	prompt string
}

func invocations(t *testing.T, file string) []invocation {
	t.Helper()
	var out []invocation
	for _, block := range strings.Split(readFile(t, file), "start\n")[1:] {
		lines := strings.Split(strings.TrimRight(block, "\n"), "\n")
		i := slices.Index(lines, "--")
		if i < 0 {
			t.Fatalf("no -- in %q", lines)
		}
		inv := invocation{dir: strings.TrimPrefix(lines[0], "dir="), opts: lines[1:i], prompt: strings.Join(lines[i+1:], "\n")}
		if strings.HasPrefix(inv.prompt, "You review the change") {
			continue // the Change review has its own tests (issue #231)
		}
		out = append(out, inv)
	}
	return out
}

// claimsOf counts the Claims of each Task of the plan.
func claimsOf(t *testing.T, dir string, id ulid.ULID) map[string]int {
	t.Helper()
	out := map[string]int{}
	for _, e := range claimEvents(t, dir, id) {
		out[e.Task]++
	}
	return out
}

// interruptedRun starts the runner on a plan whose session hangs, waits for
// the session of T-1 to be kept and ends the runner as an interrupt would.
func interruptedRun(t *testing.T, dir, short string) {
	t.Helper()
	setEnv(t, "FAKECLAUDE_HANG", "1")
	ctx, cancel := context.WithCancel(context.Background())
	done := goRunner(ctx, t, dir, short)
	waitSession(t, dir, short, "T-1")
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("an interrupted runner ended without an error")
		}
	case <-time.After(20 * time.Second):
		t.Fatal("the runner did not end after the interrupt")
	}
	setEnv(t, "FAKECLAUDE_HANG", "")
}

// Words: "draft a plán v review odmietne". A draft, a plan in review and a
// run inside an agent are refused before anything is claimed or started.
func TestRunRefusesADraftAPlanInReviewAndAnAgent(t *testing.T) {
	t.Parallel()
	dir, short, _, _, record := implementedRepo(t)
	draft, draftID := newPlan(t, dir, "Refunds")
	review, reviewID := newPlan(t, dir, "Invoices")
	writeRef(t, dir, "plan", map[string][]byte{core.PlanDir(reviewID) + "/plan.md": []byte(twoTasksPlan)})
	mustBfc(t, dir, "submit", review)

	for name, short := range map[string]string{"draft": draft, "in review": review} {
		out, err := bfcIn(t, dir, "run", short)
		if err == nil || !strings.Contains(out+err.Error(), "approved or in-progress") {
			t.Errorf("%s: err %v, out %q, want a refusal", name, err, out)
		}
	}
	setEnv(t, agentEnv, "1")
	if _, err := bfcIn(t, dir, "run", short); err == nil || !strings.Contains(err.Error(), "not an agent") {
		t.Errorf("inside an agent: %v, want the Gate refusal", err)
	}
	if len(sessionDirs(t, record)) != 0 || len(claimEvents(t, dir, draftID)) != 0 {
		t.Error("a refused run started a session or claimed a Task")
	}
	if _, err := os.Stat(runDirIn(t, dir).lock()); !os.IsNotExist(err) {
		t.Errorf("a refused run left the lock: %v", err)
	}
}

// ADR 0048: a Paused Task whose worktree an older bfc made beneath .git,
// where Claude Code refuses every write, runs in a worktree moved out of it
// and completes.
func TestRunMovesALegacyWorktreeOutOfTheGitDirectory(t *testing.T) {
	t.Parallel()
	dir, short, id, _, record := implementedRepo(t)
	legacy := legacyWorktree(t, dir, short, "T-1")

	out, err := bfcIn(t, dir, "run", short)

	if err != nil {
		t.Fatalf("bfc run: %v\n%s", err, out)
	}
	// The base name of the root, not the whole path: the session reports
	// its directory with links resolved.
	want := path.Base(worktreesRootOf(t, dir)) + "/" + short + "/T-1"
	if dirs := sessionDirs(t, record); len(dirs) == 0 || !strings.HasSuffix(filepath.ToSlash(dirs[0]), want) {
		t.Errorf("sessions ran in %q, want T-1 first in %s", dirs, want)
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskCompleted {
		t.Errorf("Task states = %v, want T-1 completed", got)
	}
	if !strings.Contains(out, "moved the worktree of T-1 out of the git directory") {
		t.Errorf("the run does not say it moved the worktree:\n%s", out)
	}
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Errorf("the old worktree %s is still there: %v", legacy, err)
	}
}

// AC-1, AC-5: the runner works the Tasks in the order of plan.md, one at a
// time, a log for each Task, then releases its lock: it ends itself.
func TestRunWorksThePlanAndEndsItself(t *testing.T) {
	t.Parallel()
	dir, short, id, _, record := implementedRepo(t)
	plan := short + "-payments"

	out, err := bfcIn(t, dir, "run", short)

	if err != nil {
		t.Fatalf("bfc run: %v\n%s", err, out)
	}
	if dirs := sessionDirs(t, record); len(dirs) != 2 || !strings.HasSuffix(dirs[0], worktreeSuffix(short, "T-1")) || !strings.HasSuffix(dirs[1], worktreeSuffix(short, "T-2")) {
		t.Errorf("sessions ran in %q, want T-1 then T-2", dirs)
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskCompleted || got["T-2"] != core.TaskCompleted {
		t.Errorf("Task states = %v, want both completed", got)
	}
	if files := planFiles(t, dir, plan); !slices.Contains(files, "T-1.txt") || !slices.Contains(files, "T-2.txt") {
		t.Errorf("the plan branch has %q", files)
	}
	d := runDirIn(t, dir)
	if _, err := os.Stat(d.lock()); !os.IsNotExist(err) {
		t.Errorf("the runner left its lock: %v", err)
	}
	for _, task := range []string{"T-1", "T-2"} {
		if log := readFile(t, d.taskLog(short, task)); !strings.Contains(log, `"kind":"result"`) {
			t.Errorf("the log of %s has no session output:\n%s", task, log)
		}
	}
	if st, _ := d.readState(short); st.State != runFinished {
		t.Errorf("state = %+v, want finished", st)
	}
}

// ADR 0037: a live runner is given the plan instead of a second runner
// starting; the command ends at once and starts nothing.
func TestRunHandsThePlanToALiveRunner(t *testing.T) {
	t.Parallel()
	dir, short, id, _, record := implementedRepo(t)
	d := runDirIn(t, dir)
	live, _, err := d.acquire(4242, staleAfter)
	if err != nil || live == nil {
		t.Fatalf("acquire: %v", err)
	}

	out, err := bfcIn(t, dir, "run", short)

	if err != nil || !strings.Contains(out, "handed "+short+" to the runner of this clone (process 4242") {
		t.Fatalf("bfc run: %v\n%s", err, out)
	}
	if got := d.queued(); !slices.Equal(got, []string{short}) {
		t.Errorf("queue = %v, want [%s]", got, short)
	}
	if len(claimsOf(t, dir, id)) != 0 || len(sessionDirs(t, record)) != 0 {
		t.Error("the second command ran the plan itself")
	}
	st, err := bfcIn(t, dir, "run", "status")
	if err != nil || !strings.Contains(st, "runner: alive (process 4242)") || !strings.Contains(st, short+" waiting") {
		t.Errorf("status: %v\n%s", err, st)
	}
}

// ADR 0037: the runner works the plans handed to it, and a lock whose
// runner stopped beating is taken over.
func TestRunTakesOverAStaleLockAndWorksHandedPlans(t *testing.T) {
	t.Parallel()
	dir, short, id, _, _ := implementedRepo(t)
	other, otherID := approvedTwoTasks(t, dir, "Refunds")
	commit(t, dir)
	d := runDirIn(t, dir)
	dead, _, err := d.acquire(4243, staleAfter)
	if err != nil || dead == nil {
		t.Fatalf("acquire: %v", err)
	}
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(d.lock(), old, old); err != nil {
		t.Fatal(err)
	}
	if err := d.handOver(other); err != nil {
		t.Fatal(err)
	}

	if out, err := bfcIn(t, dir, "run", short); err != nil {
		t.Fatalf("bfc run: %v\n%s", err, out)
	}

	for name, plan := range map[string]ulid.ULID{short: id, other: otherID} {
		if got := taskStates(t, dir, plan); got["T-1"] != core.TaskCompleted || got["T-2"] != core.TaskCompleted {
			t.Errorf("%s: Task states = %v, want both completed", name, got)
		}
	}
	if q := d.queued(); len(q) != 0 {
		t.Errorf("queue = %v after the run", q)
	}
}

// A runner that lost its lock to another runner ends: its heartbeat sees a
// lock that is not its own.
func TestLockLostWhenAnotherRunnerTakesIt(t *testing.T) {
	t.Parallel()
	d := runDir(filepath.Join(t.TempDir(), "run"))
	l, _, err := d.acquire(1, staleAfter)
	if err != nil || l == nil {
		t.Fatalf("acquire: %v", err)
	}
	writeFile(t, d.lock(), `{"pid":2,"token":"someone-else","started":"2026-01-01T00:00:00Z"}`)
	lost := make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go l.beat(ctx, 10*time.Millisecond, func() { close(lost) })
	select {
	case <-lost:
	case <-time.After(5 * time.Second):
		t.Fatal("the runner did not notice that its lock was taken")
	}
	l.release()
	if _, err := os.Stat(d.lock()); err != nil {
		t.Errorf("a runner that lost the lock removed the other runner's: %v", err)
	}
}

// ADR 0037: the runner runs only the Claims it made. A Task claimed
// elsewhere blocks the plan and is reported, not run.
func TestRunDoesNotRunAClaimItDidNotMake(t *testing.T) {
	t.Parallel()
	dir, short, id, _, record := implementedRepo(t)
	mustBfc(t, dir, "claim", short, "T-1")

	out, err := bfcIn(t, dir, "run", short)

	if err != nil || !strings.Contains(out, "T-1 is claimed by") || !strings.Contains(out, "not by this runner") {
		t.Fatalf("bfc run: %v\n%s", err, out)
	}
	if len(sessionDirs(t, record)) != 0 || claimsOf(t, dir, id)["T-1"] != 1 || claimsOf(t, dir, id)["T-2"] != 0 {
		t.Errorf("sessions %q, claims %v: the runner worked on a Task of another", sessionDirs(t, record), claimsOf(t, dir, id))
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskClaimed {
		t.Errorf("Task states = %v, want T-1 still claimed", got)
	}
}

// AC-3: stopped in the middle, the runner starts again from the Plans ref,
// the session record and the worktree: `claude -p --resume` in the same
// worktree, and no Task is claimed or run twice.
func TestRunResumesAnInterruptedSessionInItsWorktree(t *testing.T) {
	t.Parallel()
	dir, short, id, _, record := implementedRepo(t)
	argsLog := filepath.Join(t.TempDir(), "args.log")
	setEnv(t, "FAKECLAUDE_ARGS_LOG", argsLog)
	interruptedRun(t, dir, short)
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskClaimed {
		t.Fatalf("Task states = %v, want T-1 still claimed after the interrupt", got)
	}

	out, err := bfcIn(t, dir, "run", short)

	if err != nil {
		t.Fatalf("bfc run: %v\n%s", err, out)
	}
	runs := invocations(t, argsLog)
	if len(runs) != 3 {
		t.Fatalf("claude started %d times, want T-1, T-1 resumed, T-2:\n%s", len(runs), readFile(t, argsLog))
	}
	i := slices.Index(runs[1].opts, "--resume")
	if i < 0 || runs[1].opts[i+1] != helloSession || runs[1].dir != runs[0].dir || !strings.HasSuffix(filepath.ToSlash(runs[1].dir), worktreeSuffix(short, "T-1")) {
		t.Errorf("the second start = %+v, want --resume %s in the worktree of the first", runs[1], helloSession)
	}
	if !strings.Contains(runs[1].prompt, "interrupted") || slices.Contains(runs[2].opts, "--resume") {
		t.Errorf("prompts: resumed %q; T-2 resumed %v", runs[1].prompt, runs[2].opts)
	}
	if c := claimsOf(t, dir, id); c["T-1"] != 1 || c["T-2"] != 1 {
		t.Errorf("claims = %v, want one Claim for each Task", c)
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskCompleted || got["T-2"] != core.TaskCompleted {
		t.Errorf("Task states = %v, want both completed", got)
	}
	if len(sessionDirs(t, record)) != 3 {
		t.Errorf("EXEC ran %d times, want 3", len(sessionDirs(t, record)))
	}
}

// AC-3: when --resume fails, the runner starts a new session in the same
// worktree and the Task still runs under its one Claim.
func TestRunStartsANewSessionWhenResumeFails(t *testing.T) {
	t.Parallel()
	dir, short, id, _, _ := implementedRepo(t)
	argsLog := filepath.Join(t.TempDir(), "args.log")
	setEnv(t, "FAKECLAUDE_ARGS_LOG", argsLog)
	interruptedRun(t, dir, short)
	setEnv(t, "FAKECLAUDE_RESUME_FIXTURE", claudeFixture("badresume.jsonl"))
	setEnv(t, "FAKECLAUDE_RESUME_STDERR", readFile(t, claudeFixture("badresume.stderr")))
	setEnv(t, "FAKECLAUDE_RESUME_EXIT", "1")

	out, err := bfcIn(t, dir, "run", short)

	if err != nil {
		t.Fatalf("bfc run: %v\n%s", err, out)
	}
	runs := invocations(t, argsLog)
	if len(runs) != 4 {
		t.Fatalf("claude started %d times, want T-1, a failed resume, a new T-1, T-2:\n%s", len(runs), readFile(t, argsLog))
	}
	if !slices.Contains(runs[1].opts, "--resume") || slices.Contains(runs[2].opts, "--resume") || runs[2].dir != runs[0].dir {
		t.Errorf("starts = %+v, want a resume, then a new session in the same worktree", runs[1:3])
	}
	if !strings.Contains(out, "could not resume it") {
		t.Errorf("the result does not say the resume failed:\n%s", out)
	}
	if c := claimsOf(t, dir, id); c["T-1"] != 1 {
		t.Errorf("claims = %v, want T-1 claimed once", c)
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskCompleted || got["T-2"] != core.TaskCompleted {
		t.Errorf("Task states = %v, want both completed", got)
	}
}

// AC-4: a session that fails releases its Task with a Handoff that names the
// failure and stops that plan; the runner reports it and still works the
// plan handed to it. The next run of the plan briefs its new session with
// the Handoffs of the Task.
func TestRunReleasesAFailedTaskStopsThePlanAndGoesOn(t *testing.T) {
	t.Parallel()
	dir, short, id, _, record := implementedRepo(t)
	other, otherID := approvedTwoTasks(t, dir, "Refunds")
	commit(t, dir)
	argsLog := filepath.Join(t.TempDir(), "args.log")
	setEnv(t, "FAKECLAUDE_ARGS_LOG", argsLog)
	setEnv(t, "FAKECLAUDE_EXEC", `case "$PWD" in *`+short+`*) echo "boom: the model is overloaded" >&2; exit 1;; esac; `+sessionScript(t, record))
	if err := runDirIn(t, dir).handOver(other); err != nil {
		t.Fatal(err)
	}

	out, err := bfcIn(t, dir, "run", short)

	if err == nil || !strings.Contains(err.Error(), "boom") || !strings.Contains(err.Error(), short) {
		t.Fatalf("the runner's error = %v, want the failure of %s", err, short)
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskPaused || got["T-2"] != "" {
		t.Errorf("Task states = %v, want T-1 Paused and T-2 untouched", got)
	}
	if _, h := handoffOf(t, dir, id); h.Done || h.Task != "T-1" || !strings.Contains(h.Note, "The session ended with an error") || !strings.Contains(h.Note, "boom") {
		t.Errorf("the Handoff = %+v, want one that names the failure", h)
	}
	if got := taskStates(t, dir, otherID); got["T-1"] != core.TaskCompleted || got["T-2"] != core.TaskCompleted {
		t.Errorf("the handed plan: %v, want both completed", got)
	}
	// Issue #235 AC-2: the failure is a Blocked item in the Inbox, with the
	// first line of its Handoff, for the person whose clone ran it.
	if in := inboxOf(t, dir); len(in.Blocked) != 1 || in.Blocked[0].ShortID != short || in.Blocked[0].Task != "T-1" ||
		!strings.HasPrefix(in.Blocked[0].Note, "The session ended with an error: ") || len(in.Blocked[0].Questions) != 0 {
		t.Errorf("Inbox Blocked = %+v, want T-1 of %s with the first line of its Handoff and no Question", in.Blocked, short)
	}
	if !strings.Contains(out, "T-1 failed") {
		t.Errorf("the runner did not report the failure:\n%s", out)
	}
	st, err := bfcIn(t, dir, "run", "status", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var status statusJSON
	if err := json.Unmarshal([]byte(st), &status); err != nil {
		t.Fatalf("status --json: %v\n%s", err, st)
	}
	states := map[string]string{}
	for _, p := range status.Plans {
		states[p.ShortID] = p.State
	}
	if states[short] != runFailed || states[other] != runFinished {
		t.Errorf("plan states = %v, want %s failed and %s finished", states, short, other)
	}

	setEnv(t, "FAKECLAUDE_EXEC", sessionScript(t, record))
	if out, err := bfcIn(t, dir, "run", short); err != nil {
		t.Fatalf("the next run: %v\n%s", err, out)
	}
	var retry *invocation
	for _, r := range invocations(t, argsLog) {
		if strings.HasSuffix(filepath.ToSlash(r.dir), worktreeSuffix(short, "T-1")) {
			retry = &r
		}
	}
	if retry == nil || !strings.Contains(retry.prompt, "Earlier sessions on T-1 left these Handoffs") || !strings.Contains(retry.prompt, "boom") {
		t.Errorf("the new session of T-1 was not briefed with its Handoff: %+v", retry)
	}
}

// Words: "bfc run stop <id> uvoľní bežiace Tasky s Handoffom, že boli
// zastavené". Stopping a plan ends its session, releases the Task with a
// Handoff that says so and keeps its worktree; a stop of another plan
// leaves it running.
func TestRunStopReleasesTheRunningTask(t *testing.T) {
	t.Parallel()
	dir, short, id, _, _ := implementedRepo(t)
	other, _ := approvedTwoTasks(t, dir, "Refunds")
	commit(t, dir)
	setEnv(t, "FAKECLAUDE_HANG", "1")
	done := goRunner(context.Background(), t, dir, short)
	waitSession(t, dir, short, "T-1")

	if out, err := bfcIn(t, dir, "run", "stop", other); err != nil || !strings.Contains(out, "0 running Tasks released") {
		t.Fatalf("stop of the other plan: %v\n%s", err, out)
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskClaimed {
		t.Fatalf("stopping %s stopped %s: %v", other, short, got)
	}
	out, err := bfcIn(t, dir, "run", "stop", short)

	if err != nil || !strings.Contains(out, "1 running Task released") {
		t.Fatalf("bfc run stop: %v\n%s", err, out)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("the runner ended with %v, want a plan that stopped cleanly", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("the runner kept working after the stop")
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskPaused || got["T-2"] != "" {
		t.Errorf("Task states = %v, want T-1 Paused and T-2 untouched", got)
	}
	if _, h := handoffOf(t, dir, id); h.Done || !strings.Contains(h.Note, "stopped with bfc run stop") {
		t.Errorf("the Handoff = %+v, want one that says it was stopped", h)
	}
	// Issue #235: a person's stop is a Paused Task, not a Blocked one.
	if in := inboxOf(t, dir); len(in.Blocked) != 0 {
		t.Errorf("Inbox Blocked = %+v, want none after a person stopped the Task", in.Blocked)
	}
	if !strings.Contains(mustBfc(t, dir, "worktree", "list"), "T-1") {
		t.Error("the worktree of the stopped Task is gone")
	}
	if st, _ := runDirIn(t, dir).readState(short); st.State != runStopped {
		t.Errorf("state = %+v, want stopped", st)
	}
}

// bfc run stop with no runner alive releases the Claim of a runner that is
// gone, so that nobody waits on a session that no longer runs.
func TestRunStopReleasesTheClaimOfARunnerThatIsGone(t *testing.T) {
	t.Parallel()
	dir, short, id, _, _ := implementedRepo(t)
	interruptedRun(t, dir, short)

	out, err := bfcIn(t, dir, "run", "stop", short)

	if err != nil || !strings.Contains(out, "1 running Task released") {
		t.Fatalf("bfc run stop: %v\n%s", err, out)
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskPaused {
		t.Errorf("Task states = %v, want T-1 Paused", got)
	}
	if _, h := handoffOf(t, dir, id); !strings.Contains(h.Note, "stopped with bfc run stop") {
		t.Errorf("the Handoff = %+v", h)
	}
	if runDirIn(t, dir).stopRequested(short) {
		t.Error("the stop request stays for a plan nobody runs")
	}
	if _, ok := runDirIn(t, dir).readRecord(short, "T-1"); ok {
		t.Error("the session record of a released Task stays")
	}
}

// Words: "bfc run status [--json] vypíše plány a Tasky". It lists each plan
// the runner knows with its Tasks, the session of the Task it runs and the
// Task's log.
func TestRunStatusListsPlansAndTasks(t *testing.T) {
	t.Parallel()
	dir, short, _, _, _ := implementedRepo(t)
	interruptedRun(t, dir, short)

	js, err := bfcIn(t, dir, "run", "status", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var st statusJSON
	if err := json.Unmarshal([]byte(js), &st); err != nil {
		t.Fatalf("%v\n%s", err, js)
	}
	if st.Runner.Alive || len(st.Plans) != 1 || st.Plans[0].ShortID != short || st.Plans[0].Title != "Payments" || len(st.Plans[0].Tasks) != 2 {
		t.Fatalf("status = %+v", st)
	}
	t1, t2 := st.Plans[0].Tasks[0], st.Plans[0].Tasks[1]
	if t1.Task != "T-1" || t1.State != "claimed" || !t1.Running || t1.Session != helloSession || !strings.HasSuffix(filepath.ToSlash(t1.Log), "/run/"+short+"/T-1.log") {
		t.Errorf("T-1 = %+v", t1)
	}
	if t2.Running || t2.State != "open" {
		t.Errorf("T-2 = %+v", t2)
	}
	text, err := bfcIn(t, dir, "run", "status")
	if err != nil || !strings.Contains(text, "runner: not running") || !strings.Contains(text, short) {
		t.Fatalf("status text: %v\n%s", err, text)
	}
	var row string
	for _, l := range strings.Split(text, "\n") {
		if strings.Contains(l, "T-1") {
			row = l
		}
	}
	if !strings.Contains(row, "claimed") || !strings.Contains(row, "running") {
		t.Errorf("the T-1 row of the status text = %q, want it claimed and running", row)
	}
}

// waitRunnerEnded waits until both Tasks of the plan are completed and the
// runner has released its lock: the process it started has ended itself.
func waitRunnerEnded(t *testing.T, dir string, id ulid.ULID) {
	t.Helper()
	d := runDirIn(t, dir)
	deadline := time.Now().Add(90 * time.Second)
	for time.Now().Before(deadline) {
		got := taskStates(t, dir, id)
		if _, err := os.Stat(d.lock()); os.IsNotExist(err) && got["T-1"] == core.TaskCompleted && got["T-2"] == core.TaskCompleted {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("the runner did not finish the plan:\n%s", readFile(t, d.runnerLog()))
}

// binaryIn is a command that runs in dir and starts the built bfc as the
// background runner.
func binaryIn(t *testing.T, dir string) *cobra.Command {
	t.Helper()
	cmd := &cobra.Command{}
	cmd.SetContext(withPlace(context.Background(), place{dir: dir, env: envOf(t), configDir: noConfigDir, executable: bfcBinary(t), room: roomIn(t)}))
	return cmd
}

// Words: "--background sa odpojí od terminálu a TUI". The runner is a
// process of its own: the command returns while its session still runs, and
// bfc run stop ends that session from outside.
func TestRunBackgroundStartsADetachedRunner(t *testing.T) {
	t.Parallel()
	dir, short, id, _, _ := implementedRepo(t)
	setEnv(t, "FAKECLAUDE_HANG", "1")
	// A failure before the stop below must not leave a detached runner whose
	// session hangs for good.
	t.Cleanup(func() { _, _ = bfcIn(t, dir, "run", "stop", short) })
	root := newRootCmd("dev")
	var out strings.Builder
	root.SetOut(&out)
	root.SetArgs([]string{"run", short, "--background"})
	returned := make(chan error, 1)
	go func() { returned <- root.ExecuteContext(binaryIn(t, dir).Context()) }()

	select {
	case err := <-returned:
		if err != nil || !strings.Contains(out.String(), "started a runner in the background for "+short) {
			t.Fatalf("bfc run --background: %v\n%s", err, out.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatal("bfc run --background waited for the plan instead of returning")
	}
	waitSession(t, dir, short, "T-1")
	if _, alive, _ := runDirIn(t, dir).readLock(staleAfter); !alive {
		t.Error("no runner is alive after the command returned")
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskClaimed {
		t.Errorf("Task states = %v, want T-1 claimed by the background runner", got)
	}
	if stop, err := bfcIn(t, dir, "run", "stop", short); err != nil || !strings.Contains(stop, "1 running Task released") {
		t.Fatalf("bfc run stop: %v\n%s", err, stop)
	}
	deadline := time.Now().Add(30 * time.Second)
	for _, alive, _ := runDirIn(t, dir).readLock(staleAfter); alive && time.Now().Before(deadline); _, alive, _ = runDirIn(t, dir).readLock(staleAfter) {
		time.Sleep(50 * time.Millisecond)
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskPaused {
		t.Errorf("Task states = %v, want T-1 Paused after the stop", got)
	}
}

// ADR 0037: i starts the runner this way, so that closing the TUI does not
// end the run, and says so.
func TestRunFromTheTUIStartsTheRunnerInTheBackground(t *testing.T) {
	t.Parallel()
	dir, short, id, _, _ := implementedRepo(t)
	im := &tuiImplement{cmd: binaryIn(t, dir)}
	r, err := im.Prepare(context.Background(), short)
	if err != nil {
		t.Fatal(err)
	}

	ch, err := im.Run(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}

	ev, ok := <-ch
	if !ok || ev.Err != nil || !strings.Contains(ev.Result, "started a runner in the background for "+short) {
		t.Fatalf("event = %+v", ev)
	}
	waitRunnerEnded(t, dir, id)
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskCompleted || got["T-2"] != core.TaskCompleted {
		t.Errorf("Task states = %v, want both completed", got)
	}
}
