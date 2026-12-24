package core

import (
	"testing"

	"github.com/oklog/ulid/v2"
)

// Plan bfc-sq6g AC-1 to AC-5: whether somebody goes on with an answer
// without the First mate.
func TestAnswerTakenUp(t *testing.T) {
	t.Parallel()
	const (
		q1    = "01JEKQ0000000000000000AAAA"
		q2    = "01JEKQ0000000000000000BBBB"
		old   = "01JEKR0000000000000000CCCC"
		early = "01JEKS0000000000000000DDDD"
		hand  = "01JEKT0000000000000000EEEE"
		late  = "01JEKV0000000000000000FFFF"
	)
	ana := Person{Email: "ana@example.com"}
	ask := func(id, agent string) Message {
		return Message{ID: ulid.MustParse(id), Author: ana, Agent: agent, To: []string{ana.Email}, Body: "Which format?"}
	}
	reply := func(id, to string) Message {
		return Message{ID: ulid.MustParse(id), Author: ana, ReplyTo: to, Body: "JSON"}
	}
	note := func(id, task, text string) Handoff { return Handoff{ID: ulid.MustParse(id), Task: task, Note: text} }
	task := func(state TaskState) map[string]TaskStatus {
		return map[string]TaskStatus{"T-1": {State: state, Handoff: hand}}
	}
	named := []Handoff{note(hand, "T-1", "asked "+q1)}
	one := []Message{ask(q1, "claude-code"), reply(late, q1)}
	cases := []struct {
		name  string
		state State
		tasks map[string]TaskStatus
		hs    []Handoff
		msgs  []Message
		runs  bool
		want  bool
	}{
		{"a draft whose round has an open Question", StateDraft, nil, nil, []Message{ask(q1, "claude-code"), ask(q2, "claude-code"), reply(late, q1)}, false, true},
		{"a draft whose round is finished", StateDraft, nil, nil, one, false, false},
		{"a draft whose other Question ai has answered", StateDraft, nil, nil, []Message{ask(q1, "claude-code"),
			{ID: ulid.MustParse(q2), Agent: "claude-code", To: []string{AI, ana.Email}, Body: "Which library?"},
			{ID: ulid.MustParse(early), Agent: "claude-code", ReplyTo: q2, Body: "The one in use"}, reply(late, q1)}, false, false},
		{"a Question a person asked on a draft with an open round", StateDraft, nil, nil, []Message{ask(q1, ""), ask(q2, "claude-code"), reply(late, q1)}, false, false},
		{"an open round on a plan that is no draft", StateInProgress, nil, nil, []Message{ask(q1, "claude-code"), ask(q2, "claude-code"), reply(late, q1)}, false, false},
		{"a Blocked Task that nobody takes up", StateInProgress, task(TaskPaused), named, one, false, false},
		{"a Blocked Task that is taken up", StateInProgress, task(TaskPaused), named, one, true, true},
		{"a Blocked Task that another Question still blocks", StateInProgress, task(TaskPaused), []Handoff{note(hand, "T-1", q1+" "+q2)}, []Message{ask(q1, "claude-code"), ask(q2, "claude-code"), reply(late, q1)}, false, true},
		{"only an older Handoff of a Paused Task", StateInProgress, task(TaskPaused), []Handoff{note(old, "T-1", q1), note(hand, "T-1", "tests fail")}, one, false, true},
		{"a claimed Task", StateInProgress, task(TaskClaimed), named, one, false, true},
		{"a completed Task, answered after it", StateInProgress, task(TaskCompleted), named, one, false, false},
		{"a completed Task, answered before it", StateInProgress, task(TaskCompleted), named, []Message{ask(q1, "claude-code"), reply(early, q1)}, false, true},
		{"a completed Task, answered between its Handoffs", StateInProgress, task(TaskCompleted), []Handoff{note(old, "T-1", q1), note(hand, "T-1", "done")}, []Message{ask(q1, "claude-code"), reply(early, q1)}, false, true},
		{"no Handoff names it", StateInProgress, task(TaskPaused), []Handoff{note(hand, "T-1", "tests fail")}, one, true, false},
		{"a Handoff of a Task without a Claim", StateInProgress, nil, named, one, true, false},
		{"one of two Tasks needs the First mate", StateInProgress, map[string]TaskStatus{"T-1": {State: TaskClaimed, Handoff: hand}, "T-2": {State: TaskCompleted, Handoff: early}}, []Handoff{named[0], note(early, "T-2", q1)}, one, true, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			st := Status{State: c.state, Author: ana, Tasks: c.tasks}
			q := c.msgs[0]
			a, ok := AnswerOf(c.msgs, q.ID)
			if !ok {
				t.Fatal("the Question has no answer")
			}
			if got := AnswerTakenUp(st, c.hs, c.msgs, q, a, func(string) bool { return c.runs }); got != c.want {
				t.Errorf("AnswerTakenUp = %v, want %v", got, c.want)
			}
		})
	}
}
