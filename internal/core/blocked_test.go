package core

import (
	"strings"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"
)

// Issue #224 AC-2, AC-3: a Paused Task whose latest Handoff names an open
// Question to the plan author is Blocked, and is not once it is answered.
func TestBlockedTasks(t *testing.T) {
	t.Parallel()
	author := Person{Name: "Ana", Email: "ana@example.com"}
	at := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	qID := ulid.MustParse("01JEKQ0000000000000000AAAA")
	other := ulid.MustParse("01JEKQ0000000000000000BBBB")
	hID := ulid.MustParse("01JEKR0000000000000000CCCC")
	oldH := ulid.MustParse("01JEKR0000000000000000DDDD")
	st := Status{Author: author, Tasks: map[string]TaskStatus{
		"T-1": {State: TaskPaused, Handoff: hID.String()},
		"T-2": {State: TaskClaimed},
	}}
	question := func(id ulid.ULID, to ...string) Message {
		return Message{ID: id, Author: Person{Email: "agent@example.com"}, At: at, To: to, Body: "Which format?"}
	}
	handoff := func(id ulid.ULID, task, note string) Handoff {
		return Handoff{ID: id, Author: author, At: at, Task: task, Note: note}
	}
	named := handoff(hID, "T-1", "Stopped.\n\n## Questions\n"+qID.String())
	cases := []struct {
		name string
		hs   []Handoff
		msgs []Message
		want []string
	}{
		{"open Question to the author, named by the Handoff", []Handoff{named}, []Message{question(qID, "ana@example.com")}, []string{"T-1"}},
		{"the ULID in lower case", []Handoff{handoff(hID, "T-1", "asked "+strings.ToLower(qID.String()))}, []Message{question(qID, "ana@example.com")}, []string{"T-1"}},
		{"the address in another case", []Handoff{named}, []Message{question(qID, "ANA@example.com")}, []string{"T-1"}},
		{"answered by the author", []Handoff{named}, []Message{question(qID, "ana@example.com"), {ID: other, Author: author, At: at, ReplyTo: qID.String(), Body: "JSON"}}, nil},
		{"addressed to someone else", []Handoff{named}, []Message{question(qID, "ben@example.com")}, nil},
		{"addressed to ai", []Handoff{named}, []Message{question(qID, AI)}, nil},
		{"a Question the Handoff does not name", []Handoff{named}, []Message{question(other, "ana@example.com")}, nil},
		{"only an older Handoff of the Task names it", []Handoff{handoff(oldH, "T-1", "asked "+qID.String()), handoff(hID, "T-1", "Stopped, no Question.")}, []Message{question(qID, "ana@example.com")}, nil},
		{"no Handoff of the Task at hand", nil, []Message{question(qID, "ana@example.com")}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := BlockedTasks(st, c.hs, c.msgs)
			if len(got) != len(c.want) {
				t.Fatalf("Blocked Tasks = %v, want %v", got, c.want)
			}
			for _, task := range c.want {
				if len(got[task]) == 0 {
					t.Errorf("Blocked Tasks = %v, want %s among them", got, task)
				}
			}
		})
	}
}

// A claimed Task is never Blocked, even when an earlier Handoff of it names
// an open Question: it is being worked on again.
func TestBlockedTasksIgnoresAClaimedTask(t *testing.T) {
	t.Parallel()
	author := Person{Email: "ana@example.com"}
	qID := ulid.MustParse("01JEKQ0000000000000000AAAA")
	hID := ulid.MustParse("01JEKR0000000000000000CCCC")
	st := Status{Author: author, Tasks: map[string]TaskStatus{"T-1": {State: TaskClaimed, Handoff: hID.String()}}}
	h := Handoff{ID: hID, Task: "T-1", Note: qID.String()}
	q := Message{ID: qID, To: []string{"ana@example.com"}}
	if got := BlockedTasks(st, []Handoff{h}, []Message{q}); len(got) != 0 {
		t.Errorf("Blocked Tasks = %v, want none", got)
	}
}

// The session that takes a Blocked Task up again is briefed with the
// Questions its Handoffs named and their answers.
func TestTaskQuestionsPairsEachQuestionWithItsAnswer(t *testing.T) {
	t.Parallel()
	qID := ulid.MustParse("01JEKQ0000000000000000AAAA")
	other := ulid.MustParse("01JEKQ0000000000000000BBBB")
	aID := ulid.MustParse("01JEKQ0000000000000000EEEE")
	hs := []Handoff{{Task: "T-1", Note: "asked " + qID.String()}, {Task: "T-2", Note: "asked " + other.String()}}
	msgs := []Message{
		{ID: qID, To: []string{"ana@example.com"}, Body: "Which format?"},
		{ID: other, To: []string{"ana@example.com"}, Body: "Unrelated"},
		{ID: aID, Author: Person{Email: "ana@example.com"}, ReplyTo: qID.String(), Body: "JSON"},
	}
	got := TaskQuestions("T-1", hs, msgs)
	if len(got) != 1 || got[0].Question.ID != qID || !got[0].Answered || got[0].Answer.Body != "JSON" {
		t.Errorf("TaskQuestions(T-1) = %+v, want the one Question with its answer JSON", got)
	}
	if got := TaskQuestions("T-2", hs, msgs); len(got) != 1 || got[0].Answered {
		t.Errorf("TaskQuestions(T-2) = %+v, want one open Question", got)
	}
}
