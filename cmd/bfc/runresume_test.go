package main

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
)

// Plan bfc-ayas T-4: a new runner goes on with the plans of the last one.

// hangBoth starts the runner on a, hands it b and waits until the session of
// T-1 of each is kept and hangs. interrupt ends the runner as Ctrl-C does;
// sessions that start after it do not hang.
func (p *twoPlans) hangBoth() (interrupt func()) {
	p.t.Helper()
	setEnv(p.t, "FAKECLAUDE_HANG", "1")
	ctx, cancel := context.WithCancel(p.ctx)
	p.t.Cleanup(cancel)
	p.runWith(ctx)
	waitSession(p.t, p.dir, p.a, "T-1")
	p.handB()
	waitSession(p.t, p.dir, p.b, "T-1")
	return func() {
		p.t.Helper()
		cancel()
		if err := p.wait(); err == nil {
			p.t.Error("an interrupted runner ended without an error")
		}
		setEnv(p.t, "FAKECLAUDE_HANG", "")
	}
}

// wentOn checks that the plan reached its pull request with both its Tasks
// completed. Unlike delivered it does not read the files: a resumed session of
// the fake Claude Code writes its line a second time.
func (p *twoPlans) wentOn(short string, id ulid.ULID, out string) {
	p.t.Helper()
	if !p.started(short + "/" + pullRequestWork) {
		p.t.Errorf("%s had no session for its pull request\n%s", short, out)
	}
	if got := p.state(short); got != runFinished {
		p.t.Errorf("%s is %q, want %q\n%s", short, got, runFinished, out)
	}
	if got := taskStates(p.t, p.dir, id); got["T-1"] != core.TaskCompleted || got["T-2"] != core.TaskCompleted {
		p.t.Errorf("%s: states = %v\n%s", short, got, out)
	}
}

// killed leaves the state of the plans as a runner leaves it that ends without
// a word: the computer slept or the process died.
func (p *twoPlans) killed(shorts ...string) {
	p.t.Helper()
	for _, short := range shorts {
		runState(p.t, p.dir, planState{ShortID: short, State: runRunning, At: time.Now()})
	}
}

// AC-12, AC-13: after a runner that worked a and b was killed or interrupted,
// bfc run a goes on with both, each claimed Task in its session and worktree,
// and runs the plan that waited in the queue.
func TestNewRunnerGoesOnWithThePlansOfTheLast(t *testing.T) {
	t.Parallel()
	for _, end := range []string{"killed", "interrupted"} {
		t.Run(end, func(t *testing.T) {
			t.Parallel()
			p := newTwoPlans(t)
			queued, queuedID := approvedTwoTasks(t, p.dir, "Refunds")
			argsLog := filepath.Join(t.TempDir(), "args.log")
			setEnv(t, "FAKECLAUDE_ARGS_LOG", argsLog)
			interrupt := p.hangBoth()
			interrupt()
			if end == "killed" {
				p.killed(p.a, p.b)
			}
			d := runDirIn(t, p.dir)
			if err := d.handOver(queued); err != nil {
				t.Fatal(err)
			}
			before := len(invocations(t, argsLog))

			out := mustBfc(t, p.dir, "run", p.a)

			p.wentOn(p.a, p.idA, out)
			p.wentOn(p.b, p.idB, out)
			p.wentOn(queued, queuedID, out)
			for _, id := range []struct {
				short  string
				claims map[string]int
			}{{p.a, claimsOf(t, p.dir, p.idA)}, {p.b, claimsOf(t, p.dir, p.idB)}} {
				if id.claims["T-1"] != 1 || id.claims["T-2"] != 1 {
					t.Errorf("claims of %s = %v, want one for each Task\n%s", id.short, id.claims, out)
				}
				if !slices.ContainsFunc(invocations(t, argsLog)[before:], func(r invocation) bool {
					return slices.Contains(r.opts, "--resume") && strings.HasSuffix(filepath.ToSlash(r.dir), worktreeSuffix(id.short, "T-1"))
				}) {
					t.Errorf("T-1 of %s was not resumed in its worktree:\n%s", id.short, out)
				}
			}
		})
	}
}

