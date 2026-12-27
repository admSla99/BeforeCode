package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/store"
)

// Issue #325, plan bfc-g5ya T-2: a merge conflict goes back to its crewmate.

// newConflict is a run whose Tasks both write shared.txt: T-2 commits only
// after T-1 is merged, and T-1 waits until T-2 began, so its merge conflicts. In its next turns it runs the
// scripts.
func newConflict(t *testing.T, scripts ...string) *crewRun {
	t.Helper()
	r := newCrewRun(t)
	withFirstmate(t, r.dir)
	r.independentTasks()
	plan := r.short + "-payments"
	gates := filepath.ToSlash(r.gates)
	setEnv(t, "BFC", filepath.ToSlash(bfcBinary(t)))
	setEnv(t, "PLAN", plan)
	var cases strings.Builder
	for i, s := range scripts {
		cases.WriteString(strings.Repeat("x", i+2) + ") " + s + "\n exit 0;;\n")
	}
	setEnv(t, "FAKECLAUDE_EXEC", `case "$PWD" in */T-[12])
n=$(basename "$PWD"); printf x >> '`+gates+`/turns-'$n
case $n$(cat '`+gates+`/turns-'$n) in T-1x|T-2x)
 [ $n = T-2 ] || until [ -f '`+gates+`/turns-T-2' ]; do sleep 0.05; done
 [ $n = T-1 ] || until git cat-file -e $PLAN:shared.txt 2>/dev/null; do sleep 0.05; done
 echo $n > shared.txt; git add shared.txt; git commit -qm "$n"
 $BFC evidence run --task $n -- git status >/dev/null || exit 1
 $BFC crew report done -m "Wrote it." || exit 1
 exit 0;;
esac
case $(cat '`+gates+`/turns-'$n) in
`+cases.String()+`esac;; esac; `+mustTestEnv(t, "FAKECLAUDE_EXEC"))
	return r
}

const (
	resolve   = `git merge -q $PLAN >/dev/null; echo T-1 and T-2 > shared.txt; git add shared.txt; git commit -qm resolved; `
	readAgain = `$BFC evidence run --task T-2 -- git log -1 >/dev/null; `
	sayDone   = `$BFC crew report done -m Resolved.`
)

// AC-10: the second Task gets one more turn that names the files and the plan
// branch, and is merged once it resolved them and checked its work again. The
// First mate has nothing to do with it.
func TestAConflictIsResolvedByItsCrewmate(t *testing.T) {
	t.Parallel()
	r := newConflict(t, resolve+readAgain+sayDone)
	r.start()
	r.wait()

	starts := r.starts("T-2")
	if len(starts) != 2 || !resumes(starts[1]) || starts[1].dir != starts[0].dir {
		t.Fatalf("starts = %+v, want the session resumed once in its worktree", starts)
	}
	for _, want := range []string{"in shared.txt.", "`git merge " + r.short + "-payments`", "bfc evidence run --task T-2 --", "bfc crew report done"} {
		if !strings.Contains(starts[1].prompt, want) {
			t.Errorf("the prompt lacks %q:\n%s", want, starts[1].prompt)
		}
	}
	if got := taskStates(t, r.dir, r.id); got["T-1"] != core.TaskCompleted || got["T-2"] != core.TaskCompleted {
		t.Fatalf("states = %v", got)
	}
	if got := gitIn(t, r.dir, "show", r.short+"-payments:shared.txt"); got != "T-1 and T-2" {
		t.Errorf("shared.txt of the plan branch = %q", got)
	}
	_, h := handoffOf(t, r.dir, r.id)
	var ran []string
	for _, c := range h.Evidence.Checks {
		ran = append(ran, c.Command)
	}
	if h.Task != "T-2" || !h.Done || !slices.Equal(ran, []string{"git status", "git log -1"}) {
		t.Errorf("Handoff = %+v, want the readings before and after the conflict", h)
	}
	if got := runDirIn(t, r.dir).reports(r.short, "T-2", ""); slices.ContainsFunc(got, func(rep crewReport) bool { return rep.Kind != reportDone }) {
		t.Errorf("reports = %+v, want nothing for the First mate", got)
	}
	if text := mustBfc(t, r.dir, "crew", "log", r.short+"/T-2"); !strings.Contains(text, "T-2 conflicts with "+r.short+"-payments in shared.txt; its session resolves it.") {
		t.Errorf("log:\n%s", text)
	}
}

