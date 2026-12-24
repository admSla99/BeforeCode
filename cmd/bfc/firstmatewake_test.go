package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oklog/ulid/v2"
)

// Plan bfc-sq6g (issue #304): a wake starts a turn only when nobody else goes
// on with what is new. The sessions are the fake Claude Code.

// asleep is what a wake prints that starts no turn.
const asleep = `{"woke":false}`

// wakeRepo is claimedPlan, where Ada holds T-1, with the fake Claude Code
// and a first turn of the First mate. turns is the file with a line "start"
// for each session.
func wakeRepo(t *testing.T) (dir, short string, id ulid.ULID, turns string) {
	t.Helper()
	dir, short, id = claimedPlan(t)
	writeFile(t, filepath.Join(dir, ".beforecode", "config.yaml"),
		"version: 3\napproval:\n  required_approvals: 1\nsync:\n  enabled: false\nclaude:\n  command: '"+fakeClaude(t)+"'\n")
	turns = firstTurn(t, dir)
	return dir, short, id, turns
}

// firstTurn runs a turn of the First mate and returns the log of the
// sessions after it.
func firstTurn(t *testing.T, dir string) string {
	t.Helper()
	setEnv(t, "FAKECLAUDE_FIXTURE", claudeFixture("hello.jsonl"))
	mustBfc(t, dir, "firstmate", "-m", "Watch")
	turns := filepath.Join(t.TempDir(), "turns")
	setEnv(t, "FAKECLAUDE_ARGS_LOG", turns)
	return turns
}

// turnsIn returns the number of sessions in turns.
func turnsIn(t *testing.T, turns string) int {
	t.Helper()
	data, err := os.ReadFile(turns)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return strings.Count(string(data), "start\n")
}

// sleeps fails when a wake in dir starts a turn, wakes when it starts none.
func sleeps(t *testing.T, dir, turns, why string) {
	t.Helper()
	before := turnsIn(t, turns)
	if out := strings.TrimSpace(mustBfc(t, dir, "firstmate", "wake", "--json")); out != asleep || turnsIn(t, turns) != before {
		t.Fatalf("%s: the First mate woke: %s", why, out)
	}
}

func wakes(t *testing.T, dir, turns, why string) {
	t.Helper()
	before := turnsIn(t, turns)
	if out := mustBfc(t, dir, "firstmate", "wake", "--json"); !strings.Contains(out, `"kind":"reply"`) || turnsIn(t, turns) != before+1 {
		t.Fatalf("%s: the First mate did not wake: %s", why, out)
	}
	sleeps(t, dir, turns, why+", again")
}

// agentAsks asks the plan author as an agent and returns the ULID.
func agentAsks(t *testing.T, dir, short string) string {
	t.Helper()
	setEnv(t, agentEnv, "1")
	defer setEnv(t, agentEnv, "")
	return askID(t, dir, short, "ada@example.com")
}

// answer records the author's own words from inside an agent, so that bfc
// reply itself starts no runner.
func answer(t *testing.T, dir, q string) {
	t.Helper()
	setEnv(t, agentEnv, "1")
	defer setEnv(t, agentEnv, "")
	mustBfc(t, dir, "reply", q, "--verbatim", "-m", "Use JSON.")
}

// holdRunner makes a runner alive in the clone; the returned function ends it.
func holdRunner(t *testing.T, dir string) func() {
	t.Helper()
	lock, _, err := runDirIn(t, dir).acquire(os.Getpid(), staleAfter)
	if err != nil || lock == nil {
		t.Fatalf("the lock of the runner: %v", err)
	}
	t.Cleanup(lock.release)
	return lock.release
}

// markRan leaves the run state of the plan in the clone, as a run does.
func markRan(t *testing.T, dir, short string, id ulid.ULID) {
	t.Helper()
	if err := runDirIn(t, dir).writeState(planState{Plan: id.String(), ShortID: short, State: runAsking}); err != nil {
		t.Fatal(err)
	}
}

// AC-1: a runner that is alive takes the answered Task up; no turn starts
// before it claims the Task and after.
func TestWakeLeavesTheAnswerOfABlockedTaskToTheRunner(t *testing.T) {
	t.Parallel()
	dir, short, id, turns := wakeRepo(t)
	markRan(t, dir, short, id)
	q := agentAsks(t, dir, short)
	mustBfc(t, dir, "handoff", short, "T-1", "-m", "Stopped.\n\n## Questions\n"+q)
	answer(t, dir, q)
	end := holdRunner(t, dir)

	sleeps(t, dir, turns, "before the Claim")
	mustBfc(t, dir, "claim", short, "T-1")
	sleeps(t, dir, turns, "after the Claim")
	end()
	sleeps(t, dir, turns, "claimed, and the runner ended")
}

