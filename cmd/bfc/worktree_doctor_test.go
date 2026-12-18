package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Issue #216 AC-4: bfc doctor reports the worktree of a closed plan, and
// --fix removes it with its branch when it is clean and keeps one with
// uncommitted changes.
func TestDoctorReportsAndFixesTheWorktreesOfAClosedPlan(t *testing.T) {
	t.Parallel()
	dir, short, plan := approvedWithCommit(t)
	clean := strings.TrimSpace(mustBfc(t, dir, "worktree", "add", short, "T-1"))
	dirty := strings.TrimSpace(mustBfc(t, dir, "worktree", "add", short, "T-2"))
	wantDoctor(t, mustBfc(t, dir, "doctor"), "ok", "worktrees")
	mustBfc(t, dir, "close", short)
	writeFile(t, filepath.Join(dirty, "dirty.txt"), "not committed\n")

	out, err := bfcIn(t, dir, "doctor")

	if err == nil {
		t.Errorf("a worktree of a closed plan passed bfc doctor:\n%s", out)
	}
	wantDoctor(t, out, "FAIL", "worktrees", "2 worktree(s)")
	for _, want := range []string{clean + " (T-1 of " + short + "): its plan is closed", dirty + " (T-2 of " + short + "): its plan is closed; has uncommitted changes", "bfc doctor --fix"} {
		if !strings.Contains(out, want) {
			t.Errorf("doctor output lacks %q:\n%s", want, out)
		}
	}

	out, _ = bfcIn(t, dir, "doctor", "--fix")

	if _, err := os.Stat(clean); !os.IsNotExist(err) || branchExists(t, dir, plan+"--T-1") {
		t.Errorf("--fix kept the clean worktree or its branch (%v)", err)
	}
	if _, err := os.Stat(dirty); err != nil || !branchExists(t, dir, plan+"--T-2") {
		t.Errorf("--fix removed the worktree with uncommitted changes (%v)\n%s", err, out)
	}
	if !strings.Contains(out, "fix failed: not removed, uncommitted changes: "+dirty) {
		t.Errorf("--fix did not name the worktree it kept:\n%s", out)
	}
}

// Issue #216 AC-4 as refined by ADR 0036: a completed Task is reported only
// once its branch is in the plan branch; one with commits not merged, or
// one that is not completed, is left alone.
func TestDoctorReportsACompletedTaskOnlyOnceItIsInThePlanBranch(t *testing.T) {
	t.Parallel()
	dir, short, plan := approvedWithCommit(t)
	merged := strings.TrimSpace(mustBfc(t, dir, "worktree", "add", short, "T-1"))
	unmerged := strings.TrimSpace(mustBfc(t, dir, "worktree", "add", short, "T-2"))
	mustBfc(t, dir, "claim", short, "T-1")
	mustBfc(t, dir, "claim", short, "T-2")
	for _, w := range []string{merged, unmerged} {
		writeFile(t, filepath.Join(w, "work.txt"), w)
		gitIn(t, w, "add", "work.txt")
		gitIn(t, w, "commit", "-q", "-m", "work")
	}
	mustStdin(t, dir, "Done.\n", "handoff", short, "T-1", "--done", "--no-checks", "no check ran")
	mustStdin(t, dir, "Done.\n", "handoff", short, "T-2", "--done", "--no-checks", "no check ran")

	out, _ := bfcIn(t, dir, "doctor")
	wantDoctor(t, out, "ok", "worktrees")

	gitIn(t, dir, "branch", "-f", plan, plan+"--T-1")
	out, _ = bfcIn(t, dir, "doctor")

	wantDoctor(t, out, "FAIL", "worktrees", "1 worktree(s)")
	if !strings.Contains(out, merged+" (T-1 of "+short+"): T-1 is completed and in "+plan) || strings.Contains(out, unmerged) {
		t.Errorf("doctor output:\n%s", out)
	}

	_, _ = bfcIn(t, dir, "doctor", "--fix")

	if _, err := os.Stat(merged); !os.IsNotExist(err) {
		t.Errorf("--fix kept the merged worktree (%v)", err)
	}
	if _, err := os.Stat(unmerged); err != nil || !branchExists(t, dir, plan+"--T-2") {
		t.Errorf("--fix removed a worktree whose commits are not in the plan branch (%v)", err)
	}
	wantDoctor(t, mustBfc(t, dir, "doctor"), "ok", "worktrees")
}
