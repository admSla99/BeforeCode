package core

import (
	"errors"
	"testing"
)

const twoTasks = "## Tasks\n\n- T-1: first\n- T-2: second\n"

func withTasks(state State, tasks map[string]TaskState) Status {
	st := status(state)
	st.Tasks = map[string]TaskStatus{}
	for id, s := range tasks {
		st.Tasks[id] = TaskStatus{State: s, Claim: Claim{Holder: ben}}
	}
	return st
}

func TestCheckImplement(t *testing.T) {
	t.Parallel()
	all := func(s TaskState) map[string]TaskState { return map[string]TaskState{"T-1": s, "T-2": s} }
	tests := []struct {
		name        string
		st          Status
		plan        string
		insideAgent bool
		want        error  // a sentinel the error must match, nil for any
		wantText    string // "" when Check must allow it
	}{
		{name: "approved with open Tasks", st: withTasks(StateApproved, nil), plan: twoTasks},
		{name: "in-progress with a Paused Task", st: withTasks(StateInProgress, map[string]TaskState{"T-1": TaskCompleted, "T-2": TaskPaused}), plan: twoTasks},
		{name: "in-progress with one open Task left", st: withTasks(StateInProgress, map[string]TaskState{"T-1": TaskClaimed}), plan: twoTasks},
		{name: "every Task claimed", st: withTasks(StateInProgress, all(TaskClaimed)), plan: twoTasks, wantText: "no open or Paused Task"},
		{name: "every Task completed", st: withTasks(StateInProgress, all(TaskCompleted)), plan: twoTasks, wantText: "no open or Paused Task"},
		{name: "no Tasks in plan.md", st: withTasks(StateApproved, nil), plan: "", wantText: "no open or Paused Task"},
		{name: "draft", st: withTasks(StateDraft, nil), plan: twoTasks, wantText: "approved or in-progress"},
		{name: "in-review", st: withTasks(StateInReview, nil), plan: twoTasks, wantText: "approved or in-progress"},
		{name: "invalid", st: withTasks(StateInvalid, nil), plan: twoTasks, wantText: "approved or in-progress"},
		{name: "done", st: withTasks(StateDone, nil), plan: twoTasks, wantText: "approved or in-progress"},
		{name: "closed", st: withTasks(StateClosed, nil), plan: twoTasks, wantText: "approved or in-progress"},
		{name: "not the Current plan (bfc-cvxz)", st: withTasks(StateApproved, nil), plan: twoTasks},
		{name: "inside an agent", st: withTasks(StateApproved, nil), plan: twoTasks, insideAgent: true, want: ErrGateForPeople, wantText: "person"},
		{name: "an agent is refused before the state", st: withTasks(StateDraft, nil), plan: twoTasks, insideAgent: true, want: ErrGateForPeople, wantText: "person"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := CheckImplement(tt.st, []byte(tt.plan), tt.insideAgent)
			if tt.wantText == "" {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				return
			}
			wantErr(t, err, tt.wantText)
			if tt.want != nil && !errors.Is(err, tt.want) {
				t.Errorf("error %v is not %v", err, tt.want)
			}
		})
	}
}
