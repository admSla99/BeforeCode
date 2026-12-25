package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/store"
)

// Plan bfc-1716 T-2: the place of a crewmate for a question, where nothing
// ships.

// questionPlace is gateRepo with the worktree of a question, in whose session
// the hooks run.
func questionPlace(t *testing.T, gate string) (e gateEnv, wt string) {
	t.Helper()
	e = gateRepo(t, gate)
	s, err := store.Open(e.dir, envOf(t)...)
	if err != nil {
		t.Fatal(err)
	}
	w, err := s.AddCrewWorktree(t.Context(), "crew-ab12", "main")
	if err != nil {
		t.Fatal(err)
	}
	setEnv(t, runEnv, "crew/crew-ab12")
	return e, filepath.FromSlash(w.Path)
}

// AC-3: gate.allow lifts the table, but not that nothing leaves a question.
func TestNothingShipsFromAQuestion(t *testing.T) {
	t.Parallel()
	e, wt := questionPlace(t, "gate:\n  allow: [git, gh, bfc, npm, curl]\n")
	for _, command := range []string{
		"git commit -m x", "rtk git commit -m x", "git push origin HEAD:refs/heads/copy", "rtk git push", "git branch copy", "git switch -c copy",
		"gh pr create --fill", "rtk gh pr create --fill", "npm publish",
		"bfc new Copy", "bfc comment " + e.short + " -m x", "rtk bfc claim " + e.short, "bfc handoff " + e.short + " T-1 -m x", "bfc crew allow crew-ab12", "bfc config set crewmate.max_cost 50",
	} {
		if decision, reason := shell(t, wt, command).decision(t); decision != "deny" || !strings.Contains(reason, "nothing leaves a question") || !strings.Contains(reason, "bfc crew report") {
			t.Errorf("%q: %q, %q; want the denial of the question", command, decision, reason)
		}
	}
	for command, rule := range map[string]string{"bfc approve " + e.short: "no Gate", "cat " + filepath.ToSlash(filepath.Join(e.dir, "main.go")): "no path outside", "cat " + filepath.ToSlash(filepath.Join(e.wt, "x")): "no path outside"} {
		if decision, reason := shell(t, wt, command).decision(t); decision != "deny" || !strings.Contains(reason, rule) {
			t.Errorf("%q: %q, %q; want %q", command, decision, reason, rule)
		}
	}
	// What a Task runs without asking runs here too, and gate.allow counts for
	// the rest of the table.
	for _, command := range []string{"go test ./...", "rtk go test ./...", "git log -3", "gh run view 5 --log", "bfc show " + e.short, "bfc crew report answer --sure high -m x", "curl http://localhost", "git add -A"} {
		if decision, reason := shell(t, wt, command).decision(t); decision != "allow" {
			t.Errorf("%q: %q, %q; want it allowed", command, decision, reason)
		}
	}
	log := readFile(t, filepath.Join(string(runDirIn(t, e.dir)), "crew", "gate.log"))
	if !strings.Contains(log, `"session":"crew/crew-ab12"`) || !strings.Contains(log, "git commit") {
		t.Errorf("gate.log:\n%s", log)
	}
	// The rule is of the question alone: a Task may commit.
	setEnv(t, runEnv, e.short+"/T-1")
	if decision, reason := shell(t, e.wt, "git commit -m x").decision(t); decision != "allow" {
		t.Errorf("a commit of a Task: %q, %q", decision, reason)
	}
}

// AC-2: a question edits in its worktree without an approved plan, and nowhere
// else.
func TestAQuestionEditsOnlyInItsWorktree(t *testing.T) {
	t.Parallel()
	e, wt := questionPlace(t, "")
	mustBfcAsPerson(t, e.dir, "close", e.short) // no plan allows an edit now
	for _, path := range []string{filepath.Join(wt, "main.go"), "main.go", filepath.Join(wt, "sub", "new.go")} {
		if reason, denied := runHook(t, wt, "Edit", edit(path)).denied(t); denied {
			t.Errorf("an edit of %s is denied: %s", path, reason)
		}
	}
	for path, want := range map[string]string{
		filepath.Join(e.dir, "main.go"): "outside the worktree", filepath.Join(e.wt, "main.go"): "outside the worktree",
		filepath.Join("..", "crew-cd34", "x"): "outside the worktree", filepath.Join(wt, ".git"): "inside the .git",
	} {
		if reason, denied := runHook(t, wt, "Edit", edit(path)).denied(t); !denied || !strings.Contains(reason, want) {
			t.Errorf("an edit of %s: denied = %t, %q; want %q", path, denied, reason, want)
		}
	}
	// Only the place that bfc makes for a question is one: not a worktree of the
	// developer that is only named alike.
	own := filepath.Join(t.TempDir(), "crew", "crew-ab12")
	gitIn(t, e.dir, "worktree", "add", "-q", "--detach", own)
	if _, denied := runHook(t, own, "Edit", edit(filepath.Join(own, "main.go"))).denied(t); !denied {
		t.Error("an edit in the developer's own worktree needs no plan")
	}
	if _, denied := runHook(t, e.dir, "Edit", edit(filepath.Join(wt, "main.go"))).denied(t); !denied {
		t.Error("an edit in the worktree of a question from the developer's checkout needs no plan")
	}
}

// mustBfcAsPerson is mustBfc from the developer's terminal.
func mustBfcAsPerson(t *testing.T, dir string, args ...string) {
	t.Helper()
	mark := mustTestEnv(t, runEnv)
	setEnv(t, runEnv, "")
	mustBfc(t, dir, args...)
	setEnv(t, runEnv, mark)
}

// AC-16: bfc doctor names a worktree of a question that belongs to none, and
// removes nothing.
func TestDoctorNamesAWorktreeWithoutAQuestion(t *testing.T) {
	t.Parallel()
	e, wt := questionPlace(t, "")
	setEnv(t, runEnv, "")
	d := runDirIn(t, e.dir)
	out, _ := bfcIn(t, e.dir, "doctor", "--fix")
	if !strings.Contains(out, "warn  questions") || !strings.Contains(out, filepath.ToSlash(wt)+" belongs to no crewmate") {
		t.Errorf("bfc doctor:\n%s", out)
	}
	if _, err := os.Stat(wt); err != nil {
		t.Errorf("bfc doctor removed the worktree: %v", err)
	}
	if err := d.writeRecord(questionDir, "crew-ab12", taskRecord{}); err != nil {
		t.Fatal(err)
	}
	if out, _ := bfcIn(t, e.dir, "doctor"); !strings.Contains(out, "ok    questions") {
		t.Errorf("bfc doctor with its crewmate:\n%s", out)
	}
}
