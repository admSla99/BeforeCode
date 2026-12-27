package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

// Issue #224, ADR 0037: a Task its agent cannot finish is released with a
// Handoff that names a Question to the plan author. It is Blocked: the
// runner leaves it alone and goes on with the other Tasks, and takes it up
// again, with the Handoffs and the answer, after bfc reply answers it. The
// sessions are the fake Claude Code of implementedRepo; the one of T-1 runs
// the built bfc to report that it needs a decision, as the real agent does
// (ADR 0058). No First mate ran in the clone, so nothing waits for one.

// blockedRepo is implementedRepo with two independent Tasks (after: none on
// T-2), and a session of T-1 that reports that the plan author must decide
// which format to use. Once the prompt
// carries an answer, T-1 is worked like any other Task. T-2's session first
// waits for the file go, when the test makes one, so that it stays running
// while the test answers.
func blockedRepo(t *testing.T) (dir, short string, id ulid.ULID, record, argsLog, goFile string) {
	t.Helper()
	dir, short, id, _, record = implementedRepo(t)
	doc := strings.Replace(twoTasksPlan, "- T-2: Wire the flag,", "- T-2: Wire the flag,\n  after: none", 1)
	writeRef(t, dir, "independent Task", map[string][]byte{core.PlanDir(id) + "/plan.md": []byte(doc)})
	as(t, dir, janaP)
	mustBfc(t, dir, "approve", short)
	as(t, dir, adaP)
	argsLog = filepath.Join(t.TempDir(), "args.log")
	setEnv(t, "FAKECLAUDE_ARGS_LOG", argsLog)
	goFile = filepath.Join(t.TempDir(), "go")
	bfc := "'" + filepath.ToSlash(bfcBinary(t)) + "'"
	setEnv(t, "FAKECLAUDE_EXEC", `case "$(basename "$PWD")" in
T-1) case "$FAKECLAUDE_PROMPT" in *"Answer from"*) ;; *)
  CLAUDECODE=1 `+bfc+` crew report decision -m "Which format does the export use?" || exit 1
  exit 0;; esac;;
T-2) while [ -n "$GOFILE" ] && [ ! -e "$GOFILE" ]; do sleep 0.05; done;;
esac; `+sessionScript(t, record))
	setEnv(t, "GOFILE", "")
	return dir, short, id, record, argsLog, goFile
}

// openQuestions returns the open Questions of the plan.
func openQuestionsOf(t *testing.T, dir string, id ulid.ULID) []core.Message {
	t.Helper()
	var out []core.Message
	for _, name := range strings.Fields(gitTryOut(dir, "ls-tree", "--name-only", plansRef+":"+core.PlanDir(id)+"/messages")) {
		mid := ulid.MustParseStrict(strings.TrimSuffix(name, ".md"))
		m, err := core.ParseMessage(mid, []byte(gitIn(t, dir, "show", plansRef+":"+core.PlanDir(id)+"/messages/"+name)))
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, m)
	}
	return core.OpenQuestions(out)
}

// inboxOf returns the JSON of bfc inbox --json.
func inboxOf(t *testing.T, dir string) inboxJSON {
	t.Helper()
	var in inboxJSON
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "inbox", "--json")), &in); err != nil {
		t.Fatal(err)
	}
	return in
}

