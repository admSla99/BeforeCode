package core

import (
	"fmt"
	"slices"
)

// WaitingMerge is a plan on which the person only has to merge its open
// pull request (issue #234): every Task is completed and the last Change
// review passed.
type WaitingMerge struct {
	PlanRef
	PR int
}

// MergeReady returns the open pull request the author of pl may merge now:
// the plan is in progress, has Tasks and all are completed, the newest
// Change review (by ULID, among pl.Reviews) passed, and a pull request of
// pl.PullRequests is open; the newest of those when several are. A plan that
// is done or closed is no longer ready, and neither is one whose pull
// request is merged or closed (ADR 0035: bfc only reads them).
func MergeReady(pl PlanWork) (pr int, ok bool) {
	if pl.Status.State != StateInProgress {
		return 0, false
	}
	views := TaskViews(pl.Status, pl.Plan)
	if len(views) == 0 || slices.ContainsFunc(views, func(v TaskView) bool { return v.State != TaskCompleted }) {
		return 0, false
	}
	if len(pl.Reviews) == 0 {
		return 0, false
	}
	last := slices.MaxFunc(pl.Reviews, func(a, b ChangeReview) int { return a.ID.Compare(b.ID) })
	if last.Verdict != VerdictPass {
		return 0, false
	}
	for _, p := range pl.PullRequests {
		if p.State == PullRequestOpen {
			pr = max(pr, p.Number)
		}
	}
	return pr, pr > 0
}

// MergeCriterion is an acceptance criterion with what the plan check of
// the pull request says of it; Status is "" when no check read it.
type MergeCriterion struct {
	Criterion
	Status CriterionStatus
}

// MergeTask is a completed Task with the Evidence of its completing
// Handoff; Recorded is false when it has none (a Handoff from before ADR
// 0039, or none at all).
type MergeTask struct {
	Task
	Evidence Evidence
	Recorded bool
}

// MergeSummary is what Enter on a Merge item shows: each criterion with the
// verdict of the plan check, each Task's Evidence, the verdict of the last
// Change review with its advice, and what is not done.
type MergeSummary struct {
	PlanRef
	PR       int
	Criteria []MergeCriterion
	Tasks    []MergeTask
	// Verdict, Advice and ReviewSummary are those of the last Change review.
	Verdict       string
	Advice        []ReviewFinding
	ReviewSummary string
	// NotDone lists what the Tasks' Evidence says is not done, each with its
	// Task, in Task order.
	NotDone []string
}

// SummarizeMerge returns the summary of pl for its pull request pr. pl needs
// the plan.md, the Handoffs, the Change reviews and the checks of the plan.
func SummarizeMerge(pl PlanWork, pr int) MergeSummary {
	s := MergeSummary{PlanRef: PlanRef{ID: pl.ID, ShortID: pl.ShortID, Title: pl.Title}, PR: pr}
	var verdicts map[string]CriterionStatus
	for _, c := range pl.Checks {
		if c.Check.PR != pr {
			continue
		}
		verdicts = map[string]CriterionStatus{}
		for _, r := range c.Check.Criteria {
			verdicts[r.ID] = r.Status
		}
	}
	for _, c := range Criteria(pl.Plan) {
		s.Criteria = append(s.Criteria, MergeCriterion{Criterion: c, Status: verdicts[c.ID]})
	}
	for _, v := range TaskViews(pl.Status, pl.Plan) {
		t := MergeTask{Task: v.Task}
		if i := slices.IndexFunc(pl.Handoffs, func(h Handoff) bool { return v.Handoff != "" && h.ID.String() == v.Handoff }); i >= 0 {
			t.Evidence, t.Recorded = pl.Handoffs[i].Evidence, pl.Handoffs[i].Evidence.Recorded()
		}
		for _, n := range t.Evidence.NotDone {
			s.NotDone = append(s.NotDone, fmt.Sprintf("%s: %s", t.ID, n))
		}
		s.Tasks = append(s.Tasks, t)
	}
	if len(pl.Reviews) > 0 {
		last := slices.MaxFunc(pl.Reviews, func(a, b ChangeReview) int { return a.ID.Compare(b.ID) })
		s.Verdict, s.ReviewSummary = last.Verdict, last.Summary
		for _, f := range last.Findings {
			if f.Severity == ReviewAdvice {
				s.Advice = append(s.Advice, f)
			}
		}
	}
	return s
}
