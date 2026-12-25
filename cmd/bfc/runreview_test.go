package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

// Issue #222, ADR 0037, tests added after the review of the runner: the
// queue, the heartbeat, the record of a Claim and the automatic plan check.

// Words: "No Task runs twice" (AC-3). A plan handed over while it was worked,
// or twice, runs once: its failure is what the person was told, and a
// failed plan's Task is not claimed again by a second hand-over.
func TestRunWorksEachHandedPlanOnce(t *testing.T) {
	t.Parallel()
	dir, short, id, _, record := implementedRepo(t)
	b, bID := approvedTwoTasks(t, dir, "Refunds")
	c, cID := approvedTwoTasks(t, dir, "Invoices")
	commit(t, dir)
	d := runDirIn(t, dir)
	// The failing session is also the moment the person presses i again on
	// the plan being worked: the hand-over arrives while it runs.
	again := filepath.ToSlash(filepath.Join(string(d.queue()), short))
	setEnv(t, "FAKECLAUDE_EXEC", `case "$PWD" in *`+short+`*) mkdir -p "$(dirname '`+again+`')"; : > '`+again+`'; echo "boom" >&2; exit 1;; esac; `+sessionScript(t, record))
	for _, s := range []string{b, c, short} {
		if err := d.handOver(s); err != nil {
			t.Fatal(err)
		}
	}

	_, err := bfcIn(t, dir, "run", short)

	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("the runner's error = %v, want the failure of %s", err, short)
	}
	if got := claimsOf(t, dir, id)["T-1"]; got != 1 {
		t.Errorf("the failed plan's T-1 was claimed %d times, want once", got)
	}
	for name, plan := range map[string]ulid.ULID{b: bID, c: cID} {
		for task, n := range claimsOf(t, dir, plan) {
			if n != 1 {
				t.Errorf("%s %s was claimed %d times, want once", name, task, n)
			}
		}
	}
	if q := d.queued(); len(q) != 0 {
		t.Errorf("queue = %v after the run", q)
	}
}

// The heartbeat of a lock that was given up must not judge the lock the
// runner takes next, which is how a late hand-over would cancel its plan.
func TestReleasedLockHeartbeatDoesNotJudgeTheNextLock(t *testing.T) {
	t.Parallel()
	d := runDir(filepath.Join(t.TempDir(), "run"))
	first, _, err := d.acquire(1, staleAfter)
	if err != nil || first == nil {
		t.Fatalf("acquire: %v", err)
	}
	lost := make(chan struct{}, 1)
	first.keepAlive(context.Background(), 5*time.Millisecond, func() { lost <- struct{}{} })
	first.release()
	second, _, err := d.acquire(1, staleAfter)
	if err != nil || second == nil {
		t.Fatalf("second acquire: %v", err)
	}
	defer second.release()

	select {
	case <-lost:
		t.Fatal("the heartbeat of the released lock reported the new lock as lost")
	case <-time.After(300 * time.Millisecond):
	}
}

