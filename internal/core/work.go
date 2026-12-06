package core

import "strings"

// Work is the work part of the Inbox for one person (issue #82): the plans
// where they hold a Claim, the Tasks ready to take and the Paused Tasks. It
// is derived from the Task states, never stored. The lists are never nil.
type Work struct {
	Yours  []YourPlan
	Ready  []WorkTask
	Paused []PausedTask
	// Alone is set when no plan that can still have work has an author or
	// a Claim holder other than the person: the Inbox then says so.
	Alone bool
}

// YourPlan is a plan where the person holds a Claim, with its Tasks by
// state, each list in plan.md order.
type YourPlan struct {
	PlanRef
	Labels []string
	State  State
	Done   []TaskView // completed
	Now    []TaskView // claimed, by anyone
	Next   []TaskView // open
}

// WorkTask is a Task of a plan in a list.
type WorkTask struct {
	PlanRef
	Task TaskView
}

// PausedTask is a Paused Task with the first line of its latest Handoff
// note ("" when that Handoff is not among the plan's Handoffs).
type PausedTask struct {
	WorkTask
	Note string
}

// WorkOf returns the work of p among plans, in their order. Only approved
// and in-progress plans have work (HasWork): Yours are those where p holds
// a claimed Task, Ready their open Tasks and Paused their Paused Tasks.
func WorkOf(p Person, plans []PlanWork) Work {
	w := Work{Yours: []YourPlan{}, Ready: []WorkTask{}, Paused: []PausedTask{}, Alone: true}
	for _, pl := range plans {
		if !Waits(pl.Status.State) {
			continue
		}
		if !samePerson(p, pl.Status.Author) {
			w.Alone = false
		}
		for _, ts := range pl.Status.Tasks {
			if !samePerson(p, ts.Claim.Holder) {
				w.Alone = false
			}
		}
		if !HasWork(pl.Status.State) {
			continue
		}
		ref := PlanRef{ID: pl.ID, ShortID: pl.ShortID, Title: pl.Title}
		y := YourPlan{PlanRef: ref, Labels: pl.Labels, State: pl.Status.State}
		mine := false
		for _, v := range TaskViews(pl.Status, pl.Plan) {
			switch v.State {
			case TaskCompleted:
				y.Done = append(y.Done, v)
			case TaskClaimed:
				y.Now = append(y.Now, v)
				mine = mine || samePerson(p, v.Holder)
			case TaskOpen:
				y.Next = append(y.Next, v)
				w.Ready = append(w.Ready, WorkTask{ref, v})
			case TaskPaused:
				w.Paused = append(w.Paused, PausedTask{WorkTask{ref, v}, handoffSummary(pl.Handoffs, v.Handoff)})
			}
		}
		if mine {
			w.Yours = append(w.Yours, y)
		}
	}
	return w
}

// handoffSummary returns the first non-empty line of the note of the
// Handoff with ULID id among hs.
func handoffSummary(hs []Handoff, id string) string {
	for _, h := range hs {
		if id == "" || h.ID.String() != id {
			continue
		}
		for line := range strings.Lines(h.Note) {
			if s := strings.TrimSpace(line); s != "" {
				return s
			}
		}
	}
	return ""
}
