package core

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
)

// PlanWork is what WaitingOn and WorkOf need to know of one plan: its
// status, its Messages in ULID order and the check that counts for each
// pull request (PullRequestChecks); for WorkOf also its labels and plan.md.
// Handoffs are the Handoffs of its Paused Tasks, which WorkOf reads for the
// first line of each and WaitingOn for the Questions a Blocked Task waits on.
// For a draft, WaitingOn reads Plan to tell whether it is ready to submit;
// the caller leaves it nil while plan.md is still the template, which only
// the caller can read.
type PlanWork struct {
	ID       ulid.ULID
	ShortID  string
	Title    string
	Labels   []string
	Status   Status
	Messages []Message
	Checks   []PullRequestCheck
	Plan     []byte    // plan.md
	Handoffs []Handoff // at least the latest Handoff of each Paused Task
	// Reviews are the Change reviews and PullRequests the pull requests of
	// the plan, read only for a plan that may be ready to merge (MergeReady).
	Reviews      []ChangeReview
	PullRequests []PullRequest
}

// PlanRef names a plan in a list.
type PlanRef struct {
	ID      ulid.ULID
	ShortID string
	Title   string
}

// WaitingFinding is a Finding on one of the person's plans.
type WaitingFinding struct {
	PlanRef
	Finding Finding
}

// WaitingQuestion is an open Question addressed to the person. Blocks lists
// the Blocked Tasks that wait for its answer (BlockedTasks), in Task ID
// order; it is empty for a Question that blocks no Task. Grill says it is a
// Question of the plan's Grill (IsGrillQuestion), the only kind a person may
// skip (CheckSkip).
type WaitingQuestion struct {
	PlanRef
	Message Message
	Blocks  []string
	Grill   bool
}

// WaitingBlocked is a Blocked Task of the person (BlockedItems): the Task, its
// text when plan.md is among the PlanWork, the first line of its latest
// Handoff and the ULIDs of the open Questions it waits for, none when its
// agent stopped on a failure.
type WaitingBlocked struct {
	PlanRef
	Task      string
	Text      string
	Note      string
	Questions []string
}

// Waiting is what waits on one person: the Inbox and Prime's Waiting on
// you. The lists are never nil.
type Waiting struct {
	Findings  []WaitingFinding
	Reviews   []PlanRef
	Questions []WaitingQuestion
	// Merges are the plans whose work is done and whose pull request is
	// open (MergeReady), on the plans the person wrote.
	Merges []WaitingMerge
	// Blocked are the Paused Tasks that wait on a person (BlockedItems).
	Blocked []WaitingBlocked
	// Submits are the drafts the person wrote that wait only for them to
	// submit (ReadyToSubmit, #265).
	Submits []WaitingSubmit
	// Limit is work of this clone that waits at the limit of the Claude
	// subscription until a person resumes it, nil without one. WaitingOn cannot
	// know it: the caller adds it.
	Limit *WaitingLimit
}

// WaitingLimit is one item, however many Crewmates wait.
type WaitingLimit struct {
	Since time.Time
	// Reset is when the limit resets, nil when that is not known.
	Reset *time.Time
	// Waiting is what waits: Crewmates, and steps of the Runner after the last
	// Task of a plan.
	Waiting []string
	// Command starts it.
	Command string
}

// Text says what waits, in one line.
func (l WaitingLimit) Text() string {
	names, more := l.Waiting, ""
	if len(names) > 3 {
		names, more = names[:3], fmt.Sprintf(" and %d more", len(names)-3)
	}
	reset := ""
	if l.Reset != nil {
		reset = ", which resets at " + l.Reset.Local().Format("2006-01-02 15:04") + ","
	}
	return "The limit of the Claude subscription" + reset + " keeps " + strings.Join(names, ", ") + more + " waiting; " + l.Command + " starts it."
}

// WaitingSubmit is a draft that waits for its author to submit it. Open is
// how many Questions to others are still open; they keep it from an
// Approval, not from the submit.
type WaitingSubmit struct {
	PlanRef
	Open int
}

