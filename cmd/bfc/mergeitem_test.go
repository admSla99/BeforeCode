package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

const passingCriteria = `{"criteria": {"AC-1": "met"}, "out_of_scope": [], "summary": "AC-1 is met."}`

// mergeReadyPlan is Ada's plan in dir with both Tasks completed (T-1 with a
// reading, T-2 with a reason for none and what is not done), a passing
// Change review with one piece of advice, and a plan check of PR 12.
func mergeReadyPlan(t *testing.T) (dir, short string, id ulid.ULID) {
	t.Helper()
	dir, short, id = heldPlan(t)
	mustBfc(t, dir, "evidence", "run", "--", "go", "version")
	mustBfc(t, dir, "handoff", short, "T-1", "--done", "-m", "Added the client.")
	mustBfc(t, dir, "claim", short, "T-2")
	mustBfc(t, dir, "handoff", short, "T-2", "--done", "--no-checks", "no check ran", "--not-done", "the retry", "-m", "Wired the flag.")
	recordResult(t, dir, short, "12", passingCriteria)
	writeChangeReview(t, dir, id, core.VerdictPass, core.ReviewAdvice)
	return dir, short, id
}

// writeReview adds a Change review of the plan with the verdict and one
// Review finding of the severity.
func writeChangeReview(t *testing.T, dir string, plan ulid.ULID, verdict, severity string) {
	t.Helper()
	r := core.ChangeReview{
		Author: adaP, At: time.Now(), Agent: "claude", Round: 1, Verdict: verdict,
		Head: "9f2c", Base: "1a7e", PlanBlob: planBlob(t, dir, plan),
		Findings: []core.ReviewFinding{{Severity: severity, File: "client.go", Line: 31, Text: "Name the field by its unit."}},
		Summary:  "The change follows the plan.",
	}
	id := ulid.Make()
	writeRef(t, dir, "review", map[string][]byte{core.ReviewPath(plan, id): core.EncodeChangeReview(r)})
}

type inboxMerges struct {
	Merges []struct {
		Plan    string `json:"plan"`
		ShortID string `json:"short_id"`
		Title   string `json:"title"`
		PR      int    `json:"pr"`
	} `json:"merges"`
}

func mergesOf(t *testing.T, dir string) inboxMerges {
	t.Helper()
	var got inboxMerges
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "inbox", "--json")), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

// Issue #234 AC-1, AC-4: a plan with every Task completed, a passing Change
// review and an open pull request is a Merge in bfc inbox, in --json and in
// Prime's Waiting on you; bfc only reads the pull request.
func TestInboxListsAMergeWhenTheWorkIsDone(t *testing.T) {
	t.Parallel()
	dir, short, _ := mergeReadyPlan(t)
	log := useFakeGh(t, mergedPR(short, 12, "OPEN"))

	out := mustBfc(t, dir, "inbox")
	if want := "Merges (1)\n  " + short + "  PR #12  Payments\n"; !strings.Contains(out, want) {
		t.Errorf("bfc inbox lacks %q:\n%s", want, out)
	}
	got := mergesOf(t, dir)
	if len(got.Merges) != 1 || got.Merges[0].ShortID != short || got.Merges[0].PR != 12 || got.Merges[0].Title != "Payments" || len(got.Merges[0].Plan) != 26 {
		t.Errorf("merges = %+v", got.Merges)
	}
	prime := mustBfc(t, dir, "prime")
	if want := "- Merge " + short + " Payments: "; !strings.Contains(prime, want) || !strings.Contains(prime, "pull request #12 is open") {
		t.Errorf("Waiting on you lacks the Merge:\n%s", prime)
	}
	for _, line := range strings.Split(ghCalls(t, log), "\n") {
		if strings.Contains(line, "pr merge") || strings.Contains(line, "pr comment") || strings.Contains(line, "pr edit") {
			t.Errorf("bfc wrote to GitHub: %q", line)
		}
	}
}

