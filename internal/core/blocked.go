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

// BlockedItems returns the Paused Tasks of pl that wait on p, in Task order:
// the Blocked Tasks of pl's author (blocked is BlockedTasks of pl), and the
// Tasks whose latest Handoff an agent wrote when it stopped on a failure it
// could not repair, such as an error, a merge conflict or a command the
// shell gate denied (ADR 0037, 0042); a Task whose Handoff names a
// Question that is answered by now is neither. They wait on the author of the plan
// and on the person whose clone ran the agent, the Handoff's author. A
// Handoff of a person (no Agent) is a Task that person put down on purpose:
// it is Paused, not Blocked. A Task being worked on is never Blocked.
func BlockedItems(p Person, ref PlanRef, pl PlanWork, blocked map[string][]Message) []WaitingBlocked {
	var tasks []string
	for task, ts := range pl.Status.Tasks {
		if ts.State == TaskPaused && ts.Handoff != "" {
			tasks = append(tasks, task)
		}
	}
	slices.SortFunc(tasks, CompareTaskIDs)
	var text map[string]string
	var out []WaitingBlocked
	for _, task := range tasks {
		h, ok := handoffByID(pl.Handoffs, pl.Status.Tasks[task].Handoff)
		qs := blocked[task]
		// A Handoff that names a Question is the Question's, open or
		// answered: once answered, the Task is free for the runner, not stopped.
		failed := ok && h.Agent != "" && !slices.ContainsFunc(pl.Messages, func(m Message) bool { return m.IsQuestion() && handoffNames(h, m) })
		waits := len(qs) > 0 || failed
		mine := samePerson(p, pl.Status.Author) || failed && samePerson(p, h.Author)
		if !ok || !waits || !mine {
			continue
		}
		if text == nil {
			text = map[string]string{}
			for _, v := range TaskViews(pl.Status, pl.Plan) {
				text[v.ID] = firstLineOf(v.Text)
			}
		}
		b := WaitingBlocked{PlanRef: ref, Task: task, Text: text[task], Note: handoffSummary(pl.Handoffs, h.ID.String()), Questions: []string{}}
		for _, q := range qs {
			b.Questions = append(b.Questions, q.ID.String())
		}
		out = append(out, b)
	}
	return out
}

func handoffByID(hs []Handoff, id string) (Handoff, bool) {
	i := slices.IndexFunc(hs, func(h Handoff) bool { return h.ID.String() == id })
	if i < 0 {
		return Handoff{}, false
	}
	return hs[i], true
}

func firstLineOf(s string) string {
	for line := range strings.Lines(s) {
		if t := strings.TrimSpace(line); t != "" {
			return t
		}
	}
	return ""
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

// AnswerTakenUp reports whether somebody goes on with a, the answer to the
// Question q, without the First mate of the plan's author (issue #304). On a
// draft that is a Grill round with an open Question, which needs its other
// answers first. Else it is the Tasks whose Handoffs name q, and all of them
// must be taken care of:
//   - a Paused Task whose latest Handoff names q, while another open Question
//     still blocks it or while takesUp says that it goes on without the First
//     mate;
//   - a completed Task, when a came before the Handoff that completed it;
//   - a claimed Task, and a Paused one that only an older Handoff names q for:
//     their session is briefed with a (TaskQuestions).
//
// Nobody goes on with an answer that no such Handoff names. handoffs are all
// Handoffs of the plan.
func AnswerTakenUp(st Status, handoffs []Handoff, msgs []Message, q, a Message, takesUp func(task string) bool) bool {
	if st.State == StateDraft {
		// Not GrillRound.Open: ai may have answered a Question that is also to
		// the author, and nobody answers that one again.
		open := OpenQuestions(msgs)
		for _, r := range GrillRounds(msgs, st.Author.Email) {
			has := func(m Message) bool {
				return slices.ContainsFunc(r, func(g GrillQuestion) bool { return g.Question.ID == m.ID })
			}
			if has(q) && slices.ContainsFunc(open, has) {
				return true
			}
		}
	}
	waits, blocked := PausedOn(st, handoffs, q), BlockedTasks(st, handoffs, msgs)
	taken := false
	for task, ts := range st.Tasks {
		if !slices.ContainsFunc(handoffs, func(h Handoff) bool { return h.Task == task && handoffNames(h, q) }) {
			continue
		}
		taken = true
		switch {
		case slices.Contains(waits, task) && len(blocked[task]) == 0 && !takesUp(task),
			ts.State == TaskCompleted && a.ID.String() > ts.Handoff:
			return false
		}
	}
	return taken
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
