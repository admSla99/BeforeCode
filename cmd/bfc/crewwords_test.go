package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Issue #322, plan bfc-hpc6 AC-12: the First mate knows its crewmates and
// may ask bfc about them.

func TestFirstmateRunsBfcCrew(t *testing.T) {
	t.Parallel()
	dir, _, _ := teamRepo(t, "")
	mayRun(t, dir, map[string]string{
		"bfc crew status":                        "",
		"bfc crew status --json":                 "",
		"bfc crew log bfc-5v7x/T-2 | tail -n 20": "",
		"bfc crew stop bfc-5v7x/T-2":             "bfc crew status, bfc crew log",
		"bfc crew":                               "bfc crew status, bfc crew log",
		"bfc crew log bfc-5v7x/T-2 > .git/HEAD":  "cannot run this line",
	})
	tools := firstmateTask("", "", "", "", false).AllowedTools
	if all := strings.Join(tools, " "); !strings.Contains(all, "Bash(bfc crew status:*)") || !strings.Contains(all, "Bash(bfc crew log:*)") {
		t.Errorf("allowed tools = %v", tools)
	}
}

func TestPrimeFirstmateSaysCrewmate(t *testing.T) {
	t.Parallel()
	dir, short, _, _ := workingCrewmate(t)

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
	// Without a crewmate at work the line of the plan names none.
	if err := os.Remove(filepath.Join(runDirIn(t, dir).plan(short), "T-1.json")); err != nil {
		t.Fatal(err)
	}
	runState(t, dir, planState{ShortID: short, State: runRunning, At: time.Now()})
	if out = mustBfc(t, dir, "prime", "firstmate"); strings.Contains(out, "at work on") {
		t.Errorf("a Claim of someone else shows as a crewmate:\n%s", out)
	}
}
