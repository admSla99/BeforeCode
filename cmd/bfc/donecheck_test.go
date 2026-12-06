package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/core"
)

const (
	prHead    = "9f2c4b1e0d8a7c6b5a49382716f5e4d3c2b1a090"
	oldHead   = "1111111111111111111111111111111111111111"
	metResult = `{"criteria": {"AC-1": "met"}, "out_of_scope": [], "summary": "All met."}`
)

// configCheck adds a check section to the config of the repository dir.
func configCheck(t *testing.T, dir, section string) {
	t.Helper()
	cfg := filepath.Join(dir, ".beforecode", "config.yaml")
	writeFile(t, cfg, readFile(t, cfg)+"\ncheck:\n"+section)
}

// checkAtHead records result as a check of pull request pr at head.
func checkAtHead(t *testing.T, dir, short, pr, head, result string) string {
	t.Helper()
	return strings.TrimSpace(mustStdin(t, dir, result, "check", "record", short, "--pr", pr, "--head", head, "--base", "1a7e"))
}

// openPR is pull request 7 of the plan short, open at prHead.
func openPR(short string) fakePR {
	return fakePR{Number: 7, State: "OPEN", HeadRefName: short + "-payments", HeadRefOid: prHead}
}

// ghCalls is what the fake gh logged, "" when it never ran.
func ghCalls(t *testing.T, log string) string {
	t.Helper()
	data, err := os.ReadFile(log)
	if os.IsNotExist(err) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// Plan bfc-6ds2 AC-1: without a check section bfc done only warns, and
// does not start gh.
func TestDoneWithoutACheckSectionDoesNotStartGh(t *testing.T) {
	t.Parallel()
	dir, short, _ := claimedPlan(t)
	log := useFakeGh(t, openPR("bfc-none"))

	out := mustBfc(t, dir, "done", short)

	if !strings.Contains(out, short+"  done") {
		t.Errorf("output:\n%s", out)
	}
	if calls := ghCalls(t, log); calls != "" {
		t.Errorf("bfc ran gh:\n%s", calls)
	}
}

// Plan bfc-6ds2 AC-3, AC-4, AC-5: with a required check, bfc done refuses
// until the newest check of each pull request is of the current plan.md and
// head and has nothing that waits, and succeeds after an Acknowledgement.
func TestARequiredCheckHoldsBackDone(t *testing.T) {
	t.Parallel()
	dir, short, _ := claimedPlan(t)
	configCheck(t, dir, "  required: true\n")
	useFakeGh(t, openPR(short))

	refused := func(want ...string) {
		t.Helper()
		out, err := bfcIn(t, dir, "done", short, "--yes")
		if err == nil {
			t.Fatalf("done succeeded:\n%s", out)
		}
		for _, w := range append(want, "--skip-check") {
			if !strings.Contains(out, w) {
				t.Errorf("refusal lacks %q:\n%s", w, out)
			}
		}
	}
	refused("pull request #7 has no plan check")

	checkAtHead(t, dir, short, "7", oldHead, metResult)
	refused("checked commit 1111111, not its head 9f2c4b1")

	checkAtHead(t, dir, short, "7", prHead, sampleResult)
	refused("2 Findings that nobody acknowledged")

	checkAtHead(t, dir, short, "7", prHead, `{"criteria": {"AC-1": "cannot-verify"}, "out_of_scope": [], "summary": "?"}`)
	refused("1 criterion it could not verify (AC-1)")

	check := checkAtHead(t, dir, short, "7", prHead, `{"criteria": {"AC-1": "cannot-verify"}, "out_of_scope": [], "summary": "?"}`)
	mustBfc(t, dir, "acknowledge", check, "-m", "Verified by hand.")
	if out := mustBfc(t, dir, "done", short, "--yes"); !strings.Contains(out, short+"  done") {
		t.Errorf("done after the Acknowledgement:\n%s", out)
	}
}

// Plan bfc-6ds2 AC-4: a check of an older plan.md does not count.
func TestARequiredCheckOfAnOlderPlanDoesNotCount(t *testing.T) {
	t.Parallel()
	dir, short, id := claimedPlan(t)
	configCheck(t, dir, "  required: true\n")
	useFakeGh(t, openPR(short))
	checkAtHead(t, dir, short, "7", prHead, metResult)
	// Another plan.md returns the plan to review; approved again, it makes
	// the check stale.
	writeRef(t, dir, "plan", map[string][]byte{core.PlanDir(id) + "/plan.md": []byte(twoTasksPlan + "\nMore context.\n")})
	as(t, dir, janaP)
	mustBfc(t, dir, "approve", short)
	as(t, dir, adaP)

	out, err := bfcIn(t, dir, "done", short, "--yes")
	if err == nil || !strings.Contains(out, "checked an older plan.md") {
		t.Errorf("done with a stale check: %v\n%s", err, out)
	}
}

// Plan bfc-6ds2 AC-6: a pull request closed without merging does not count,
// and a plan without pull requests is not held back.
func TestARequiredCheckSkipsClosedPullRequestsAndPlansWithout(t *testing.T) {
	t.Parallel()
	dir, short, _ := claimedPlan(t)
	configCheck(t, dir, "  required: true\n")
	closed := openPR(short)
	closed.State = "CLOSED"
	useFakeGh(t, closed)
	if out := mustBfc(t, dir, "done", short, "--yes"); !strings.Contains(out, short+"  done") {
		t.Errorf("done with only a closed pull request:\n%s", out)
	}

	dir, short, _ = claimedPlan(t)
	configCheck(t, dir, "  required: true\n")
	if out := mustBfc(t, dir, "done", short, "--yes"); !strings.Contains(out, short+"  done") {
		t.Errorf("done without pull requests:\n%s", out)
	}
}

// Plan bfc-6ds2 AC-7, AC-8: without gh a required check refuses and says
// why; --skip-check marks the plan done without gh, and the reason is
// stored and shown.
func TestSkipCheckMarksAPlanDoneWithTheReason(t *testing.T) {
	t.Parallel()
	dir, short, id := claimedPlan(t)
	configCheck(t, dir, "  required: true\n")
	setEnv(t, ghEnv, filepath.Join(t.TempDir(), "no-gh-here"))

	out, err := bfcIn(t, dir, "done", short, "--yes")
	if err == nil || !strings.Contains(out, "gh, the GitHub CLI, is not installed") || !strings.Contains(out, "--skip-check") {
		t.Fatalf("done without gh: %v\n%s", err, out)
	}

	log := useFakeGh(t, openPR(short))
	out = mustBfc(t, dir, "done", short, "--yes", "--skip-check", "Docs only, nothing to check.")
	if !strings.Contains(out, short+"  done") {
		t.Errorf("output:\n%s", out)
	}
	if calls := ghCalls(t, log); calls != "" {
		t.Errorf("--skip-check ran gh:\n%s", calls)
	}
	e := last(t, dir, id)
	if e.Type != core.Done || !e.SkipCheck || e.Message == "" {
		t.Fatalf("event = %+v", e)
	}
	msg := gitIn(t, dir, "show", plansRef+":"+core.PlanDir(id)+"/messages/"+e.Message+".md")
	if !strings.HasSuffix(msg, "Docs only, nothing to check.") {
		t.Errorf("message:\n%s", msg)
	}
	if show := mustBfc(t, dir, "show", short); !strings.Contains(show, "done without a plan check: Docs only, nothing to check.") {
		t.Errorf("bfc show does not say the check was skipped:\n%s", show)
	}
}

// Plan bfc-6ds2 AC-9: the reason of --skip-check is the note; -m with it is
// refused, and so is an empty reason.
func TestSkipCheckRefusesAnotherNoteAndAnEmptyReason(t *testing.T) {
	t.Parallel()
	dir, short, _ := claimedPlan(t)
	for _, args := range [][]string{
		{"done", short, "--yes", "--skip-check", "Docs only.", "-m", "Shipped."},
		{"done", short, "--yes", "--skip-check", " "},
	} {
		if out, err := bfcIn(t, dir, args...); err == nil {
			t.Errorf("bfc %s succeeded:\n%s", strings.Join(args, " "), out)
		}
	}
	if got := state(t, dir, short); got != "in-progress" {
		t.Errorf("state = %s", got)
	}
}