// AC-2: without a runner the First mate goes on, but only in the clone that
// ran the plan and only once no other Question blocks the Task.
func TestWakeGoesOnWithABlockedTaskWithoutARunner(t *testing.T) {
	t.Parallel()
	dir, short, id, turns := wakeRepo(t)
	q1, q2 := agentAsks(t, dir, short), agentAsks(t, dir, short)
	mustBfc(t, dir, "handoff", short, "T-1", "-m", "Stopped.\n\n## Questions\n"+q1+"\n"+q2)
	answer(t, dir, q1)
	markRan(t, dir, short, id)
	sleeps(t, dir, turns, "another open Question blocks the Task")
	if err := os.RemoveAll(runDirIn(t, dir).plan(short)); err != nil {
		t.Fatal(err)
	}
	answer(t, dir, q2)
	sleeps(t, dir, turns, "this clone did not run the plan")

	markRan(t, dir, short, id)
	wakes(t, dir, turns, "nobody takes the Task up")
}

// AC-3: nobody reads the answer to a departure that comes after the Task was
// completed; the session read one that came before.
func TestWakeReadsTheLateAnswerToADeparture(t *testing.T) {
	t.Parallel()
	for _, late := range []bool{false, true} {
		t.Run(fmt.Sprintf("late %v", late), func(t *testing.T) {
			t.Parallel()
			dir, short, _, turns := wakeRepo(t)
			q := agentAsks(t, dir, short)
			if !late {
				answer(t, dir, q)
			}
			mustBfc(t, dir, "handoff", short, "T-1", "--done", "--no-checks", "a test", "-m", "Done.\n\n## Questions\n"+q)
			if !late {
				sleeps(t, dir, turns, "answered before the Handoff")
				return
			}
			answer(t, dir, q)
			wakes(t, dir, turns, "answered after the Handoff")
		})
	}
}

// AC-4, AC-6: a round of a draft wakes once, at its last answer, also when
// that is a skip; the turn is told of every answer, and the next one of none.
func TestWakeWaitsForTheWholeGrillRound(t *testing.T) {
	t.Parallel()
	for _, skip := range []bool{false, true} {
		t.Run(fmt.Sprintf("skip %v", skip), func(t *testing.T) {
			t.Parallel()
			dir, short, _, args := grillRepo(t)
			turns := firstTurn(t, dir)
			qs := []string{agentAsks(t, dir, short), agentAsks(t, dir, short), agentAsks(t, dir, short)}
			for _, q := range qs[:2] {
				answer(t, dir, q)
				sleeps(t, dir, turns, "the round has an open Question")
			}
			if skip {
				mustBfc(t, dir, "reply", "--skip", qs[2])
			} else {
				answer(t, dir, qs[2])
			}
			wakes(t, dir, turns, "the round is finished")
			told := readFile(t, args)
			for _, q := range qs {
				if strings.Count(told, "Question "+q+" answered") != 1 {
					t.Fatalf("the turn is not told once of %s:\n%s", q, told)
				}
			}
			mustBfc(t, dir, "firstmate", "-m", "Anything new?")
			if told := readFile(t, args); !strings.Contains(told, "Changes in the Plans ref since your last turn:\nNone.") {
				t.Fatalf("the next turn is told again:\n%s", told)
			}
		})
	}
}

// AC-4, AC-6: outside a draft a finished round is no reason to wake; it and
// the answer are in the changes of the next turn, once.
func TestWakeIgnoresAFinishedRoundOutsideADraft(t *testing.T) {
	t.Parallel()
	dir, short, _, turns := wakeRepo(t)
	args := filepath.Join(t.TempDir(), "args")
	setEnv(t, "FAKECLAUDE_ARGS", args)
	q := agentAsks(t, dir, short)
	mustBfc(t, dir, "handoff", short, "T-1", "-m", "Stopped.\n\n## Questions\n"+q)
	mustBfc(t, dir, "claim", short, "T-1")
	answer(t, dir, q)
	sleeps(t, dir, turns, "the session that holds the Task has the answer")

	mustBfc(t, dir, "firstmate", "-m", "What is new?")
	told := readFile(t, args)
	for _, want := range []string{"Question " + q + " answered", "Grill round " + q + " finished"} {
		if strings.Count(told, want) != 1 {
			t.Errorf("the turn is not told once of %q:\n%s", want, told)
		}
	}
	mustBfc(t, dir, "firstmate", "-m", "And now?")
	if told := readFile(t, args); !strings.Contains(told, "Changes in the Plans ref since your last turn:\nNone.") {
		t.Errorf("the next turn is told again:\n%s", told)
	}
}

// AC-5: an answer that no Task waits for wakes, whoever asked. An Approval
// is covered by TestFirstmateWakeAndDelta.
func TestWakeGoesOnWithAnAnswerNobodyWaitsFor(t *testing.T) {
	t.Parallel()
	dir, short, _, turns := wakeRepo(t)
	defer holdRunner(t, dir)()
	setEnv(t, runEnv, firstmateMark)
	q := agentAsks(t, dir, short)
	setEnv(t, runEnv, "")
	answer(t, dir, q)
	wakes(t, dir, turns, "the First mate asked")

	answer(t, dir, askID(t, dir, short, "ada@example.com"))
	wakes(t, dir, turns, "a person asked")
}