// Empty reports whether nothing waits.
func (w Waiting) Empty() bool {
	return len(w.Findings) == 0 && len(w.Reviews) == 0 && len(w.Questions) == 0 && len(w.Merges) == 0 && len(w.Blocked) == 0 && len(w.Submits) == 0 && w.Limit == nil
}

// ReadyToSubmit reports whether the draft pl waits only for p to submit it:
// p wrote it, no open Question among open is addressed to p, so the Grill is
// finished, and its plan.md passes CheckSubmit. A Plan left nil, as the
// caller does while plan.md is the template, is not ready.
func ReadyToSubmit(p Person, pl PlanWork, open []Message) bool {
	return pl.Status.State == StateDraft &&
		!slices.ContainsFunc(open, func(q Message) bool { return toPerson(q, p) }) &&
		CheckSubmit(pl.Status, p, pl.Plan) == nil
}

// Waits reports whether something on a plan in state st can wait on
// someone: not when it is final (closed, done) or invalid.
func Waits(st State) bool {
	return !st.Final() && st != StateInvalid
}

// WaitingOn returns what waits on p among plans, in their order:
// the Findings that are not acknowledged on the plans p wrote, the plans in
// review p may approve now (no open Question keeps them from it), and the
// open Questions addressed to p, and the plans p wrote that wait only for
// the merge of their pull request (MergeReady), and the Blocked Tasks of
// their plans (BlockedItems), and the drafts p wrote that wait only for p to
// submit them (ReadyToSubmit). A Task being worked on (claimed) never waits
// on anyone: it shows in WorkOf under Now. Nothing waits on a plan that is final
// (closed or done) or invalid (see Waits).
func WaitingOn(p Person, plans []PlanWork) Waiting {
	w := Waiting{Findings: []WaitingFinding{}, Reviews: []PlanRef{}, Questions: []WaitingQuestion{}, Merges: []WaitingMerge{}, Blocked: []WaitingBlocked{}, Submits: []WaitingSubmit{}}
	for _, pl := range plans {
		if !Waits(pl.Status.State) {
			continue
		}
		ref := PlanRef{ID: pl.ID, ShortID: pl.ShortID, Title: pl.Title}
		if samePerson(p, pl.Status.Author) {
			for _, f := range Findings(pl.Checks) {
				if !f.Acknowledged {
					w.Findings = append(w.Findings, WaitingFinding{ref, f})
				}
			}
		}
		if pr, ok := MergeReady(pl); ok && samePerson(p, pl.Status.Author) {
			w.Merges = append(w.Merges, WaitingMerge{ref, pr})
		}
		open := OpenQuestions(pl.Messages)
		if pl.Status.State == StateInReview && CheckApprove(pl.Status, p) == nil && CheckOpenQuestions(pl.Status, open) == nil {
			w.Reviews = append(w.Reviews, ref)
		}
		if ReadyToSubmit(p, pl, open) {
			w.Submits = append(w.Submits, WaitingSubmit{ref, len(open)})
		}
		blocked := BlockedTasks(pl.Status, pl.Handoffs, pl.Messages)
		w.Blocked = append(w.Blocked, BlockedItems(p, ref, pl, blocked)...)
		for _, q := range open {
			if toPerson(q, p) {
				w.Questions = append(w.Questions, WaitingQuestion{ref, q, blocking(blocked, q), IsGrillQuestion(q, pl.Status.Author.Email)})
			}
		}
	}
	return w
}

// blocking returns the IDs of the Tasks in blocked that wait for q, in Task
// order.
func blocking(blocked map[string][]Message, q Message) []string {
	var tasks []string
	for task, qs := range blocked {
		if slices.ContainsFunc(qs, func(b Message) bool { return b.ID == q.ID }) {
			tasks = append(tasks, task)
		}
	}
	slices.SortFunc(tasks, CompareTaskIDs)
	return tasks
}

// CompareTaskIDs orders Task IDs by number: T-2 before T-10.
func CompareTaskIDs(a, b string) int {
	na, _ := strconv.Atoi(strings.TrimPrefix(a, "T-"))
	nb, _ := strconv.Atoi(strings.TrimPrefix(b, "T-"))
	return na - nb
}
