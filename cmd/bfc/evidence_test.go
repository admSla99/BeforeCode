package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

// heldPlan is claimedPlan with the plan as the Current plan, which bfc
// evidence run works on.
func heldPlan(t *testing.T) (dir, short string, id ulid.ULID) {
	t.Helper()
	dir, short, id = claimedPlan(t)
	mustBfc(t, dir, "use", short)
	return dir, short, id
}

// evidenceFolder is where the clone in dir keeps the Evidence of a Task
// (ADR 0039).
func evidenceFolder(dir, short, task string) string {
	return filepath.Join(dir, ".git", "beforecode", "evidence", short, task)
}

// exitStatus is the exit status of the command run in dir, read without bfc.
func exitStatus(t *testing.T, dir string, name string, args ...string) int {
	t.Helper()
	c := exec.Command(name, args...)
	c.Dir = dir
	err := c.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &exit):
		return exit.ExitCode()
	}
	t.Fatal(err)
	return -1
}

// handoffJSONOf runs bfc handoff --json and returns the Evidence it printed.
func handoffEvidenceOf(t *testing.T, dir string, args ...string) (core.Evidence, string) {
	t.Helper()
	out := mustBfc(t, dir, append([]string{"handoff"}, append(args, "--json")...)...)
	var got struct {
		Evidence *core.Evidence `json:"evidence"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if got.Evidence == nil {
		return core.Evidence{}, out
	}
	return *got.Evidence, out
}

// #228 AC-1: bfc evidence run runs the command, returns its exit status and
// records the reading; bfc handoff --done copies it, with the result taken
// from the exit status and never typed.
func TestEvidenceRunRecordsReadingsOfTheHeldTask(t *testing.T) {
	t.Parallel()
	dir, short, id := heldPlan(t)
	want := exitStatus(t, dir, "git", "rev-parse", "--verify", "no-such-ref")
	if want == 0 {
		t.Fatal("the failing command passes")
	}

	mustBfc(t, dir, "evidence", "run", "--", "git", "--version")
	out, err := bfcIn(t, dir, "evidence", "run", "--", "git", "rev-parse", "--verify", "no-such-ref")
	var exit *exitCodeError
	if !errors.As(err, &exit) || exit.code != want {
		t.Fatalf("exit status of a failing command: %v, want %d\n%s", err, want, out)
	}

	e, _ := handoffEvidenceOf(t, dir, short, "T-1", "--done", "-m", "Done.")
	if len(e.Checks) != 2 {
		t.Fatalf("checks = %+v", e.Checks)
	}
	c0, c1 := e.Checks[0], e.Checks[1]
	if c0.Command != "git --version" || c0.Result != "passed" || c0.Rejects || !strings.HasPrefix(c0.Output, "git version") {
		t.Errorf("first reading = %+v", c0)
	}
	if c1.Command != "git rev-parse --verify no-such-ref" || c1.Result != "failed" || c1.Rejects || !strings.Contains(c1.Output, "fatal") {
		t.Errorf("second reading = %+v", c1)
	}
	_, h := handoffOf(t, dir, id)
	if len(h.Evidence.Checks) != 2 || h.Evidence.Checks[1] != c1 {
		t.Errorf("stored Handoff = %+v", h.Evidence)
	}
}

// #228 AC-1: --rejects passes when the command fails, and fails when it
// passes, because the new test it runs did not reject the broken code.
func TestEvidenceRunRejects(t *testing.T) {
	t.Parallel()
	dir, short, _ := heldPlan(t)

	if _, err := bfcIn(t, dir, "evidence", "run", "--rejects", "--", "git", "rev-parse", "--verify", "no-such-ref"); err == nil {
		t.Error("the exit status of the command is not returned with --rejects")
	}
	mustBfc(t, dir, "evidence", "run", "--rejects", "--", "git", "--version")

	e, _ := handoffEvidenceOf(t, dir, short, "T-1", "--done", "-m", "Done.")
	if len(e.Checks) != 2 {
		t.Fatalf("checks = %+v", e.Checks)
	}
	if c := e.Checks[0]; !c.Rejects || c.Result != "passed" {
		t.Errorf("a test that failed against the broken code = %+v, want passed with rejects", c)
	}
	if c := e.Checks[1]; !c.Rejects || c.Result != "failed" {
		t.Errorf("a test that passed against the broken code = %+v, want failed with rejects", c)
	}
}

// #228 AC-1: the Handoff keeps the end of the output, at most 40 lines and
// 4 KB.
func TestEvidenceRunKeepsTheEndOfTheOutput(t *testing.T) {
	t.Parallel()
	dir, short, _ := heldPlan(t)
	mustBfc(t, dir, "evidence", "run", "--", "git", "help", "-a")
	full := gitIn(t, dir, "help", "-a")
	if n := strings.Count(full, "\n"); n < 80 {
		t.Fatalf("git help -a prints only %d lines", n)
	}

	e, _ := handoffEvidenceOf(t, dir, short, "T-1", "--done", "-m", "Done.")
	out := e.Checks[0].Output
	if n := len(strings.Split(out, "\n")); n != core.MaxOutputLines || len(out) > core.MaxOutputBytes {
		t.Errorf("output has %d lines and %d bytes", n, len(out))
	}
	if !strings.HasSuffix(strings.TrimRight(full, "\n"), out) {
		t.Errorf("output is not the end of what the command printed:\n%s", out)
	}
}

// #228 AC-1: --done refuses without a reading, --no-checks records the
// reason and refuses an empty one, an unchecked claim is no reading, and a
// Task handed off again is read from its new Claim.
func TestHandoffDoneNeedsAReadingOrAReason(t *testing.T) {
	t.Parallel()
	dir, short, id := heldPlan(t)
	before := planCommits(t, dir)
	for name, c := range map[string]struct {
		args []string
		want string
	}{
		"no reading":          {[]string{"--done"}, "no reading"},
		"empty reason":        {[]string{"--done", "--no-checks", " "}, "--no-checks needs a reason"},
		"only an unchecked":   {[]string{"--done", "--unchecked", "Works on Windows."}, "no reading"},
		"reason without done": {[]string{"--no-checks", "x"}, "--no-checks goes with --done"},
	} {
		out, err := bfcIn(t, dir, append([]string{"handoff", short, "T-1", "-m", "x"}, c.args...)...)
		if err == nil || !strings.Contains(out, c.want) {
			t.Errorf("%s: err %v, output lacks %q:\n%s", name, err, c.want, out)
		}
	}
	if planCommits(t, dir) != before {
		t.Error("a refused handoff wrote")
	}

	mustBfc(t, dir, "evidence", "run", "--", "git", "--version")
	mustBfc(t, dir, "handoff", short, "T-1", "-m", "Paused.")
	mustBfc(t, dir, "claim", short, "T-1")
	if out, err := bfcIn(t, dir, "handoff", short, "T-1", "--done", "-m", "x"); err == nil || !strings.Contains(out, "no reading") {
		t.Errorf("a reading made before the new Claim counts: %v\n%s", err, out)
	}

	e, _ := handoffEvidenceOf(t, dir, short, "T-1", "--done", "--no-checks", "Docs only.", "-m", "Done.")
	if e.NoChecks != "Docs only." || len(e.Checks) != 0 {
		t.Errorf("evidence = %+v", e)
	}
	if _, h := handoffOf(t, dir, id); h.Evidence.NoChecks != "Docs only." {
		t.Errorf("stored evidence = %+v", h.Evidence)
	}
}

// #228 AC-1: unchecked claims, what is not done and the files of the Task's
// folder reach the Handoff; a file by its name and sha256, never its content.
func TestHandoffRecordsUncheckedNotDoneAndFiles(t *testing.T) {
	t.Parallel()
	dir, short, _ := heldPlan(t)
	mustBfc(t, dir, "evidence", "run", "--", "git", "--version")
	folder := evidenceFolder(dir, short, "T-1")
	content := []byte("full log of the run\n")
	if err := os.WriteFile(filepath.Join(folder, "run.log"), content, 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(content)

	e, _ := handoffEvidenceOf(t, dir, short, "T-1", "--done", "-m", "Done.",
		"--unchecked", "Works on macOS.", "--not-done", "The EU switch.")
	if got := e.Checks[len(e.Checks)-1]; got.Result != "unchecked" || got.Command != "Works on macOS." || got.Output != "" {
		t.Errorf("unchecked claim = %+v", got)
	}
	if len(e.NotDone) != 1 || e.NotDone[0] != "The EU switch." {
		t.Errorf("not_done = %v", e.NotDone)
	}
	if len(e.Files) != 1 || e.Files[0].Name != "run.log" || e.Files[0].SHA256 != hex.EncodeToString(sum[:]) {
		t.Errorf("files = %+v", e.Files)
	}
	ref := gitIn(t, dir, "log", "-p", plansRef)
	if strings.Contains(ref, "full log of the run") {
		t.Error("the content of a file reached the plans ref")
	}
}

// #228 AC-1: a malformed entry is refused and names its field.
func TestHandoffRefusesAMalformedEntryNamingTheField(t *testing.T) {
	t.Parallel()
	dir, short, _ := heldPlan(t)
	before := planCommits(t, dir)
	for name, c := range map[string]struct{ args, want []string }{
		"empty claim":    {[]string{"--unchecked", " "}, []string{"checks[0].command"}},
		"empty not-done": {[]string{"--not-done", ""}, []string{"not_done[0]"}},
	} {
		out, err := bfcIn(t, dir, append([]string{"handoff", short, "T-1", "-m", "x"}, c.args...)...)
		if err == nil || !strings.Contains(out, c.want[0]) {
			t.Errorf("%s: err %v, output lacks %q:\n%s", name, err, c.want[0], out)
		}
	}
	if planCommits(t, dir) != before {
		t.Error("a refused handoff wrote")
	}
}

// #228 AC-1: with several Tasks held, --task names the Task; with none held
// the command says so.
func TestEvidenceRunNamesTheTaskWhenMoreThanOneIsHeld(t *testing.T) {
	t.Parallel()
	dir, short, _ := heldPlan(t)
	mustBfc(t, dir, "claim", short, "T-2")

	out, err := bfcIn(t, dir, "evidence", "run", "--", "git", "--version")
	if err == nil || !strings.Contains(out, "--task T-n") || !strings.Contains(out, "T-1, T-2") {
		t.Errorf("two Tasks held: %v\n%s", err, out)
	}
	mustBfc(t, dir, "evidence", "run", "--task", "T-2", "--", "git", "--version")
	if _, err := os.Stat(evidenceFolder(dir, short, "T-1")); err == nil {
		t.Error("a reading of T-2 was made for T-1")
	}
	e, _ := handoffEvidenceOf(t, dir, short, "T-2", "--done", "-m", "Done.")
	if len(e.Checks) != 1 {
		t.Errorf("T-2 checks = %+v", e.Checks)
	}

	mustBfc(t, dir, "handoff", short, "T-1", "-m", "Paused.")
	out, err = bfcIn(t, dir, "evidence", "run", "--", "git", "--version")
	if err == nil || !strings.Contains(out, "you hold no Task") {
		t.Errorf("no Task held: %v\n%s", err, out)
	}
}

// #228 AC-2: bfc show and bfc show --json list the Evidence of a completed
// Task.
func TestShowListsTheEvidenceOfACompletedTask(t *testing.T) {
	t.Parallel()
	dir, short, _ := heldPlan(t)
	mustBfc(t, dir, "evidence", "run", "--", "git", "--version")
	mustBfc(t, dir, "handoff", short, "T-1", "--done", "-m", "Done.", "--unchecked", "Works on macOS.", "--not-done", "The EU switch.")

	out := mustBfc(t, dir, "show", short)
	for _, want := range []string{"Evidence:", "passed  git --version", "| git version", "unchecked  Works on macOS.", "not done: The EU switch."} {
		if !strings.Contains(out, want) {
			t.Errorf("bfc show lacks %q:\n%s", want, out)
		}
	}
	var got struct {
		Handoffs []struct {
			Evidence *core.Evidence `json:"evidence"`
		} `json:"handoffs"`
	}
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "show", short, "--json")), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Handoffs) != 1 || got.Handoffs[0].Evidence == nil || len(got.Handoffs[0].Evidence.Checks) != 2 ||
		got.Handoffs[0].Evidence.Checks[0].Command != "git --version" || got.Handoffs[0].Evidence.NotDone[0] != "The EU switch." {
		t.Errorf("show --json handoffs = %+v", got.Handoffs)
	}
}

// #228 AC-4: bfc prime check prints the Evidence of each completed Task for
// the check to read at every criterion.
func TestPrimeCheckPrintsTheEvidence(t *testing.T) {
	t.Parallel()
	dir, short, _ := heldPlan(t)
	if out := mustBfc(t, dir, "prime", "check", short); !strings.Contains(out, "No Task is completed with a Handoff.") {
		t.Errorf("before any Handoff:\n%s", out)
	}
	mustBfc(t, dir, "evidence", "run", "--", "git", "--version")
	mustBfc(t, dir, "handoff", short, "T-1", "--done", "-m", "Done.")

	out := mustBfc(t, dir, "prime", "check", short)
	for _, want := range []string{"### Evidence", "#### T-1, Handoff ", "passed  git --version"} {
		if !strings.Contains(out, want) {
			t.Errorf("bfc prime check lacks %q:\n%s", want, out)
		}
	}
	// The check prompt has little room: only the command and result of a
	// reading, never its output.
	if strings.Contains(out, "| git version") {
		t.Errorf("bfc prime check prints the output of a reading:\n%s", out)
	}
}

// #228: bfc prime implement tells the agent to run its checks through
// bfc evidence run, and each new test once with --rejects.
func TestPrimeImplementTellsToRunChecksThroughEvidenceRun(t *testing.T) {
	t.Parallel()
	dir, short, _ := heldPlan(t)
	out := mustBfc(t, dir, "prime", "implement", short, "T-1")
	for _, want := range []string{"bfc evidence run -- <command>", "`--rejects` against code it should reject"} {
		if !strings.Contains(out, want) {
			t.Errorf("bfc prime implement lacks %q", want)
		}
	}
}

// #228: the recorded command keeps the argument boundaries, so a pattern with
// a pipe does not read as a pipeline.
func TestEvidenceRunRecordsQuotedArguments(t *testing.T) {
	t.Parallel()
	dir, short, _ := heldPlan(t)
	mustBfc(t, dir, "evidence", "run", "--", "git", "var", "-l")
	mustBfc(t, dir, "evidence", "run", "--", "git", "-c", "alias.x=a|b", "--version")
	e, _ := handoffEvidenceOf(t, dir, short, "T-1", "--done", "-m", "Done.")
	if got := e.Checks[0].Command; got != "git var -l" {
		t.Errorf("first command = %q", got)
	}
	if got := e.Checks[1].Command; got != "git -c 'alias.x=a|b' --version" {
		t.Errorf("command = %q", got)
	}
}

// #228 (review): bfc setup does not allow bfc evidence, which runs any
// command, in the shared settings.
func TestSetupDoesNotAllowEvidenceRun(t *testing.T) {
	t.Parallel()
	for _, c := range agentCommands {
		if c == "evidence" {
			t.Error("agentCommands allows bfc evidence")
		}
	}
}