// Issue #234 AC-1, AC-3: no Merge while a Task is open, the last review does
// not pass, no pull request is open or gh is missing; and none once the pull
// request is merged or closed.
func TestNoMergeUntilTheWorkIsReady(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		setup func(t *testing.T, dir, short string, id ulid.ULID) []fakePR
	}{
		{"merged pull request", func(t *testing.T, dir, short string, id ulid.ULID) []fakePR {
			return []fakePR{mergedPR(short, 12, "MERGED")}
		}},
		{"closed pull request", func(t *testing.T, dir, short string, id ulid.ULID) []fakePR {
			return []fakePR{mergedPR(short, 12, "CLOSED")}
		}},
		{"pull request of another plan", func(t *testing.T, dir, short string, id ulid.ULID) []fakePR {
			return []fakePR{mergedPR("bfc-none", 12, "OPEN")}
		}},
		{"a newer blocking review", func(t *testing.T, dir, short string, id ulid.ULID) []fakePR {
			time.Sleep(2 * time.Millisecond) // a ULID made later sorts later
			writeChangeReview(t, dir, id, core.VerdictBlocking, core.ReviewBlocking)
			return []fakePR{mergedPR(short, 12, "OPEN")}
		}},
	} {
		dir, short, id := mergeReadyPlan(t)
		useFakeGh(t, c.setup(t, dir, short, id)...)
		if got := mergesOf(t, dir); len(got.Merges) != 0 {
			t.Errorf("%s: merges = %+v", c.name, got.Merges)
		}
	}

	dir, _, _ := mergeReadyPlan(t)
	setEnv(t, ghEnv, "bfc-no-such-gh")
	if got := mergesOf(t, dir); len(got.Merges) != 0 {
		t.Errorf("without gh: merges = %+v", got.Merges)
	}

	dir, short, id := heldPlan(t) // T-2 is still open
	mustBfc(t, dir, "evidence", "run", "--", "go", "version")
	mustBfc(t, dir, "handoff", short, "T-1", "--done", "-m", "Added the client.")
	writeChangeReview(t, dir, id, core.VerdictPass, core.ReviewAdvice)
	useFakeGh(t, mergedPR(short, 12, "OPEN"))
	if got := mergesOf(t, dir); len(got.Merges) != 0 {
		t.Errorf("a Task is open: merges = %+v", got.Merges)
	}
}

// Issue #234 AC-2: the TUI's summary of a Merge has each criterion with the
// verdict of the plan check, each Task's Evidence, the review's verdict with
// its advice, and what is not done.
func TestTheMergeSummaryCarriesWhatTheAuthorDecidesOn(t *testing.T) {
	t.Parallel()
	dir, short, _ := mergeReadyPlan(t)
	useFakeGh(t, mergedPR(short, 12, "OPEN"))

	s, err := tuiPlansIn(t, dir).MergeSummary(context.Background(), short, 12)

	if err != nil {
		t.Fatal(err)
	}
	if s.ShortID != short || s.PR != 12 || len(s.Criteria) == 0 || s.Criteria[0].ID != "AC-1" || s.Criteria[0].Status != core.Met {
		t.Errorf("criteria = %+v", s.Criteria)
	}
	if len(s.Tasks) != 2 || len(s.Tasks[0].Evidence.Checks) != 1 || s.Tasks[0].Evidence.Checks[0].Command != "go version" ||
		s.Tasks[1].Evidence.NoChecks != "no check ran" {
		t.Errorf("tasks = %+v", s.Tasks)
	}
	if s.Verdict != core.VerdictPass || len(s.Advice) != 1 || s.Advice[0].Text != "Name the field by its unit." {
		t.Errorf("review = %q %+v", s.Verdict, s.Advice)
	}
	if len(s.NotDone) != 1 || s.NotDone[0] != "T-2: the retry" {
		t.Errorf("not done = %q", s.NotDone)
	}
}
