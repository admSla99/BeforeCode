package core

import (
	"slices"
	"strings"
)

// BlockedTasks returns the Blocked Tasks of the plan with Status st, by Task
// ID, each with the open Questions that block it (issue #224, ADR 0037). A
// Task is Blocked when it is Paused and its latest Handoff names a Question
// that is still open and addressed to the plan's author: the agent that
// released it cannot go on until that person decides. A Handoff names a
// Question by its ULID, as bfc prime implement tells the agent to write it.
// handoffs need hold only the latest Handoff of each Paused Task; msgs are
// the plan's Messages.
func BlockedTasks(st Status, handoffs []Handoff, msgs []Message) map[string][]Message {
	out := map[string][]Message{}
	for _, q := range OpenQuestions(msgs) {
		if !toPerson(q, st.Author) {
			continue
		}
		for _, task := range PausedOn(st, handoffs, q) {
			out[task] = append(out[task], q)
		}
	}
	return out
}

// PausedOn returns the IDs of the Paused Tasks whose latest Handoff names
// the Question q, in Task order, whether or not q is open: the Tasks an
// answer to q lets go on.
func PausedOn(st Status, handoffs []Handoff, q Message) []string {
	var tasks []string
	for task, ts := range st.Tasks {
		if ts.State != TaskPaused || ts.Handoff == "" {
			continue
		}
		if slices.ContainsFunc(handoffs, func(h Handoff) bool { return h.ID.String() == ts.Handoff && handoffNames(h, q) }) {
			tasks = append(tasks, task)
		}
	}
	slices.SortFunc(tasks, CompareTaskIDs)
	return tasks
}

// toPerson reports whether the Question is addressed to p.
func toPerson(q Message, p Person) bool {
	return slices.ContainsFunc(q.To, func(to string) bool { return strings.EqualFold(to, p.Email) })
}

// handoffNames reports whether the note of h names the Question q by its
// ULID. An agent may type it in lower case.
func handoffNames(h Handoff, q Message) bool {
	return strings.Contains(strings.ToUpper(h.Note), q.ID.String())
}

// TaskQuestions returns the Questions of msgs that the Handoffs of task name,
// oldest first, each with its answer when it has one. A session that takes a
// Blocked Task up again is briefed with them (issue #224).
func TaskQuestions(task string, handoffs []Handoff, msgs []Message) []AnsweredQuestion {
	var out []AnsweredQuestion
	for _, q := range msgs {
		if !q.IsQuestion() || !slices.ContainsFunc(handoffs, func(h Handoff) bool { return h.Task == task && handoffNames(h, q) }) {
			continue
		}
		a, ok := AnswerOf(msgs, q.ID)
		out = append(out, AnsweredQuestion{Question: q, Answer: a, Answered: ok})
	}
	return out
}

// AnsweredQuestion is a Question with its answer, when it has one.
type AnsweredQuestion struct {
	Question Message
	Answer   Message
	Answered bool
}
