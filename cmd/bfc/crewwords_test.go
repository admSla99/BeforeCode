package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/admSla99/BeforeCode/internal/agent/claude"
)

// Issue #322, plan bfc-hpc6 AC-12: the First mate knows its crewmates and
// may ask bfc about them.

func TestFirstmateRunsBfcCrew(t *testing.T) {
	t.Parallel()
	dir, _, _ := teamRepo(t, "")
	mayRun(t, dir, map[string]string{
		"bfc crew status":                                                             "",
		"bfc crew status --json":                                                      "",
		"bfc crew log bfc-5v7x/T-2 | tail -n 20":                                      "",
		"bfc crew stop bfc-5v7x/T-2":                                                  "",
		"bfc crew stop bfc-5v7x/T-2 --json":                                           "",
		"bfc crew steer bfc-5v7x/T-2 -m 'Use \"tabs\", not $HOME; and `x`.'":          "",
		"bfc crew steer bfc-5v7x/T-2 <<'EOF'\nUse \"tabs\".\nDon't touch $HOME.\nEOF": "",
		"bfc crew steer bfc-5v7x/T-2 -m \"$(cat x)\"":                                 "cannot run this line",
		"bfc crew steer bfc-5v7x/T-2 -m x; touch y":                                   "cannot run this line",
		"bfc crew steers":                                                             "crew steer, crew stop",
		"bfc crew":                                                                    "bfc crew status, bfc crew log",
		"bfc crew log bfc-5v7x/T-2 > .git/HEAD":                                       "cannot run this line",
	})
	tools := firstmateTask("", "", "", "", false).AllowedTools
	if all := strings.Join(tools, " "); !strings.Contains(all, "Bash(bfc crew status:*)") || !strings.Contains(all, "Bash(bfc crew log:*)") ||
		!strings.Contains(all, "Bash(bfc crew steer:*)") || !strings.Contains(all, "Bash(bfc crew stop:*)") {
		t.Errorf("allowed tools = %v", tools)
	}
}

func TestPrimeFirstmateSaysCrewmate(t *testing.T) {
	t.Parallel()
	dir, short, id, _ := workingCrewmate(t)

	out := mustBfc(t, dir, "prime", "firstmate")

	for _, want := range []string{
		"`bfc crew status`", // the skill
		"crewmate",
		"- " + short + " Payments: running, a crewmate at work on T-1",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("bfc prime firstmate lacks %q:\n%s", want, out)
		}
	}
	if i, j := strings.Index(out, "bfc crew status"), strings.Index(out, "bfc crew log"); i < 0 || j < i {
		t.Errorf("the skill names status at %d and log at %d, want status first", i, j)
	}
	// One that is stopped is not at work (bfc-nkp3).
	d := runDirIn(t, dir)
	if err := writeJSON(d.mark(short, "T-1"), crewStop{By: fromDeveloper, Claim: claimEvents(t, dir, id)[0].ID.String()}); err != nil {
		t.Fatal(err)
	}
	if out = mustBfc(t, dir, "prime", "firstmate"); strings.Contains(out, "at work on") || !strings.Contains(out, "running, the one of T-1 is stopped") {
		t.Errorf("a stopped crewmate:\n%s", out)
	}
	// Without a crewmate at work the line of the plan names none.
	if err := os.Remove(filepath.Join(runDirIn(t, dir).plan(short), "T-1.json")); err != nil {
		t.Fatal(err)
	}
	runState(t, dir, planState{ShortID: short, State: runRunning, At: time.Now()})
	if out = mustBfc(t, dir, "prime", "firstmate"); strings.Contains(out, "at work on") {
		t.Errorf("a Claim of someone else shows as a crewmate:\n%s", out)
	}
}

// Issue #324, plan bfc-nkp3 AC-8: the skill passes words on, and sends a wish
// that changes what was approved to an edit of the plan.
func TestFirstmateSkillSteersACrewmate(t *testing.T) {
	t.Parallel()
	skill := firstmateSkillBody(t)
	for _, want := range []string{
		"`bfc crew steer <id>/T-<n> -m '<their words>'`", "or in a heredoc", "starts a stopped one again",
		"changes the scope or a criterion, do not steer: offer an edit of the plan",
		"`bfc crew stop <id>/T-<n>` keeps its work", "when the developer asks, or when it works against the plan, and say so",
	} {
		if !strings.Contains(skill, want) {
			t.Errorf("the skill lacks %q", want)
		}
	}
}

// AC-7: the words of the First mate arrive as it wrote them.
func TestTheFirstmateSteersWithAnyText(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := workingCrewmate(t)
	setEnv(t, agentEnv, "1")
	setEnv(t, runEnv, firstmateMark)
	setEnv(t, claude.StartedEnv, firstmateMark)
	const text = "Use \"tabs\".\nDon't touch $HOME or `x`.\n\n  - indented"
	mustStdin(t, dir, text+"\n", "crew", "steer", short+"/T-1")
	got := runDirIn(t, dir).unread(short, "T-1")
	if len(got) != 1 || strings.TrimSuffix(got[0].Text, "\n") != text || got[0].From != "firstmate" {
		t.Fatalf("unread = %+v", got)
	}
	if p := got[0].prompt("T-1"); !strings.HasPrefix(p, "The First mate says to you about T-1:\n\n"+text+"\n\n(bfc passed") {
		t.Errorf("the crewmate reads:\n%s", p)
	}
}

// Plan bfc-g5ya: bfc crew status and bfc crew report read the record of a Task
// while the runner writes it. A record that is not there means that the runner
// does not hold the Claim, so a reader must never find half of it.
func TestARecordIsNeverHalfWritten(t *testing.T) {
	t.Parallel()
	d := runDir(t.TempDir())
	rec := taskRecord{Event: "01", Session: strings.Repeat("s", 40), Worktree: strings.Repeat("w", 200)}
	if err := d.writeRecord("bfc-1aaa", "T-1", rec); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		for range 400 {
			if err := d.writeRecord("bfc-1aaa", "T-1", rec); err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	for missing := 0; ; {
		if _, ok := d.readRecord("bfc-1aaa", "T-1"); !ok {
			missing++
		}
		time.Sleep(100 * time.Microsecond) // no reader has the file open all the time
		select {
		case err := <-done:
			if err != nil || missing > 0 {
				t.Errorf("the record was not there %d times; writing it: %v", missing, err)
			}
			return
		default:
		}
	}
}
