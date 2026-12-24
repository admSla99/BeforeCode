package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

// Issue #294, plan bfc-2rt2: bfc work. The rule of the phases has its table
// in internal/core/phase_test.go; these tests show that bfc work reads what
// the rule needs from a clone.

// workOf is bfc work --json in dir with more arguments.
func workOf(t *testing.T, dir string, args ...string) workJSON {
	t.Helper()
	var got workJSON
	if err := json.Unmarshal([]byte(mustBfc(t, dir, append([]string{"work", "--json"}, args...)...)), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

// planWork is the plan short in bfc work --json.
func planWork(t *testing.T, dir, short string, args ...string) workPlanJSON {
	t.Helper()
	for _, p := range workOf(t, dir, args...).Plans {
		if p.ShortID == short {
			return p
		}
	}
	t.Fatalf("bfc work lacks %s", short)
	return workPlanJSON{}
}

func stepOf(p workPlanJSON, name string) workStepJSON {
	for _, s := range p.Steps {
		if s.Step == name {
			return s
		}
	}
	return workStepJSON{}
}

// completedPlan is Ada's plan with both Tasks completed.
func completedPlan(t *testing.T) (dir, short string, id ulid.ULID) {
	t.Helper()
	dir, short, id = claimedPlan(t)
	mustBfc(t, dir, "handoff", short, "T-1", "--done", "--no-checks", "none", "-m", "Added the client.")
	mustBfc(t, dir, "claim", short, "T-2")
	mustBfc(t, dir, "handoff", short, "T-2", "--done", "--no-checks", "none", "-m", "Wired the flag.")
	return dir, short, id
}

// runState writes what a runner left about the plan, at the given time.
func runState(t *testing.T, dir string, st planState) {
	t.Helper()
	d := runDirIn(t, dir)
	if err := os.MkdirAll(d.plan(st.ShortID), 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, d.state(st.ShortID), string(data))
}

// liveRunner holds the lock of the clone as a runner that is alive does.
func liveRunner(t *testing.T, dir string) {
	t.Helper()
	d := runDirIn(t, dir)
	lock, _, err := d.acquire(1, staleAfter)
	if err != nil || lock == nil {
		t.Fatalf("acquire: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	lock.keepAlive(ctx, heartbeat, func() {})
	t.Cleanup(func() { cancel(); lock.release() })
}

// AC-1: every draft, in-review, approved and in-progress plan and the plans
// done in the last 7 days, no closed, older or invalid one; exactly the
// approved and in-progress ones have a phase, and the text says the same.
func TestWorkListsTheOpenPlansAndTheRecentlyDone(t *testing.T) {
	t.Parallel()
	dir, working, _ := claimedPlan(t)
	want := map[string]core.State{working: core.StateInProgress}
	draft, _ := newPlan(t, dir, "Refunds")
	want[draft] = core.StateDraft
	review, reviewID := newPlan(t, dir, "Invoices")
	writeRef(t, dir, "plan", map[string][]byte{core.PlanDir(reviewID) + "/plan.md": []byte(twoTasksPlan)})
	mustBfc(t, dir, "submit", review)
	want[review] = core.StateInReview
	approved, _ := approvedTwoTasks(t, dir, "Exports")
	want[approved] = core.StateApproved
	recent, _ := approvedTwoTasks(t, dir, "Imports")
	mustBfc(t, dir, "claim", recent, "T-1")
	mustBfc(t, dir, "done", recent)
	want[recent] = core.StateDone
	// Done 8 days ago, but touched today: the done counts, not the activity.
	old, oldID := approvedTwoTasks(t, dir, "Archive")
	mustBfc(t, dir, "claim", old, "T-1")
	addEvent(t, dir, oldID, core.Event{Type: core.Done, Author: adaP, At: time.Now().Add(-8 * 24 * time.Hour), PlanBlob: planBlob(t, dir, oldID)})
	closed, _ := newPlan(t, dir, "Dropped")
	mustBfc(t, dir, "close", closed)
	writeRef(t, dir, "invalid", map[string][]byte{core.PlanDir(ulid.Make()) + "/intent.md": []byte("---\ntitle: Broken\n---\n")})

	got := workOf(t, dir)

	if got.Viewer != adaP {
		t.Errorf("viewer = %+v, want Ada", got.Viewer)
	}
	text := mustBfc(t, dir, "work")
	have := map[string]core.State{}
	last := ""
	for _, p := range got.Plans {
		have[p.ShortID] = p.State
		if last != "" && p.LastActivity > last {
			t.Errorf("%s is after an older plan", p.ShortID)
		}
		last = p.LastActivity
		hasWork := core.HasWork(p.State)
		if (p.Phase != nil) != hasWork {
			t.Errorf("%s (%s): phase = %+v", p.ShortID, p.State, p.Phase)
		}
		if p.Tasks == nil || p.Steps == nil || len(p.Steps) != 0 {
			t.Errorf("%s: tasks %v, steps %v, want arrays and no step", p.ShortID, p.Tasks, p.Steps)
		}
		if !strings.Contains(text, p.ShortID+"  "+p.Title+" ("+string(p.State)) {
			t.Errorf("the text lacks %s:\n%s", p.ShortID, text)
		}
		if p.Phase == nil {
			continue
		}
		if p.Phase.Message == "" || p.Phase.WaitsOn == nil || !strings.Contains(text, p.Phase.Message) {
			t.Errorf("%s: phase = %+v, text:\n%s", p.ShortID, p.Phase, text)
		}
	}
	if len(have) != len(want) {
		t.Errorf("plans = %v, want %v", have, want)
	}
	for short, st := range want {
		if have[short] != st {
			t.Errorf("%s is %q, want %q", short, have[short], st)
		}
	}
	for _, p := range got.Plans {
		switch p.ShortID {
		case working:
			if p.Phase.Name != core.PhaseWorking || len(p.Phase.WaitsOn) != 0 || p.Phase.Command != "" {
				t.Errorf("the claimed plan: %+v", p.Phase)
			}
		case approved:
			run := "bfc run " + approved + " --background"
			if p.Phase.Name != core.PhaseReady || !slices.Equal(p.Phase.WaitsOn, []core.Person{adaP}) || p.Phase.Command != run {
				t.Errorf("the approved plan: %+v", p.Phase)
			}
			if !strings.Contains(text, "Run "+run) || !strings.Contains(text, "Waits for ada@example.com") {
				t.Errorf("the text lacks the command or whom it waits for:\n%s", text)
			}
		}
	}
}

// AC-2: each Task has its state, since when, its holder and agent, and
// exactly the Tasks of its after: rule that are not completed.
func TestWorkShowsEachTask(t *testing.T) {
	t.Parallel()
	dir, short, id := claimedPlan(t)
	claim := claimEvents(t, dir, id)[0]

	tasks := planWork(t, dir, short).Tasks

	if len(tasks) != 2 {
		t.Fatalf("tasks = %+v", tasks)
	}
	one, two := tasks[0], tasks[1]
	if one.State != core.TaskClaimed || one.Holder == nil || *one.Holder != adaP || one.Since == nil || *one.Since != claim.At.UTC().Format(time.RFC3339) || one.WaitsFor == nil || len(one.WaitsFor) != 0 {
		t.Errorf("T-1 = %+v, want claimed by Ada since %s", one, claim.At)
	}
	if two.State != core.TaskOpen || two.Holder != nil || two.Since != nil || !slices.Equal(two.WaitsFor, []string{"T-1"}) {
		t.Errorf("T-2 = %+v, want open and waiting for T-1", two)
	}
	mustBfc(t, dir, "handoff", short, "T-1", "--done", "--no-checks", "none", "-m", "Added the client.")
	setEnv(t, agentEnv, "1")
	mustBfc(t, dir, "claim", short, "T-2")
	setEnv(t, agentEnv, "")

	tasks = planWork(t, dir, short).Tasks

	if tasks[0].State != core.TaskCompleted || tasks[0].Since == nil {
		t.Errorf("T-1 = %+v, want completed", tasks[0])
	}
	if two = tasks[1]; two.State != core.TaskClaimed || two.Agent == "" || len(two.WaitsFor) != 0 {
		t.Errorf("T-2 = %+v, want claimed by an agent, waiting for nothing", two)
	}
}

// AC-3: a Question that blocks a Task comes first, also while the runner
// works another Task.
func TestWorkAsksBeforeItSaysTheRunnerWorks(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := pausedOnQuestion(t)
	liveRunner(t, dir)
	runState(t, dir, planState{ShortID: short, State: runRunning, At: time.Now()})

	p := planWork(t, dir, short).Phase

	if p.Name != core.PhaseAsking || !strings.Contains(p.Message, "T-1") || !slices.Equal(p.WaitsOn, []core.Person{adaP}) {
		t.Errorf("phase = %+v, want asking for T-1 of Ada", p)
	}
}

// AC-4, AC-7: with every Task completed the phase depends on what gh says;
// --local starts no gh.
func TestWorkAfterTheLastTask(t *testing.T) {
	t.Parallel()
	dir, short, _ := completedPlan(t)
	log := useFakeGh(t)

	p := planWork(t, dir, short).Phase
	if p.Name != core.PhaseNoPullRequest || p.Command != "bfc run "+short+" --background" {
		t.Errorf("without a pull request: %+v", p)
	}

	before := ghCalls(t, log)
	if before == "" {
		t.Fatal("bfc work did not ask gh")
	}
	p = planWork(t, dir, short, "--local").Phase
	if got := ghCalls(t, log); got != before {
		t.Errorf("--local started gh:\n%s", got)
	}
	if p.Name != core.PhaseMerge || strings.Contains(p.Message, "no pull request") {
		t.Errorf("--local: %+v", p)
	}

	setEnv(t, "FAKEGH_AUTH", "fail")
	p = planWork(t, dir, short).Phase
	if p.Name != core.PhaseMerge || !strings.Contains(p.Message, "could not be read") || strings.Contains(p.Message, "no pull request") {
		t.Errorf("logged out: %+v", p)
	}
}

// AC-7: bfc work asks gh only for plans whose Tasks are all completed.
func TestWorkStartsNoGhWhileTasksAreLeft(t *testing.T) {
	t.Parallel()
	dir, short, _ := claimedPlan(t)
	log := useFakeGh(t, mergedPR(short, 12, "OPEN"))

	if p := planWork(t, dir, short); p.Phase.Name != core.PhaseWorking {
		t.Errorf("phase = %+v", p.Phase)
	}
	if got := ghCalls(t, log); got != "" {
		t.Errorf("gh ran:\n%s", got)
	}
}

// AC-5: a failed run says why until a later Event of a Task, and a run
// whose runner died says it was interrupted.
func TestWorkSaysWhyARunStopped(t *testing.T) {
	t.Parallel()
	dir, short, id := claimedPlan(t)
	mustBfc(t, dir, "handoff", short, "T-1", "-m", "Stopped halfway.")
	useFakeGh(t)
	runState(t, dir, planState{ShortID: short, State: runFailed, Message: "T-1 failed: boom", At: time.Now().Add(time.Second)})

	p := planWork(t, dir, short).Phase
	if p.Name != core.PhaseStopped || p.Message != "T-1 failed: boom" || p.Command != "bfc run "+short+" --background" {
		t.Errorf("a failed run: %+v", p)
	}

	mustBfc(t, dir, "claim", short, "T-1")
	mustBfc(t, dir, "handoff", short, "T-1", "--done", "--no-checks", "none", "-m", "Done by hand.")
	runState(t, dir, planState{ShortID: short, State: runFailed, Message: "T-1 failed: boom", At: last(t, dir, id).At.Add(-time.Minute)})
	if p = planWork(t, dir, short).Phase; p.Name != core.PhaseReady || strings.Contains(p.Message, "boom") {
		t.Errorf("completed since: %+v", p)
	}

	runState(t, dir, planState{ShortID: short, State: runRunning, At: time.Now()})
	if p = planWork(t, dir, short).Phase; p.Name != core.PhaseStopped || !strings.Contains(p.Message, "interrupted") {
		t.Errorf("a dead runner: %+v", p)
	}
	liveRunner(t, dir)
	runState(t, dir, planState{ShortID: short, State: runRunning, At: time.Now()})
	if p = planWork(t, dir, short).Phase; p.Name != core.PhaseWorking {
		t.Errorf("a live runner: %+v", p)
	}
}

// AC-5: a Claim the runner made, without a live runner, was interrupted;
// the same Claim made by someone else goes on.
func TestWorkTellsTheRunnersClaimFromOthers(t *testing.T) {
	t.Parallel()
	dir, short, id := claimedPlan(t)
	if p := planWork(t, dir, short).Phase; p.Name != core.PhaseWorking {
		t.Errorf("someone's Claim: %+v", p)
	}
	d := runDirIn(t, dir)
	if err := d.writeRecord(short, "T-1", taskRecord{Event: claimEvents(t, dir, id)[0].ID.String()}); err != nil {
		t.Fatal(err)
	}
	if p := planWork(t, dir, short).Phase; p.Name != core.PhaseStopped || !strings.Contains(p.Message, "interrupted") {
		t.Errorf("the dead runner's Claim: %+v", p)
	}
}

// AC-13: a plan in the queue of a live runner is queued.
func TestWorkShowsAQueuedPlan(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	short, _ := approvedTwoTasks(t, dir, "Payments")
	d := runDirIn(t, dir)
	if err := d.handOver(short); err != nil {
		t.Fatal(err)
	}
	if p := planWork(t, dir, short).Phase; p.Name != core.PhaseReady {
		t.Errorf("without a runner: %+v", p)
	}
	liveRunner(t, dir)
	if p := planWork(t, dir, short).Phase; p.Name != core.PhaseQueued || len(p.WaitsOn) != 0 {
		t.Errorf("with a runner: %+v", p)
	}
}

// AC-6, AC-14, AC-15: the pull request and the Change review of a plan whose
// Tasks are completed, and a Finding before either.
func TestWorkShowsTheStepsAfterTheLastTask(t *testing.T) {
	t.Parallel()
	dir, short, id := completedPlan(t)
	useFakeGh(t, mergedPR(short, 12, "OPEN"))

	p := planWork(t, dir, short)
	if p.Phase.Name != core.PhaseMerge || !strings.Contains(p.Phase.Message, "#12") {
		t.Errorf("an open pull request: %+v", p.Phase)
	}
	if len(p.Steps) != 1 || p.Steps[0] != (workStepJSON{Step: core.StepPullRequest, State: core.StepOpen, Number: 12}) {
		t.Errorf("steps = %+v, want only the open pull request", p.Steps)
	}

	writeChangeReview(t, dir, id, core.VerdictBlocking, core.ReviewBlocking)
	p = planWork(t, dir, short)
	if s := stepOf(p, core.StepChangeReview); p.Phase.Name != core.PhaseReviewBlocked || s.State != core.StepBlocked || s.Round != 1 {
		t.Errorf("a blocking review: %+v, %+v", p.Phase, p.Steps)
	}
	writeChangeReview(t, dir, id, core.VerdictPass, core.ReviewAdvice)
	p = planWork(t, dir, short)
	if s := stepOf(p, core.StepChangeReview); s.State != core.StepPassed || s.Verdict != core.VerdictPass || p.Steps[0].Step != core.StepChangeReview {
		t.Errorf("a passing review: %+v", p.Steps)
	}

	useFakeGh(t, mergedPR(short, 12, "MERGED"))
	p = planWork(t, dir, short)
	if p.Phase.Name != core.PhaseMerged || p.Phase.Command != "bfc done "+short || stepOf(p, core.StepPullRequest).State != core.StepMerged {
		t.Errorf("a merged pull request: %+v, %+v", p.Phase, p.Steps)
	}
	recordResult(t, dir, short, "12", sampleResult)
	if p = planWork(t, dir, short); p.Phase.Name != core.PhaseFindings || !strings.Contains(p.Phase.Message, "#12") {
		t.Errorf("a Finding: %+v", p.Phase)
	}
	if !strings.Contains(mustBfc(t, dir, "work"), "pull-request") {
		t.Error("the text lacks the pull request")
	}
}

// AC-14, AC-15: while the runner's Change review runs its step is working,
// then the pull request's; a state.json without a step is the runner before
// either.
func TestWorkFollowsTheRunnerThroughItsSteps(t *testing.T) {
	t.Parallel()
	ana, _, _ := twoClones(t)
	commit(t, ana)
	gitIn(t, ana, "push", "-q", "origin", "HEAD")
	short, _ := approvedTwoTasks(t, ana, "Payments")
	mustBfc(t, ana, "push")
	writeFile(t, filepath.Join(ana, ".beforecode", "config.yaml"),
		"version: 3\napproval:\n  required_approvals: 1\nsync:\n  enabled: true\n  remote: origin\nclaude:\n  command: '"+fakeClaude(t)+"'\n")
	useFakeGh(t, openPR(short))
	gates := t.TempDir()
	gate := func(name string) string { return filepath.Join(gates, name) }
	wait := func(name string) string {
		return `while [ ! -e '` + filepath.ToSlash(gate(name)) + `' ]; do sleep 0.05; done;; `
	}
	setEnv(t, "FAKECLAUDE_FIXTURE", claudeFixture("hello.jsonl"))
	setEnv(t, "FAKECLAUDE_EXEC", `case "$FAKECLAUDE_PROMPT" in "You review the change"*) `+wait("review")+`"Every Task of the plan"*) `+wait("pr")+`esac; `+sessionScript(t, filepath.Join(t.TempDir(), "sessions")))
	open := func(name string) { writeFile(t, gate(name), "") }
	ctx, cancel := context.WithCancel(context.Background())
	done := goRunner(ctx, t, ana, short)
	ended := false
	defer func() {
		open("review")
		open("pr")
		cancel()
		if !ended {
			if err := <-done; err != nil {
				t.Logf("the run ended: %v", err)
			}
		}
	}()

	var p workPlanJSON
	waitFor(t, "the Change review to be a working step", func() bool {
		p = planWork(t, ana, short, "--local")
		return stepOf(p, core.StepChangeReview).State == core.StepWorking
	})
	if p.Phase.Name != core.PhaseReviewing || !strings.Contains(p.Phase.Message, "Change review") || stepOf(p, core.StepChangeReview).Round != 1 || len(p.Steps) != 1 {
		t.Errorf("during the review: %+v, %+v", p.Phase, p.Steps)
	}
	// The same moment as an older bfc writes it.
	st, _ := runDirIn(t, ana).readState(short)
	st.Step = ""
	runState(t, ana, st)
	if p = planWork(t, ana, short, "--local"); p.Phase.Name != core.PhaseReviewing || len(p.Steps) != 0 {
		t.Errorf("without a step: %+v, %+v", p.Phase, p.Steps)
	}
	open("review")
	waitFor(t, "the pull request to be a working step", func() bool {
		p = planWork(t, ana, short, "--local")
		return stepOf(p, core.StepPullRequest).State == core.StepWorking
	})
	if s := stepOf(p, core.StepChangeReview); s.State != core.StepPassed || p.Phase.Name != core.PhaseReviewing {
		t.Errorf("after the review: %+v, %+v", p.Phase, p.Steps)
	}
	open("pr")
	err := <-done
	ended = true
	if err != nil {
		t.Fatalf("the run failed: %v", err)
	}
	p = planWork(t, ana, short)
	if s := stepOf(p, core.StepPullRequest); s.State != core.StepOpen || s.Number != 7 || p.Phase.Name != core.PhaseMerge {
		t.Errorf("after the run: %+v, %+v", p.Phase, p.Steps)
	}
}
