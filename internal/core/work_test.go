package core

import (
	"slices"
	"testing"
)

const workPlanMD = `## Tasks

- T-1: Parse the cards.
- T-2: Store the cards.
- T-3: Show the cards.
- T-4: Delete the cards.
- T-5: Export the cards.
`

func workTaskIDs[T any](items []T, id func(T) string) []string {
	out := []string{}
	for _, it := range items {
		out = append(out, id(it))
	}
	return out
}

func viewIDs(vs []TaskView) []string {
	return workTaskIDs(vs, func(v TaskView) string { return v.ID })
}

// bfc-zccm T-1, AC-3 and AC-4: the work part of the Inbox for one person,
// derived from the Task states: the plans where they hold a Claim with
// Done, Now and Next; the open Tasks; the Paused Tasks with the latest
// Handoff note.
func TestWorkOf(t *testing.T) {
	handoff := msgID("01JD3K8Q2W5V7X9Y0Z1A2B3C50")
	older := msgID("01JD3K8Q2W5V7X9Y0Z1A2B3C49")
	payments := PlanWork{
		ShortID: "bfc-aaaa", Title: "Payments", Labels: []string{"phase-3"}, Plan: []byte(workPlanMD),
		Status: Status{State: StateInProgress, Author: jana, Tasks: map[string]TaskStatus{
			"T-1": {State: TaskCompleted, Claim: Claim{Holder: ben}},
			"T-2": {State: TaskClaimed, Claim: Claim{Holder: ben, Agent: "claude-code"}},
			"T-3": {State: TaskClaimed, Claim: Claim{Holder: ada}},
			"T-4": {State: TaskPaused, Claim: Claim{Holder: ben}, Handoff: handoff.String()},
		}},
		Handoffs: []Handoff{
			{ID: older, Task: "T-4", Note: "Older note."},
			{ID: handoff, Task: "T-4", Note: "\nDeleted half of them.\n\n## Changed\nnone"},
		},
	}
	// Ben's approved plan: Ada holds nothing, its open Tasks are ready.
	refunds := PlanWork{ShortID: "bfc-bbbb", Title: "Refunds", Plan: []byte("## Tasks\n\n- T-1: Refund.\n"),
		Status: Status{State: StateApproved, Author: ben}}
	// A plan in review and a done plan: no work, even with Claims.
	review := PlanWork{ShortID: "bfc-cccc", Title: "Invoices", Plan: []byte(workPlanMD),
		Status: Status{State: StateInReview, Author: ada, Tasks: map[string]TaskStatus{"T-1": {State: TaskClaimed, Claim: Claim{Holder: ada}}}}}
	done := PlanWork{ShortID: "bfc-dddd", Title: "Shipped", Plan: []byte(workPlanMD),
		Status: Status{State: StateDone, Author: ada, Tasks: map[string]TaskStatus{"T-2": {State: TaskPaused, Claim: Claim{Holder: ada}}}}}

	w := WorkOf(ada, []PlanWork{review, payments, refunds, done})

	if len(w.Yours) != 1 {
		t.Fatalf("yours = %+v, want only bfc-aaaa", w.Yours)
	}
	y := w.Yours[0]
	if y.ShortID != "bfc-aaaa" || y.Title != "Payments" || y.State != StateInProgress || !slices.Equal(y.Labels, []string{"phase-3"}) {
		t.Errorf("plan line = %+v", y)
	}
	if got := viewIDs(y.Done); !slices.Equal(got, []string{"T-1"}) {
		t.Errorf("done = %v", got)
	}
	if got := viewIDs(y.Now); !slices.Equal(got, []string{"T-2", "T-3"}) {
		t.Errorf("now = %v, want every claimed Task", got)
	}
	if y.Now[0].Holder != ben || y.Now[0].Agent != "claude-code" || y.Now[1].Holder != ada || y.Now[0].Text != "Store the cards." {
		t.Errorf("now = %+v", y.Now)
	}
	if got := viewIDs(y.Next); !slices.Equal(got, []string{"T-5"}) {
		t.Errorf("next = %v, want the open Tasks in plan.md order", got)
	}

	ready := workTaskIDs(w.Ready, func(r WorkTask) string { return r.ShortID + " " + r.Task.ID })
	if !slices.Equal(ready, []string{"bfc-aaaa T-5", "bfc-bbbb T-1"}) {
		t.Errorf("ready = %v", ready)
	}
	if len(w.Paused) != 1 || w.Paused[0].ShortID != "bfc-aaaa" || w.Paused[0].Task.ID != "T-4" ||
		w.Paused[0].Task.Holder != ben || w.Paused[0].Note != "Deleted half of them." {
		t.Errorf("paused = %+v, want T-4 by Ben with the latest note's first line", w.Paused)
	}
	if w.Alone {
		t.Errorf("Alone with Jana's and Ben's plans")
	}
}

// The footer hint: Alone when no plan has an author or Claim holder other
// than the person.
func TestWorkOfAlone(t *testing.T) {
	mine := PlanWork{ShortID: "bfc-aaaa", Plan: []byte(workPlanMD),
		Status: Status{State: StateApproved, Author: Person{Name: "Ada", Email: "ADA@example.com"},
			Tasks: map[string]TaskStatus{"T-1": {State: TaskClaimed, Claim: Claim{Holder: ada, Agent: "claude-code"}}}}}
	if w := WorkOf(ada, []PlanWork{mine}); !w.Alone {
		t.Errorf("not Alone on own plan")
	}
	// A closed plan of someone else does not count.
	closed := PlanWork{ShortID: "bfc-bbbb", Status: Status{State: StateClosed, Author: ben}}
	if w := WorkOf(ada, []PlanWork{mine, closed}); !w.Alone {
		t.Errorf("not Alone with only a closed plan of Ben")
	}
	theirs := mine
	theirs.Status.Tasks = map[string]TaskStatus{"T-2": {State: TaskPaused, Claim: Claim{Holder: ben}}}
	if w := WorkOf(ada, []PlanWork{theirs}); w.Alone {
		t.Errorf("Alone with Ben's Claim on her plan")
	}
}

// Nothing at all: the lists are empty, not nil.
func TestWorkOfEmpty(t *testing.T) {
	w := WorkOf(ada, nil)
	if w.Yours == nil || w.Ready == nil || w.Paused == nil || !w.Alone {
		t.Errorf("empty work = %+v", w)
	}
}
