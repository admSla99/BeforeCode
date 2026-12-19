package tui

import (
	"slices"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/core"
)

// mergeWaiting is a plan of Ada's that waits only for the merge of PR #12.
func mergeWaiting() core.Waiting {
	w := waitingOnAda()
	w.Merges = []core.WaitingMerge{{PlanRef: core.PlanRef{ShortID: "bfc-9d4q", Title: "Refund flow"}, PR: 12}}
	return w
}

// mergeSummary is what the summary of that plan shows.
func mergeSummary() core.MergeSummary {
	return core.MergeSummary{
		PlanRef: core.PlanRef{ShortID: "bfc-9d4q", Title: "Refund flow"}, PR: 12,
		Criteria: []core.MergeCriterion{
			{Criterion: core.Criterion{ID: "AC-1", Text: "A refund returns the money to the card."}, Status: core.Met},
			{Criterion: core.Criterion{ID: "AC-2", Text: "A refund older than 90 days is refused."}, Status: core.CannotVerify},
			{Criterion: core.Criterion{ID: "AC-3", Text: "Every refund is logged."}},
		},
		Tasks: []core.MergeTask{
			{Task: core.Task{ID: "T-1", Text: "Add the refund client."}, Recorded: true, Evidence: core.Evidence{
				Checks: []core.EvidenceCheck{{Command: "go test ./internal/refund", Result: core.CheckPassed}}}},
			{Task: core.Task{ID: "T-2", Text: "Log each refund."}},
		},
		Verdict:       core.VerdictPass,
		ReviewSummary: "The change follows the plan.",
		Advice:        []core.ReviewFinding{{Severity: core.ReviewAdvice, File: "internal/refund/log.go", Line: 31, Text: "Name the field by its unit."}},
		NotDone:       []string{"T-1: the retry after a timeout"},
	}
}

// Issue #234 AC-1: a plan that waits for its merge is a Merge line under
// Ready for you with its pull request, and counts among the things that need
// the person.
func TestInboxListsAMergeUnderReadyForYou(t *testing.T) {
	f := &fakePlans{waiting: mergeWaiting()}
	golden(t, runInbox(t, f, 80, 24, "5 things need you."))
}

// Issue #234 AC-2: enter on a Merge line reads the summary of that plan and
// pull request and shows it: each criterion with its verdict, each Task's
// Evidence, the review and what is not done.
func TestInboxEnterOpensTheMergeSummary(t *testing.T) {
	f := &fakePlans{waiting: mergeWaiting(), summary: mergeSummary()}
	tm := newTestModel(t, NewInbox(f, testTheme), 80, 24)
	waitFor(t, tm, "5 things need you.")
	send(tm, "down", "down", "down", "enter")
	waitFor(t, tm, "Acceptance criteria")
	got := screen(t, tm)
	if want := []string{"bfc-9d4q #12"}; !slices.Equal(f.summaries, want) {
		t.Errorf("summaries read = %q, want %q", f.summaries, want)
	}
	golden(t, got)
}

// Issue #234 AC-2: esc leaves the summary for the Inbox, and a line that is
// not a Merge line still opens its plan.
func TestInboxEscClosesTheMergeSummary(t *testing.T) {
	f := &fakePlans{waiting: mergeWaiting(), summary: mergeSummary()}
	tm := newTestModel(t, NewInbox(f, testTheme), 80, 24)
	waitFor(t, tm, "5 things need you.")
	send(tm, "down", "down", "down", "enter")
	waitFor(t, tm, "Acceptance criteria")
	send(tm, "esc")
	got := screen(t, tm)
	if !strings.Contains(got, "Ready for you") || strings.Contains(got, "Acceptance criteria") {
		t.Errorf("esc did not return to the Inbox:\n%s", got)
	}
}