// Words: "bfc run stop <id> uvoľní bežiace Tasky". The record names the Claim
// the runner made. A Claim made by another holder, after the runner's was
// released by hand, is not the runner's and stop leaves it; a record written
// before the runner learned its Claim still counts.
func TestRunRecordVouchesOnlyForTheClaimItNames(t *testing.T) {
	t.Parallel()
	dir, short, id, _, _ := implementedRepo(t)
	interruptedRun(t, dir, short)
	d := runDirIn(t, dir)
	rec, ok := d.readRecord(short, "T-1")
	if !ok || rec.Event == "" {
		t.Fatalf("record = %+v, want the Claim event it made", rec)
	}
	claim := claimEvents(t, dir, id)[0].ID.String()
	if rec.Event != claim {
		t.Fatalf("record names %s, want the Claim %s", rec.Event, claim)
	}

	rec.Event = "01ARZ3NDEKTSV4RRFFQ69G5FAV"
	if err := d.writeRecord(short, "T-1", rec); err != nil {
		t.Fatal(err)
	}
	out, err := bfcIn(t, dir, "run", "stop", short)
	if err != nil || !strings.Contains(out, "0 running Tasks released") {
		t.Fatalf("stop with a record of another Claim: %v\n%s", err, out)
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskClaimed {
		t.Fatalf("stop released a Claim the runner did not make: %v", got)
	}

	rec.Event = ""
	if err := d.writeRecord(short, "T-1", rec); err != nil {
		t.Fatal(err)
	}
	out, err = bfcIn(t, dir, "run", "stop", short)
	if err != nil || !strings.Contains(out, "1 running Task released") {
		t.Fatalf("stop with a record before the Claim was known: %v\n%s", err, out)
	}
	if got := taskStates(t, dir, id); got["T-1"] != core.TaskPaused {
		t.Errorf("Task states = %v, want T-1 Paused", got)
	}
}

// ADR 0035 6(A): under check.run: auto the runner runs the plan check of the
// pull request it opened, once every Task is merged.
func TestRunChecksThePullRequestItOpensUnderAutoCheck(t *testing.T) {
	t.Parallel()
	ana, _, _ := twoClones(t)
	commit(t, ana)
	gitIn(t, ana, "push", "-q", "origin", "HEAD")
	short, _ := approvedTwoTasks(t, ana, "Payments")
	mustBfc(t, ana, "push")
	writeFile(t, filepath.Join(ana, ".beforecode", "config.yaml"),
		"version: 5\napproval:\n  required_approvals: 1\nsync:\n  enabled: true\n  remote: origin\nclaude:\n  command: '"+fakeClaude(t)+"'\ncheck:\n  run: auto\n")
	useFakeGh(t, openPR(short))
	argsLog := filepath.Join(t.TempDir(), "args.log")
	setEnv(t, "FAKECLAUDE_ARGS_LOG", argsLog)
	setEnv(t, "FAKECLAUDE_FIXTURE", claudeFixture("hello.jsonl"))
	setEnv(t, "FAKECLAUDE_EXEC", sessionScript(t, filepath.Join(t.TempDir(), "sessions")))

	out, err := bfcIn(t, ana, "run", short)

	if err != nil {
		t.Fatalf("bfc run: %v\n%s", err, out)
	}
	runs := invocations(t, argsLog)
	if len(runs) != 4 || runs[3].prompt != checkPrompt(short, 7) {
		var prompts []string
		for _, r := range runs {
			prompts = append(prompts, r.prompt)
		}
		t.Fatalf("sessions = %q, want two Tasks, the pull request, then the check of #7", prompts)
	}
	if !strings.Contains(out, "plan check of pull request 7: hi") {
		t.Errorf("the runner did not say the check's result:\n%s", out)
	}
}

// Words: "A failed run releases its Task with a Handoff that names the
// failure" (AC-4). A Claim written in this clone whose push the remote
// rejects is still the runner's: the Task is released and the failure is
// reported, not left claimed with nobody to stop it.
func TestRunReleasesAClaimThatCouldNotBeShared(t *testing.T) {
	t.Parallel()
	ana, _, bare := twoClones(t)
	commit(t, ana)
	gitIn(t, ana, "push", "-q", "origin", "HEAD")
	short, id := approvedTwoTasks(t, ana, "Payments")
	mustBfc(t, ana, "push")
	writeFile(t, filepath.Join(ana, ".beforecode", "config.yaml"),
		"version: 3\napproval:\n  required_approvals: 1\nsync:\n  enabled: true\n  remote: origin\nclaude:\n  command: '"+fakeClaude(t)+"'\n")
	writeFile(t, filepath.Join(bare, "hooks", "pre-receive"), "#!/bin/sh\necho 'no pushes today' >&2\nexit 1\n")
	if err := os.Chmod(filepath.Join(bare, "hooks", "pre-receive"), 0o755); err != nil {
		t.Fatal(err)
	}
	setEnv(t, "FAKECLAUDE_EXEC", sessionScript(t, filepath.Join(t.TempDir(), "sessions")))

	_, err := bfcIn(t, ana, "run", short)

	if err == nil || !strings.Contains(err.Error(), "T-1") {
		t.Fatalf("the runner's error = %v, want the failure of T-1", err)
	}
	if got := taskStates(t, ana, id); got["T-1"] != core.TaskPaused {
		t.Errorf("Task states = %v, want T-1 released (Paused)", got)
	}
	if _, h := handoffOf(t, ana, id); h.Done || !strings.Contains(h.Note, "could not be shared") {
		t.Errorf("the Handoff = %+v, want one that names the failure", h)
	}
}