// AC-14: a plan stopped with bfc run stop, by a runner that was alive or after
// it had died, running or in the queue, does not go on, also when the stop
// could not push its Handoff.
func TestNewRunnerLeavesTheStoppedPlans(t *testing.T) {
	t.Parallel()
	for _, runner := range []string{"alive", "dead", "dead, offline"} {
		t.Run(runner, func(t *testing.T) {
			t.Parallel()
			p := newTwoPlans(t)
			queued, queuedID := approvedTwoTasks(t, p.dir, "Refunds")
			interrupt := p.hangBoth()
			d := runDirIn(t, p.dir)
			if runner == "alive" {
				mustBfc(t, p.dir, "run", "stop", p.b)
				p.until(p.b+" to stop", func() bool { return p.state(p.b) == runStopped })
				interrupt()
			} else {
				interrupt()
				p.killed(p.a, p.b)
				if err := d.handOver(queued); err != nil {
					t.Fatal(err)
				}
				if runner == "dead" {
					mustBfc(t, p.dir, "run", "stop", p.b)
				} else {
					remote := gitIn(t, p.dir, "remote", "get-url", "origin")
					gitIn(t, p.dir, "remote", "set-url", "origin", filepath.ToSlash(filepath.Join(t.TempDir(), "gone.git")))
					if out, err := bfcIn(t, p.dir, "run", "stop", p.b); err == nil {
						t.Errorf("the stop does not say that its Handoff is not shared:\n%s", out)
					}
					gitIn(t, p.dir, "remote", "set-url", "origin", remote)
				}
				mustBfc(t, p.dir, "run", "stop", queued)
			}

			out := mustBfc(t, p.dir, "run", p.a)

			p.wentOn(p.a, p.idA, out)
			if got := p.state(p.b); got != runStopped {
				t.Errorf("%s is %q, want it to stay stopped\n%s", p.b, got, out)
			}
			if got := taskStates(t, p.dir, p.idB); got["T-1"] != core.TaskPaused || got["T-2"] != "" {
				t.Errorf("the stopped plan went on: %v\n%s", got, out)
			}
			if c := claimsOf(t, p.dir, queuedID); len(c) != 0 {
				t.Errorf("the plan stopped in the queue was claimed: %v\n%s", c, out)
			}
		})
	}
}

// A plan the last runner worked that is no longer approved or in progress is
// skipped without a failure, and its state no longer says running.
func TestNewRunnerSkipsAPlanWithNoWork(t *testing.T) {
	t.Parallel()
	dir, short, _, _, _ := implementedRepo(t)
	draft, draftID := newPlan(t, dir, "Invoices")
	runState(t, dir, planState{ShortID: draft, State: runRunning, At: time.Now()})

	out := mustBfc(t, dir, "run", short)

	st, _ := runDirIn(t, dir).readState(draft)
	if st.State != runIdle || !strings.Contains(st.Message, "nothing to run") {
		t.Errorf("the state of the draft = %+v, want idle\n%s", st, out)
	}
	if len(claimEvents(t, dir, draftID)) != 0 {
		t.Error("a Task of the draft was claimed")
	}
}

// A plan whose log cannot be opened is failed, not running for ever.
func TestAPlanWithoutItsLogIsFailed(t *testing.T) {
	t.Parallel()
	dir, short, _, _, _ := implementedRepo(t)
	d := runDirIn(t, dir)
	if err := os.MkdirAll(filepath.Join(d.plan(short), "plan.log"), 0o755); err != nil {
		t.Fatal(err)
	}

	if out, err := bfcIn(t, dir, "run", short); err == nil {
		t.Errorf("the run did not fail:\n%s", out)
	}
	if st, _ := d.readState(short); st.State != runFailed || st.Message == "" {
		t.Errorf("state = %+v, want it failed", st)
	}
}

// A runner that lost its lock writes no state over that of the new one.
func TestRunnerThatLostItsLockWritesNoState(t *testing.T) {
	t.Parallel()
	dir, short, _, _, _ := implementedRepo(t)
	setEnv(t, "FAKECLAUDE_HANG", "1")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := goRunner(ctx, t, dir, short)
	waitSession(t, dir, short, "T-1")
	d := runDirIn(t, dir)
	runState(t, dir, planState{ShortID: short, State: runRunning, Message: "the new runner", At: time.Now()})
	if err := os.WriteFile(d.lock(), []byte(`{"pid":1,"token":"another"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), errLockLost.Error()) {
			t.Fatalf("the runner ended with %v, want the lost lock", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the runner kept working without its lock")
	}
	if st, _ := d.readState(short); st.Message != "the new runner" || st.State != runRunning {
		t.Errorf("the state = %+v, want that of the new runner", st)
	}
}

// Nor does it write that it began a step after the last Task: a plan stopped
// under the new runner would go on again.
func TestAStepOfARunnerThatLostItsLockWritesNoState(t *testing.T) {
	t.Parallel()
	d := runDir(t.TempDir())
	lock, _, err := d.acquire(os.Getpid(), staleAfter)
	if err != nil || lock == nil {
		t.Fatalf("acquire: %v", err)
	}
	w := &implementWork{ctx: t.Context(), owns: lock.owns, dir: d, su: implementSetup{plan: index.Plan{ShortID: "bfc-aaaa"}}}
	w.atStep(core.StepChangeReview)
	if st, _ := d.readState("bfc-aaaa"); st.State != runRunning || st.Step != core.StepChangeReview {
		t.Errorf("with its lock: state = %+v", st)
	}

	if err := d.writeState(planState{ShortID: "bfc-aaaa", State: runStopped}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(d.lock(), []byte(`{"pid":1,"token":"another"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	w.atStep(core.StepPullRequest)
	if st, _ := d.readState("bfc-aaaa"); st.State != runStopped || st.Step != "" {
		t.Errorf("without its lock: state = %+v, want that of the new runner", st)
	}
}
