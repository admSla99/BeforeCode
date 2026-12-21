package core

import (
	"slices"
	"testing"
)

// Issue #235 AC-1, AC-2, AC-3: a running Task never waits on anyone; a
// Paused Task whose agent stopped on a failure, or that waits for a Question
// to its author, shows as Blocked with the first line of its Handoff; a Task
// a person put down, or one whose Question is answered, does not.
func TestWaitingOnBlockedTasks(t *testing.T) {
	t.Parallel()
	const planMD = "## Tasks\n\n- T-1: Parse.\n- T-2: Store.\n- T-3: Show.\n- T-4: Delete.\n- T-5: Export.\n- T-6: Sync.\n"
	asked := msgID("01JD3K8Q2W5V7X9Y0Z1A2B3C40")
	answer := msgID("01JD3K8Q2W5V7X9Y0Z1A2B3C41")
	hID := func(n string) string { return "01JD3K8Q2W5V7X9Y0Z1A2B3C" + n }
	handoff := func(n, task string, by Person, agent, note string) Handoff {
		return Handoff{ID: msgID(hID(n)), Task: task, Author: by, Agent: agent, Note: note}
	}
	pl := func(author Person, msgs ...Message) PlanWork {
		return PlanWork{ShortID: "bfc-aaaa", Title: "Payments", Plan: []byte(planMD), Messages: msgs,
			Status: Status{State: StateInProgress, Author: author, Tasks: map[string]TaskStatus{
				"T-1": {State: TaskClaimed, Claim: Claim{Holder: ada, Agent: "claude"}},
				"T-2": {State: TaskPaused, Handoff: hID("50")},
				"T-3": {State: TaskPaused, Handoff: hID("51")},
				"T-4": {State: TaskPaused, Handoff: hID("52")},
				"T-5": {State: TaskPaused, Handoff: hID("53")},
				"T-6": {State: TaskPaused, Handoff: hID("54")},
			}},
			Handoffs: []Handoff{
				handoff("50", "T-2", ada, "claude", "\nThe session ended with an error: exit 1.\n\nIts worktree stays."),
				handoff("51", "T-3", ada, "claude", "Stopped.\n\n## Questions\n"+asked.String()),
				handoff("52", "T-4", ada, "", "Putting this down for today."),
				handoff("53", "T-5", ben, "claude", "Merging conflicts in a.go."),
				handoff("54", "T-6", ada, "claude", "Stopped.\n\n## Questions\n"+asked.String()),
			}}
	}
	question := Message{ID: asked, Author: ben, To: []string{"ada@example.com"}, Body: "Which format?"}
	taskIDs := func(w Waiting) []string {
		var out []string
		for _, b := range w.Blocked {
			out = append(out, b.Task)
		}
		return out
	}

	w := WaitingOn(ada, []PlanWork{pl(ada, question)})
	if got, want := taskIDs(w), []string{"T-2", "T-3", "T-5", "T-6"}; !slices.Equal(got, want) {
		t.Fatalf("Blocked = %v, want %v: not T-1 (running), not T-4 (a person's Handoff)", got, want)
	}
	if b := w.Blocked[0]; b.Note != "The session ended with an error: exit 1." || b.Text != "Store." || b.ShortID != "bfc-aaaa" || len(b.Questions) != 0 {
		t.Errorf("a failure = %+v, want the first non-empty line of its Handoff, the Task text and no Question", b)
	}
	if b := w.Blocked[1]; b.Note != "Stopped." || !slices.Equal(b.Questions, []string{asked.String()}) {
		t.Errorf("a Task that waits for a Question = %+v, want the Question it names", b)
	}
	if len(w.Questions) != 1 || !slices.Equal(w.Questions[0].Blocks, []string{"T-3", "T-6"}) {
		t.Errorf("the Question = %+v, want it to show with the Tasks it blocks", w.Questions)
	}

	answered := Message{ID: answer, Author: ada, ReplyTo: asked.String(), Body: "JSON"}
	if got, want := taskIDs(WaitingOn(ada, []PlanWork{pl(ada, question, answered)})), []string{"T-2", "T-5"}; !slices.Equal(got, want) {
		t.Errorf("after the answer Blocked = %v, want %v: a Task its Question was answered for is free again", got, want)
	}
	// Ben wrote the plan and its Question is to Ada, not to him: he sees the
	// failures of every agent on it. Ada, who wrote none of it, sees the
	// failure her own clone's agent stopped on.
	if got, want := taskIDs(WaitingOn(ben, []PlanWork{pl(ben, question)})), []string{"T-2", "T-5"}; !slices.Equal(got, want) {
		t.Errorf("Blocked for the plan author = %v, want %v", got, want)
	}
	if got, want := taskIDs(WaitingOn(ada, []PlanWork{pl(ben, question)})), []string{"T-2"}; !slices.Equal(got, want) {
		t.Errorf("Blocked for the person whose agent stopped = %v, want %v", got, want)
	}
	if got := taskIDs(WaitingOn(jana, []PlanWork{pl(ben, question)})); len(got) != 0 {
		t.Errorf("Blocked for a bystander = %v, want none", got)
	}
}