// A conflict whose session cannot be resumed goes to a new one, which is told of
// it once.
func TestAConflictOfALostSession(t *testing.T) {
	t.Parallel()
	r := newConflict(t, "true", resolve+readAgain+sayDone)
	setEnv(t, "FAKECLAUDE_RESUME_FIXTURE", claudeFixture("badresume.jsonl"))
	setEnv(t, "FAKECLAUDE_RESUME_EXIT", "1")
	r.start()
	r.wait()
	starts := r.starts("T-2")
	if last := starts[len(starts)-1]; len(starts) != 3 || resumes(last) || strings.Count(last.prompt, "is not merged yet: it conflicts") != 1 {
		t.Errorf("starts = %+v, want a new session told once", starts)
	}
}

// AC-11: --no-checks stands for the new reading, and its reason is in the
// Handoff.
func TestAResolvedConflictWithoutChecks(t *testing.T) {
	t.Parallel()
	r := newConflict(t, resolve+`$BFC crew report done -m Resolved. --no-checks 'it is only text'`)
	r.start()
	r.wait()
	_, h := handoffOf(t, r.dir, r.id)
	if h.Task != "T-2" || !h.Done || h.Evidence.NoChecks != "it is only text" {
		t.Errorf("Handoff = %+v", h)
	}
}

// AC-11: a second conflict, or done without a new reading, merges nothing and
// leaves the crewmate stuck with the files in its report.
func TestAConflictThatStaysIsStuck(t *testing.T) {
	t.Parallel()
	for name, script := range map[string]string{
		"a second conflict": readAgain + sayDone,
		"no new reading":    resolve + sayDone,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newConflict(t, script, resolve+readAgain+sayDone)
			r.start()
			r.wait()
			if n := len(r.starts("T-2")); n != 2 {
				t.Errorf("T-2 had %d turns, want 2", n)
			}
			if got := gitIn(t, r.dir, "show", r.short+"-payments:shared.txt"); got != "T-1" {
				t.Errorf("shared.txt of the plan branch = %q, want that of T-1", got)
			}
			rep, _ := runDirIn(t, r.dir).newestReport(r.short, "T-2")
			if c := r.crewmate("T-2"); c.State != crewStuck || rep.Kind != reportStuck || rep.By != byBfc || !strings.Contains(rep.Text, "shared.txt") {
				t.Errorf("crewmate = %+v, report %+v", c, rep)
			}

			// Words help: it resolves the conflict and is merged.
			steerInProcess(t, r, "T-2", "Keep both.")
			r.wait()
			if got := taskStates(t, r.dir, r.id)["T-2"]; got != core.TaskCompleted {
				t.Errorf("T-2 is %s after it was helped", got)
			}
		})
	}
}

// ADR 0045: a Task that a person completed has no session, so its conflict
// ends the run as before.
func TestAConflictOfACompletedTaskHasNoSession(t *testing.T) {
	t.Parallel()
	r := newConflict(t)
	setEnv(t, "FAKECLAUDE_EXEC", strings.Replace(mustTestEnv(t, "FAKECLAUDE_EXEC"), `$BFC crew report done -m "Wrote it." || exit 1`,
		`if [ $n = T-1 ]; then $BFC crew report done -m x; else BFC_RUN= $BFC handoff `+r.short+` T-2 --done --no-checks none -m x; fi`, 1))
	r.start()
	r.wait()
	if n := len(r.starts("T-2")); n != 1 {
		t.Errorf("T-2 had %d turns, want 1", n)
	}
	s, err := store.Open(r.dir, envOf(t)...)
	if err != nil {
		t.Fatal(err)
	}
	have, err := s.TaskWorktrees(t.Context())
	if st, _ := runDirIn(t, r.dir).readState(r.short); err != nil || len(have) != 1 || !strings.Contains(st.Message, "T-2 conflicts with "+r.short+"-payments in shared.txt") {
		t.Errorf("state = %+v, worktrees %+v, %v", st, have, err)
	}
}