// AC-1, AC-2, AC-4: the session of T-1 asks the author and releases the Task
// naming the Question; T-2 still runs to the end; the plan waits for the
// answer; the Question shows in the author's Inbox with the Task it blocks;
// a second run leaves the Blocked Task alone.
func TestRunBlockedTaskWaitsForItsAnswerAndOtherTasksGoOn(t *testing.T) {
	t.Parallel()
	dir, short, id, record, argsLog, _ := blockedRepo(t)

	out, err := bfcIn(t, dir, "run", short)

	if err != nil {
		t.Fatalf("a Blocked Task failed the run: %v\n%s", err, out)
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskPaused || got["T-2"] != core.TaskCompleted {
		t.Fatalf("Task states = %v, want T-1 Paused (Blocked) and T-2 completed\n%s", got, out)
	}
	qs := openQuestionsOf(t, dir, id)
	if len(qs) != 1 || qs[0].To[0] != "ada@example.com" {
		t.Fatalf("open Questions = %+v, want the one to the plan author", qs)
	}
	var h core.Handoff
	for _, e := range events(t, dir, id) {
		if e.Type == core.Released && e.Task == "T-1" {
			hid := ulid.MustParseStrict(e.Handoff)
			var err error
			if h, err = core.ParseHandoff(hid, []byte(gitIn(t, dir, "show", plansRef+":"+core.HandoffPath(id, hid)))); err != nil {
				t.Fatal(err)
			}
		}
	}
	if h.Task != "T-1" || h.Done || !strings.Contains(h.Note, qs[0].ID.String()) {
		t.Errorf("the Handoff = %+v, want T-1 released and naming %s", h, qs[0].ID)
	}
	if st, _ := runDirIn(t, dir).readState(short); st.State != runAsking || !strings.Contains(st.Message, "T-1") || !strings.Contains(st.Message, qs[0].ID.String()) {
		t.Errorf("run state = %+v, want asking, naming T-1 and its Question", st)
	}
	if !strings.Contains(out, "T-1 is Blocked") {
		t.Errorf("the runner did not say T-1 is Blocked:\n%s", out)
	}
	if !branchExists(t, dir, short+"-payments--T-1") || len(planFilesNamed(t, dir, short+"-payments", "T-2.txt")) != 1 {
		t.Errorf("T-1's branch must stay and T-2 must be merged")
	}

	in := inboxOf(t, dir)
	if len(in.Questions) != 1 || in.Questions[0].ID != qs[0].ID.String() || strings.Join(in.Questions[0].Blocks, ",") != "T-1" {
		t.Errorf("Inbox Questions = %+v, want the Question blocking T-1", in.Questions)
	}
	// Issue #235 AC-2, AC-3: T-1 also shows as Blocked with the first line of
	// its Handoff and the Question it waits for; T-2, which ended, does not.
	if b := in.Blocked; len(b) != 1 || b[0].Task != "T-1" || b[0].Note != "It needs a decision of the plan author: Which format does the export use?" || strings.Join(b[0].Questions, ",") != qs[0].ID.String() {
		t.Errorf("Inbox Blocked = %+v, want T-1 with its Handoff's first line and the Question", b)
	}
	if text := mustBfc(t, dir, "inbox"); !strings.Contains(text, short+"  "+qs[0].ID.String()+"  from ada@example.com (blocks T-1): Which format") ||
		!strings.Contains(text, "Blocked (1)\n  "+short+"  T-1  It needs a decision of the plan author: Which format does the export use?\n") {
		t.Errorf("bfc inbox:\n%s", text)
	}
	if prime := mustBfc(t, dir, "prime", "implement", short, "T-1"); !strings.Contains(prime, "Not answered yet") || !strings.Contains(prime, "Which format does the export use?") {
		t.Errorf("bfc prime implement does not show the open Question of T-1:\n%s", prime)
	}

	before := len(invocations(t, argsLog))
	if out, err := bfcIn(t, dir, "run", short); err != nil {
		t.Fatalf("second run: %v\n%s", err, out)
	}
	if got := len(invocations(t, argsLog)); got != before {
		t.Errorf("the second run started %d sessions on a Blocked Task, want none", got-before)
	}
	if got := claimsOf(t, dir, id)["T-1"]; got != 1 {
		t.Errorf("T-1 was claimed %d times, want once", got)
	}
	if st, _ := runDirIn(t, dir).readState(short); st.State != runAsking {
		t.Errorf("second run state = %+v, want asking", st)
	}
	if n := len(sessionDirs(t, record)); n != 1 {
		t.Errorf("sessions that finished work = %d, want only T-2's", n)
	}
}

// planFilesNamed lists the files of the plan branch with this name.
func planFilesNamed(t *testing.T, dir, branch, name string) []string {
	t.Helper()
	var out []string
	for _, f := range planFiles(t, dir, branch) {
		if f == name {
			out = append(out, f)
		}
	}
	return out
}

// AC-3 with the answer of the captain, "reply-starts": bfc reply, run by the
// author in the clone, starts the runner when none is alive; it takes T-1
// up again in its worktree with the Handoff, the Question and the answer,
// and the plan finishes.
func TestReplyStartsARunnerThatTakesTheBlockedTaskUp(t *testing.T) {
	t.Parallel()
	dir, short, id, _, argsLog, _ := blockedRepo(t)
	if out, err := bfcIn(t, dir, "run", short); err != nil {
		t.Fatalf("run: %v\n%s", err, out)
	}
	q := openQuestionsOf(t, dir, id)[0]
	t.Cleanup(func() { _, _ = bfcIn(t, dir, "run", "stop", short) })
	root := newRootCmd("dev")
	var stdout, stderr strings.Builder
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	root.SetArgs([]string{"reply", q.ID.String(), "-m", "Use JSON."})

	if err := root.ExecuteContext(binaryIn(t, dir).Context()); err != nil {
		t.Fatalf("bfc reply: %v\n%s", err, stderr.String())
	}

	if strings.TrimSpace(stdout.String()) == "" || strings.Contains(stdout.String(), "runner") {
		t.Errorf("stdout = %q, want only the ULID of the reply", stdout.String())
	}
	if !strings.Contains(stderr.String(), "The answer unblocks a Task; started a runner in the background for "+short) {
		t.Errorf("bfc reply said %q, want that it started the runner", stderr.String())
	}
	waitRunnerEnded(t, dir, id)
	var retry *invocation
	for _, r := range invocations(t, argsLog) {
		if strings.HasSuffix(filepath.ToSlash(r.dir), worktreeSuffix(short, "T-1")) {
			retry = &r
		}
	}
	for _, want := range []string{"Earlier sessions on T-1 left these Handoffs", "It needs a decision of the plan author", "Question " + q.ID.String() + ": Which format does the export use?", "Answer from ada@example.com: Use JSON."} {
		if retry == nil || !strings.Contains(retry.prompt, want) {
			t.Errorf("the new session of T-1 lacks %q: %+v", want, retry)
		}
	}
	if got := claimsOf(t, dir, id)["T-1"]; got != 2 {
		t.Errorf("T-1 was claimed %d times, want twice", got)
	}
	if st, _ := runDirIn(t, dir).readState(short); st.State != runFinished {
		t.Errorf("run state = %+v, want finished", st)
	}
}

// AC-3, AC-4: with a live runner that still works another Task, the reply
// hands it the plan and it takes the Blocked Task up at once, without
// waiting for the other Task to end.
func TestReplyWakesALiveRunnerThatStillWorksOtherTasks(t *testing.T) {
	t.Parallel()
	dir, short, id, _, _, goFile := blockedRepo(t)
	setEnv(t, "GOFILE", goFile)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := goRunner(ctx, t, dir, short)
	// A failure before the end of the test must not leave T-2's session waiting.
	t.Cleanup(func() { _ = os.WriteFile(goFile, nil, 0o600) })
	var q core.Message
	waitFor(t, "T-1 Blocked while T-2 runs", func() bool {
		if qs := openQuestionsOf(t, dir, id); len(qs) == 1 {
			q = qs[0]
			return taskStates(t, dir, id)["T-1"] == core.TaskPaused
		}
		return false
	})
	// It starts once the computer was read, and waits for the file.
	waitFor(t, "T-2 at work", func() bool { return taskStates(t, dir, id)["T-2"] == core.TaskClaimed })

	mustBfc(t, dir, "reply", q.ID.String(), "-m", "Use JSON.")

	waitFor(t, "T-1 taken up again and completed while T-2 still runs", func() bool {
		got := taskStates(t, dir, id)
		return got["T-1"] == core.TaskCompleted
	})
	if got := taskStates(t, dir, id)["T-2"]; got != core.TaskClaimed {
		t.Errorf("T-2 = %q, want it still running when T-1 ended", got)
	}
	if err := os.WriteFile(goFile, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("the runner ended with %v", err)
		}
	case <-time.After(60 * time.Second):
		t.Fatal("the runner did not end after T-2")
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskCompleted || got["T-2"] != core.TaskCompleted {
		t.Errorf("Task states = %v, want both completed", got)
	}
	if st, _ := runDirIn(t, dir).readState(short); st.State != runFinished {
		t.Errorf("run state = %+v, want finished: T-1 is no longer Blocked", st)
	}
}

// Issue #292 AC-1: a session may release its Task naming a Question that is
// answered by then (here the session plays the author too). The same run takes
// the Task up again, and once it is completed the run goes on to the Change
// review: the earlier stop of the Task no longer counts.
func TestRunFinishesAfterAStoppedTaskIsCompletedInTheSameRun(t *testing.T) {
	t.Parallel()
	dir, short, id, record, argsLog, _ := blockedRepo(t)
	bfc := "'" + filepath.ToSlash(bfcBinary(t)) + "'"
	setEnv(t, "FAKECLAUDE_EXEC", `case "$(basename "$PWD")" in
T-1) case "$FAKECLAUDE_PROMPT" in *"Answer from"*) ;; *)
  q=$(CLAUDECODE=1 `+bfc+` ask `+short+` --to ada@example.com --ref plan.md -m "Which format does the export use?") || exit 1
  CLAUDECODE= `+bfc+` reply "$q" --verbatim -m "Use JSON." || exit 1
  BFC_RUN= CLAUDECODE=1 `+bfc+` handoff `+short+` T-1 -m "Stopped: the commit was denied.

## Questions
$q" || exit 1
  exit 0;; esac;;
esac; `+sessionScript(t, record))

	out, err := bfcIn(t, dir, "run", short)

	if err != nil {
		t.Fatalf("run: %v\n%s", err, out)
	}
	if got := claimsOf(t, dir, id)["T-1"]; got != 2 {
		t.Fatalf("T-1 was claimed %d times, want twice\n%s", got, out)
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskCompleted || got["T-2"] != core.TaskCompleted {
		t.Fatalf("Task states = %v, want both completed\n%s", got, out)
	}
	if st, _ := runDirIn(t, dir).readState(short); st.State != runFinished {
		t.Errorf("run state = %+v, want finished", st)
	}
	if got := changeReviews(t, argsLog); got != 1 {
		t.Errorf("the run started %d Change reviews, want one\n%s", got, out)
	}
}

// Issue #292 AC-1: a person may also complete the stopped Task, by hand in its
// worktree, while the runner works another Task. The runner merges its branch,
// unless the person did, and the earlier stop of the Task no longer counts.
func TestRunFinishesAfterAPersonCompletesAStoppedTask(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name                           string
		paused, merged, broken, locked bool
	}{
		{name: "Blocked"},
		{name: "Paused without a Question", paused: true},
		{name: "Blocked, merged by the person", merged: true},
		{name: "Paused, but its branch cannot be merged", paused: true, broken: true},
		{name: "Blocked, but its worktree cannot be removed", locked: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			personCompletesStoppedTask(t, c.paused, c.merged, c.broken, c.locked)
		})
	}
}

