package core_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/admSla99/BeforeCode/internal/core"
)

// Issue #223, ADR 0038: explicit prerequisites replace the predecessor default.
func TestTaskAfterDependencies(t *testing.T) {
	t.Parallel()
	plan := []byte("## Tasks\n- T-1: First\n- T-3: Separate\n  after: none\n- T-5: Combine\n  after: T-1, T-3\n- T-6: Last\n")
	tasks := core.TaskViews(core.Status{}, plan)
	want := [][]string{nil, nil, {"T-1", "T-3"}, {"T-5"}}
	for i, task := range tasks {
		if !reflect.DeepEqual(task.Prerequisites(), want[i]) {
			t.Errorf("%s after = %v, want %v", task.ID, task.Prerequisites(), want[i])
		}
	}
}

// Issue #223: invalid dependencies name the Task and the invalid prerequisite.
func TestValidateTaskAfterDependencies(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ after, problem string }{{"T-9", "unknown Task T-9"}, {"T-2", "itself"}, {"T-3", "below it"}, {"", "empty"}, {"none, T-1", "none"}, {"T-1,", "invalid"}} {
		t.Run(c.after, func(t *testing.T) {
			plan := strings.Replace(goodPlan, "- T-2: Handle the webhook idempotently,", "- T-2: Handle the webhook idempotently,\n  after: "+c.after+"\n- T-3: Another", 1)
			got := messages(core.ValidatePlan([]byte(plan)))
			if !strings.Contains(got, "T-2") || !strings.Contains(got, c.problem) {
				t.Fatalf("problems = %q, want T-2 and %s", got, c.problem)
			}
		})
	}
}

// Issue #223: automatic Claims take the first ready Task, including Paused ones.
func TestNextTaskWaitsForAfter(t *testing.T) {
	t.Parallel()
	plan := []byte("## Tasks\n- T-1: First\n- T-2: Dependent\n- T-3: Separate\n  after: none\n")
	st := core.Status{Tasks: map[string]core.TaskStatus{"T-1": {State: core.TaskClaimed}}}
	next, ok := core.NextTask(st, plan, nil)
	if !ok || next.ID != "T-3" {
		t.Fatalf("next = %+v, %v, want T-3", next, ok)
	}
	st.Tasks["T-1"] = core.TaskStatus{State: core.TaskCompleted}
	next, ok = core.NextTask(st, plan, nil)
	if !ok || next.ID != "T-2" {
		t.Fatalf("next = %+v, %v, want T-2", next, ok)
	}
}

// Issue #224: a Blocked Task waits for its answer, so the next Task is the
// following free one; once nothing blocks it, it is the first again.
func TestNextTaskSkipsABlockedTask(t *testing.T) {
	t.Parallel()
	plan := []byte("## Tasks\n- T-1: First\n  after: none\n- T-2: Second\n  after: none\n")
	st := core.Status{Tasks: map[string]core.TaskStatus{"T-1": {State: core.TaskPaused}}}
	q := core.Message{Body: "Which format?"}
	next, ok := core.NextTask(st, plan, map[string][]core.Message{"T-1": {q}})
	if !ok || next.ID != "T-2" {
		t.Fatalf("next = %+v, %v, want T-2 while T-1 is Blocked", next, ok)
	}
	next, ok = core.NextTask(st, plan, nil)
	if !ok || next.ID != "T-1" {
		t.Fatalf("next = %+v, %v, want the Paused T-1 once it is not Blocked", next, ok)
	}
	st.Tasks["T-2"] = core.TaskStatus{State: core.TaskCompleted}
	if next, ok := core.NextTask(st, plan, map[string][]core.Message{"T-1": {q}}); ok {
		t.Fatalf("next = %+v, want none when only a Blocked Task is left", next)
	}
}
