package core

import (
	"testing"
)

const mergePlanMd = `# Payments

## Acceptance criteria

- AC-1: Cards are charged.
- AC-2: Refunds work.

## Tasks

- T-1: Add the client.
- T-2: Wire the flag.
`

func mergeWork() PlanWork {
	done := func(h string) TaskStatus { return TaskStatus{State: TaskCompleted, Handoff: h} }
	return PlanWork{
		ShortID: "bfc-aaaa", Title: "Payments", Plan: []byte(mergePlanMd),
		Status: Status{State: StateInProgress, Author: ada, Tasks: map[string]TaskStatus{
			"T-1": done("01JD3K8Q2W5V7X9Y0Z1A2B3C51"), "T-2": done("01JD3K8Q2W5V7X9Y0Z1A2B3C52"),
		}},
		Reviews:      []ChangeReview{{ID: msgID("01JD3K8Q2W5V7X9Y0Z1A2B3C61"), Verdict: VerdictPass}},
		PullRequests: []PullRequest{{Number: 12, State: PullRequestOpen}},
	}
}

// Issue #234 AC-1, AC-3: a plan is ready to merge when all its Tasks are
// completed, the newest Change review passed and a pull request is open;
// any other state of those takes it away again.
func TestMergeReady(t *testing.T) {
	for _, c := range []struct {
		name   string
		mutate func(*PlanWork)
		pr     int
		ok     bool
	}{
		{"everything done", func(*PlanWork) {}, 12, true},
		{"the newest of several open pull requests", func(p *PlanWork) {
			p.PullRequests = append(p.PullRequests, PullRequest{Number: 15, State: PullRequestOpen}, PullRequest{Number: 20, State: PullRequestMerged})
		}, 15, true},
		{"a Task is still claimed", func(p *PlanWork) { p.Status.Tasks["T-2"] = TaskStatus{State: TaskClaimed} }, 0, false},
		{"a Task was never taken", func(p *PlanWork) { delete(p.Status.Tasks, "T-2") }, 0, false},
		{"no review", func(p *PlanWork) { p.Reviews = nil }, 0, false},
		{"the newest review is blocking", func(p *PlanWork) {
			p.Reviews = append(p.Reviews, ChangeReview{ID: msgID("01JD3K8Q2W5V7X9Y0Z1A2B3C62"), Verdict: VerdictBlocking})
		}, 0, false},
		{"a failed round is no pass", func(p *PlanWork) { p.Reviews[0].Verdict = VerdictFailed }, 0, false},
		{"a later pass after a blocking round", func(p *PlanWork) {
			p.Reviews = []ChangeReview{
				{ID: msgID("01JD3K8Q2W5V7X9Y0Z1A2B3C63"), Verdict: VerdictPass},
				{ID: msgID("01JD3K8Q2W5V7X9Y0Z1A2B3C62"), Verdict: VerdictBlocking},
			}
		}, 12, true},
		{"no pull request", func(p *PlanWork) { p.PullRequests = nil }, 0, false},
		{"the pull request is merged", func(p *PlanWork) { p.PullRequests[0].State = PullRequestMerged }, 0, false},
		{"the pull request is closed", func(p *PlanWork) { p.PullRequests[0].State = PullRequestClosed }, 0, false},
		{"the plan is done", func(p *PlanWork) { p.Status.State = StateDone }, 0, false},
	} {
		pl := mergeWork()
		c.mutate(&pl)
		pr, ok := MergeReady(pl)
		if pr != c.pr || ok != c.ok {
			t.Errorf("%s: MergeReady = %d, %v; want %d, %v", c.name, pr, ok, c.pr, c.ok)
		}
	}
}

// Issue #234 AC-1: only the plan author is told to merge.
func TestWaitingOnListsTheMergeOfMyPlansOnly(t *testing.T) {
	mine, theirs := mergeWork(), mergeWork()
	theirs.ShortID, theirs.Status.Author = "bfc-bbbb", jana

	w := WaitingOn(ada, []PlanWork{mine, theirs})

	if len(w.Merges) != 1 || w.Merges[0].ShortID != "bfc-aaaa" || w.Merges[0].PR != 12 || w.Empty() {
		t.Errorf("merges = %+v", w.Merges)
	}
	if WaitingOn(ben, nil).Merges == nil {
		t.Errorf("Merges is nil: the lists are never nil")
	}
}

// Issue #234 AC-2: the summary has each criterion with its verdict (blank
// without a check), each Task's Evidence, the last review's verdict and
// advice, and what is not done.
func TestSummarizeMerge(t *testing.T) {
	pl := mergeWork()
	pl.Checks = []PullRequestCheck{{Check: Check{PR: 12, Criteria: []CriterionResult{{"AC-1", Met}, {"AC-2", CannotVerify}}}}}
	pl.Handoffs = []Handoff{
		{ID: msgID("01JD3K8Q2W5V7X9Y0Z1A2B3C51"), Task: "T-1", Done: true, Evidence: Evidence{
			Checks: []EvidenceCheck{{Command: "go test ./...", Result: CheckPassed}}, NotDone: []string{"the retry"}}},
		{ID: msgID("01JD3K8Q2W5V7X9Y0Z1A2B3C52"), Task: "T-2", Done: true},
	}
	pl.Reviews[0].Findings = []ReviewFinding{{Severity: ReviewAdvice, Text: "Name it better."}}
	pl.Reviews[0].Summary = "Looks fine."

	s := SummarizeMerge(pl, 12)

	if len(s.Criteria) != 2 || s.Criteria[0].ID != "AC-1" || s.Criteria[0].Status != Met || s.Criteria[1].Status != CannotVerify ||
		s.Criteria[0].Text != "Cards are charged." {
		t.Errorf("criteria = %+v", s.Criteria)
	}
	if len(s.Tasks) != 2 || !s.Tasks[0].Recorded || s.Tasks[0].Evidence.Checks[0].Command != "go test ./..." || s.Tasks[1].Recorded {
		t.Errorf("tasks = %+v", s.Tasks)
	}
	if s.Verdict != VerdictPass || len(s.Advice) != 1 || s.Advice[0].Text != "Name it better." || s.ReviewSummary != "Looks fine." {
		t.Errorf("review = %q %+v %q", s.Verdict, s.Advice, s.ReviewSummary)
	}
	if len(s.NotDone) != 1 || s.NotDone[0] != "T-1: the retry" {
		t.Errorf("not done = %q", s.NotDone)
	}
	if other := SummarizeMerge(pl, 99); other.Criteria[0].Status != "" {
		t.Errorf("a check of another pull request counted: %+v", other.Criteria)
	}
}