// personCompletesStoppedTask is one case of the test above. In a broken one
// git fails in the worktree of T-1, and the run must fail instead of going on
// to a pull request that lacks the Task. In a locked one only removing the
// worktree fails, after the merge, and the run goes on.
func personCompletesStoppedTask(t *testing.T, paused, merged, broken, locked bool) {
	dir, short, id, record, argsLog, goFile := blockedRepo(t)
	setEnv(t, "GOFILE", goFile)
	stop := "T-1 is Blocked"
	if paused {
		stop = "T-1 is Paused"
		setEnv(t, "FAKECLAUDE_EXEC", pausingScript(t, short, record))
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := goRunner(ctx, t, dir, short)
	t.Cleanup(func() { _ = os.WriteFile(goFile, nil, 0o600) })
	log := filepath.Join(runDirIn(t, dir).plan(short), "T-1.log")
	waitFor(t, "the runner to say "+stop, func() bool {
		b, _ := os.ReadFile(log)
		return strings.Contains(string(b), stop)
	})

	var wt string
	for _, line := range strings.Split(gitIn(t, dir, "worktree", "list", "--porcelain"), "\n") {
		if p, ok := strings.CutPrefix(line, "worktree "); ok && strings.HasSuffix(p, worktreeSuffix(short, "T-1")) {
			wt = p
		}
	}
	if wt == "" {
		t.Fatal("the worktree of T-1 is gone")
	}
	mustBfc(t, dir, "claim", short, "T-1")
	if err := os.WriteFile(filepath.Join(wt, "T-1.txt"), []byte("by hand\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitIn(t, wt, "add", "T-1.txt")
	gitIn(t, wt, "commit", "-qm", "work on T-1 by hand")
	mustBfc(t, dir, "handoff", short, "T-1", "--done", "--no-checks", "fixture has no code", "-m", "Done by hand.")
	if merged {
		gitIn(t, dir, "branch", "-f", short+"-payments", short+"-payments--T-1")
		mustBfc(t, dir, "worktree", "remove", short, "T-1")
	}
	if locked {
		gitIn(t, dir, "worktree", "lock", wt)
	}
	if broken {
		if err := os.WriteFile(filepath.Join(wt, ".git"), []byte("broken\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// It starts once the computer was read, and waits for the file.
	waitFor(t, "T-2 at work", func() bool { return taskStates(t, dir, id)["T-2"] == core.TaskClaimed })
	if err := os.WriteFile(goFile, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	select {
	case err := <-done:
		if (err != nil) != (broken || locked) {
			t.Errorf("the runner ended with %v", err)
		}
	case <-time.After(60 * time.Second):
		t.Fatal("the runner did not end after T-2")
	}
	if broken {
		if st, _ := runDirIn(t, dir).readState(short); st.State != runFailed || !strings.Contains(st.Message, "T-1 is completed but not merged") {
			t.Errorf("run state = %+v, want failed, naming T-1", st)
		}
		if got := changeReviews(t, argsLog); got != 0 {
			t.Errorf("the run started %d Change reviews without the work of T-1, want none", got)
		}
		return
	}
	if len(planFilesNamed(t, dir, short+"-payments", "T-1.txt")) != 1 {
		t.Error("the branch of T-1 is not merged into the plan branch")
	}
	if st, _ := runDirIn(t, dir).readState(short); st.State != runFinished {
		t.Errorf("run state = %+v, want finished", st)
	}
	if got := changeReviews(t, argsLog); got != 1 {
		t.Errorf("the run started %d Change reviews, want one", got)
	}
}

// changeReviews counts the sessions that reviewed the change, which
// invocations leaves out.
func changeReviews(t *testing.T, argsLog string) int {
	t.Helper()
	return strings.Count(readFile(t, argsLog), "\nYou review the change")
}

// pausingScript is the sessions of blockedRepo, but T-1 is released without a
// Question.
func pausingScript(t *testing.T, short, record string) string {
	t.Helper()
	return `case "$(basename "$PWD")" in
T-1) BFC_RUN= CLAUDECODE=1 '` + filepath.ToSlash(bfcBinary(t)) + `' handoff ` + short + ` T-1 -m "Stopped: a check fails." || exit 1
  exit 0;;
T-2) while [ ! -e "$GOFILE" ]; do sleep 0.05; done;;
esac; ` + sessionScript(t, record)
}

// Issue #292 AC-3: a Task that stopped and was not completed ends the run in
// its own state, also when another Task completed after it.
func TestRunKeepsTheStopOfATaskWhenAnotherCompletesLater(t *testing.T) {
	t.Parallel()
	dir, short, id, record, argsLog, goFile := blockedRepo(t)
	setEnv(t, "GOFILE", goFile)
	setEnv(t, "FAKECLAUDE_EXEC", pausingScript(t, short, record))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := goRunner(ctx, t, dir, short)
	t.Cleanup(func() { _ = os.WriteFile(goFile, nil, 0o600) })
	log := filepath.Join(runDirIn(t, dir).plan(short), "T-1.log")
	waitFor(t, "the runner to see T-1 Paused", func() bool {
		b, _ := os.ReadFile(log)
		return strings.Contains(string(b), "T-1 is Paused")
	})
	// It starts once the computer was read, and waits for the file.
	waitFor(t, "T-2 at work", func() bool { return taskStates(t, dir, id)["T-2"] == core.TaskClaimed })

	if err := os.WriteFile(goFile, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	select {
	case err := <-done:
		if err != nil {
			t.Errorf("the runner ended with %v", err)
		}
	case <-time.After(60 * time.Second):
		t.Fatal("the runner did not end after T-2")
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskPaused || got["T-2"] != core.TaskCompleted {
		t.Errorf("Task states = %v, want T-1 Paused and T-2 completed", got)
	}
	if st, _ := runDirIn(t, dir).readState(short); st.State != runStopped || !strings.Contains(st.Message, "T-1 is Paused") {
		t.Errorf("run state = %+v, want stopped, naming T-1", st)
	}
	if got := changeReviews(t, argsLog); got != 0 {
		t.Errorf("the run started %d Change reviews with T-1 Paused, want none", got)
	}
}

// waitFor polls until cond holds.
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// ADR 0037: a live runner is handed the plan, as with bfc run, and no
// second runner starts.
func TestReplyHandsThePlanToALiveRunner(t *testing.T) {
	t.Parallel()
	dir, short, id, _, argsLog, _ := blockedRepo(t)
	if out, err := bfcIn(t, dir, "run", short); err != nil {
		t.Fatalf("run: %v\n%s", err, out)
	}
	q := openQuestionsOf(t, dir, id)[0]
	d := runDirIn(t, dir)
	live, _, err := d.acquire(4242, staleAfter)
	if err != nil || live == nil {
		t.Fatalf("acquire: %v", err)
	}
	before := len(invocations(t, argsLog))

	out, err := bfcIn(t, dir, "reply", q.ID.String(), "-m", "Use JSON.")

	if err != nil || !strings.Contains(out, "handed "+short+" to the runner of this clone (process 4242") {
		t.Fatalf("bfc reply: %v\n%s", err, out)
	}
	if got := d.queued(); len(got) != 1 || got[0] != short {
		t.Errorf("queue = %v, want [%s]", got, short)
	}
	if len(invocations(t, argsLog)) != before {
		t.Error("bfc reply ran a session itself")
	}
}

// The reply of a person starts nothing when it is not the answer that lets a
// Task go on: inside an agent (bfc run refuses there), to a Question no
// Handoff names, while a second open Question still blocks the Task.
func TestReplyStartsNoRunnerWhenNoTaskGoesOn(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		setup func(t *testing.T, dir, short string, id ulid.ULID, q core.Message) (reply core.Message, agent bool)
	}{
		{"inside an agent", func(t *testing.T, dir, short string, id ulid.ULID, q core.Message) (core.Message, bool) {
			return q, true
		}},
		{"a Question no Handoff names", func(t *testing.T, dir, short string, id ulid.ULID, q core.Message) (core.Message, bool) {
			other := strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ada@example.com", "-m", "Unrelated?"))
			return core.Message{ID: ulid.MustParseStrict(other)}, false
		}},
		{"a second open Question names the Task too", func(t *testing.T, dir, short string, id ulid.ULID, q core.Message) (core.Message, bool) {
			second := strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ada@example.com", "-m", "And the encoding?"))
			handoffNaming(t, dir, id, "T-1", q.ID.String(), second)
			return q, false
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir, short, id, _, _, _ := blockedRepo(t)
			if out, err := bfcIn(t, dir, "run", short); err != nil {
				t.Fatalf("run: %v\n%s", err, out)
			}
			q := openQuestionsOf(t, dir, id)[0]
			reply, agent := c.setup(t, dir, short, id, q)
			if agent {
				setEnv(t, agentEnv, "1")
			}
			root := newRootCmd("dev")
			var stderr strings.Builder
			root.SetOut(&stderr)
			root.SetErr(&stderr)
			root.SetArgs([]string{"reply", reply.ID.String(), "--verbatim", "-m", "Use JSON."})

			if err := root.ExecuteContext(binaryIn(t, dir).Context()); err != nil {
				t.Fatalf("bfc reply: %v\n%s", err, stderr.String())
			}

			d := runDirIn(t, dir)
			if _, err := os.Stat(d.runnerLog()); err == nil {
				t.Errorf("a runner was started:\n%s", readFile(t, d.runnerLog()))
			}
			if _, alive, _ := d.readLock(staleAfter); alive || len(d.queued()) != 0 || strings.Contains(stderr.String(), "runner") {
				t.Errorf("the reply handed over or started a runner: %q", stderr.String())
			}
		})
	}
}

// A reply from a clone that did not run the plan writes the answer and says
// where bfc run takes the Task up: a runner there would build it from a
// branch that lacks the commits and merges of the clone that ran the plan.
func TestReplyInAnotherCloneStartsNoRunner(t *testing.T) {
	t.Parallel()
	dir, short, id, _, _, _ := blockedRepo(t)
	if out, err := bfcIn(t, dir, "run", short); err != nil {
		t.Fatalf("run: %v\n%s", err, out)
	}
	q := openQuestionsOf(t, dir, id)[0]

	other := filepath.Join(t.TempDir(), "other")
	gitIn(t, filepath.Dir(other), "clone", "-q", filepath.ToSlash(dir), other)
	gitIn(t, other, "fetch", "-q", filepath.ToSlash(dir), plansRef+":"+plansRef)
	as(t, other, adaP)
	root := newRootCmd("dev")
	var out strings.Builder
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs([]string{"reply", q.ID.String(), "--verbatim", "-m", "Use JSON."})
	if err := root.ExecuteContext(binaryIn(t, other).Context()); err != nil {
		t.Fatalf("bfc reply: %v\n%s", err, out.String())
	}

	if want := "bfc run " + short + " in the clone that ran the plan takes it up"; !strings.Contains(out.String(), want) {
		t.Errorf("output lacks %q:\n%s", want, out.String())
	}
	d := runDirIn(t, other)
	if _, err := os.Stat(d.runnerLog()); err == nil {
		t.Errorf("a runner was started in the other clone:\n%s", readFile(t, d.runnerLog()))
	}
	if _, alive, _ := d.readLock(staleAfter); alive || len(d.queued()) != 0 {
		t.Error("the reply handed the plan to a runner in the other clone")
	}
	if got := openQuestionsOf(t, other, id); len(got) != 0 {
		t.Errorf("the answer was not written: %d open Questions", len(got))
	}
}

// handoffNaming writes a new Handoff for the Task that names the Questions,
// as a second session would: it claims the Task and releases it again.
func handoffNaming(t *testing.T, dir string, id ulid.ULID, task string, questions ...string) {
	t.Helper()
	mustBfc(t, dir, "claim", task)
	mustBfc(t, dir, "handoff", task, "-m", "Stopped again.\n\n## Questions\n"+strings.Join(questions, "\n"))
}

// A reply that lands as the run ends is not lost: the plan was handed over
// after its last look at the Blocked Tasks. Any other hand-over of a plan the
// runner just worked is dropped.
func TestAnsweredWhileEnding(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name   string
		state  string
		queued bool
		want   bool
	}{
		{"asking and handed over again", runAsking, true, true},
		{"asking, nothing handed over", runAsking, false, false},
		{"failed and handed over again", runFailed, true, false},
		{"finished and handed over again", runFinished, true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			d := runDir(filepath.Join(t.TempDir(), "run"))
			if err := d.writeState(planState{ShortID: "bfc-aaaa", State: c.state}); err != nil {
				t.Fatal(err)
			}
			if c.queued {
				if err := d.handOver("bfc-aaaa"); err != nil {
					t.Fatal(err)
				}
			}
			if got := answeredWhileEnding(d, "bfc-aaaa"); got != c.want {
				t.Errorf("answeredWhileEnding = %v, want %v", got, c.want)
			}
		})
	}
}

// pausedOnQuestion leaves T-1 Blocked: it was claimed, a Question to the plan
// author was asked, and the Task was released with a Handoff naming it. The
// runner is not involved; T-2 is independent and still open.
func pausedOnQuestion(t *testing.T) (dir, short string, id ulid.ULID, question string) {
	t.Helper()
	dir, short, id, _, _, _ = blockedRepo(t)
	mustBfc(t, dir, "claim", short, "T-1")
	question = strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ada@example.com", "-m", "Which format does the export use?"))
	mustBfc(t, dir, "handoff", short, "T-1", "-m", "Stopped.\n\n## Questions\n"+question)
	return dir, short, id, question
}

// Issue #224: the Task that bfc claim without a Task would take, bfc prime
// implement's next Task, bfc ready and bfc worktree add leave out a Blocked
// Task, so that a pasted agent goes on with an independent one; naming the
// Task still claims it.
func TestNextTaskLeavesOutABlockedTask(t *testing.T) {
	t.Parallel()
	dir, short, _, question := pausedOnQuestion(t)

	if out := mustBfc(t, dir, "ready", short); strings.Contains(out, "T-1") || !strings.Contains(out, "T-2") {
		t.Errorf("bfc ready lists a Blocked Task or misses T-2:\n%s", out)
	}
	if out := mustBfc(t, dir, "prime", "implement", short); !strings.Contains(out, "## Task T-2") || strings.Contains(out, "## Task T-1") {
		t.Errorf("bfc prime implement does not choose T-2:\n%s", out)
	}
	wt := strings.TrimSpace(mustBfc(t, dir, "worktree", "add", short))
	if filepath.Base(wt) != "T-2" {
		t.Errorf("bfc worktree add made %s, want the worktree of T-2", wt)
	}
	if out := mustBfc(t, dir, "claim", short, "--json"); !strings.Contains(out, `"task": "T-2"`) {
		t.Errorf("bfc claim without a Task:\n%s", out)
	}
	mustBfc(t, dir, "handoff", short, "T-2", "--done", "--no-checks", "fixture has no code", "-m", "Done.")
	if out, err := bfcIn(t, dir, "claim", short); err == nil || !strings.Contains(out, "that is not Blocked") {
		t.Errorf("only a Blocked Task is left: %v\n%s", err, out)
	}
	if out := mustBfc(t, dir, "prime", "implement", short); !strings.Contains(out, "or Blocked") {
		t.Errorf("bfc prime implement does not say the rest is Blocked:\n%s", out)
	}
	if out := mustBfc(t, dir, "ready", short); strings.Contains(out, "T-1") {
		t.Errorf("bfc ready lists a Blocked Task:\n%s", out)
	}

	mustBfc(t, dir, "claim", short, "T-1")
	mustBfc(t, dir, "handoff", short, "T-1", "-m", "Still stopped.\n\n## Questions\n"+question)
	mustBfc(t, dir, "reply", question, "--verbatim", "-m", "Use JSON.")
	if out := mustBfc(t, dir, "ready", short); !strings.Contains(out, "T-1") {
		t.Errorf("an answered Task is not ready again:\n%s", out)
	}
}
