package main

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"

	beforecode "github.com/admSla99/BeforeCode"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
)

// threadSkill is the skill bfc prime thread hands the agent.
const threadSkill = beforecode.SkillsDir + "/answer-thread/SKILL.md"

// threadView is what bfc prime thread prints: the skill, then the open
// Question to ai with its plan, the text its ref points to and its Thread.
type threadView struct {
	Skill []byte
	// Note says why there is nothing to answer; then the rest is empty.
	Note     string
	Plan     *index.Plan
	Question core.Message
	// Ref is the ref the Question is about: its own, else that of the
	// first Message of the Thread. RefText is the text it points to, or
	// RefNote why it cannot be shown.
	Ref     string
	RefText []byte
	RefNote string
	Thread  []core.DiscussionMessage // oldest first
}

// runPrimeThread is bfc prime thread <message-ULID>. Like bfc prime it reads
// only this clone and never fails over plans: a ULID that is not an open
// Question to ai prints a note.
func runPrimeThread(cmd *cobra.Command, args []string) error {
	if len(args) != 1 {
		return errors.New("bfc prime thread takes the ULID of a Question to ai")
	}
	v := gatherThread(cmd, args[0])
	return renderThread(cmd.OutOrStdout(), v)
}

// gatherThread collects the threadView of the Message arg. Problems become
// the note.
func gatherThread(cmd *cobra.Command, arg string) threadView {
	ctx := cmd.Context()
	v := threadView{Skill: gatherSkill(cmd, threadSkill).Skill}
	id, err := ulid.ParseStrict(arg)
	if err != nil {
		v.Note = fmt.Sprintf("%q is not the ULID of a Message.", arg)
		return v
	}
	s, setup := openPrime(cmd)
	if setup != "" {
		v.Note = setup
		return v
	}
	planID, err := findMessage(ctx, s, id)
	if err != nil {
		v.Note = err.Error()
		return v
	}
	p, err := loadPlan(ctx, s, planID)
	if err != nil {
		v.Note = err.Error()
		return v
	}
	msgs, err := readMessages(ctx, s, p.ID)
	if err != nil {
		v.Note = err.Error()
		return v
	}
	v.Thread = core.Thread(msgs, id)
	i := slices.IndexFunc(v.Thread, func(m core.DiscussionMessage) bool { return m.ID == id })
	if i < 0 {
		v.Note = fmt.Sprintf("Message %s cannot be read.", id)
		return v
	}
	q := v.Thread[i]
	switch {
	case !slices.Contains(q.To, core.AI):
		v.Note = fmt.Sprintf("Message %s is not a Question to ai; there is nothing for you to answer.", id)
		return v
	case q.Answered:
		v.Note = fmt.Sprintf("Question %s is already answered; there is nothing for you to answer.", id)
		return v
	}
	v.Plan, v.Question = &p, q.Message
	v.Ref = q.Ref
	if v.Ref == "" {
		v.Ref = v.Thread[0].Ref
	}
	v.RefText, v.RefNote = refText(p, v.Ref, func(path string) ([]byte, error) { return s.Read(ctx, path) })
	return v
}

// refText returns the text of plan p that ref points to (core.CheckRef),
// or a note why it cannot: a section of plan.md, an acceptance criterion,
// intent.md, a Plan check, or the whole plan.md for plan.md and "" (intent.md
// while there is none). read reads a file of the plans ref.
func refText(p index.Plan, ref string, read func(path string) ([]byte, error)) (text []byte, note string) {
	if ref == "intent.md" || (p.Plan == nil && (ref == "" || ref == "plan.md")) {
		return p.Intent, ""
	}
	if ref == "" || ref == "plan.md" {
		return p.Plan, ""
	}
	if check, ok := core.CheckOfRef(ref); ok {
		data, err := read(core.PlanDir(p.ID) + "/checks/" + check.String() + ".md")
		if err != nil {
			return nil, fmt.Sprintf("The Plan check %s cannot be read: %v", check, err)
		}
		return data, ""
	}
	anchor, _ := strings.CutPrefix(ref, "plan.md#")
	if strings.HasPrefix(anchor, "AC-") {
		for _, c := range core.Criteria(p.Plan) {
			if c.ID == anchor {
				return []byte(c.ID + ": " + c.Text + "\n"), ""
			}
		}
	} else if text, ok := core.Section(p.Plan, anchor); ok {
		return []byte(text + "\n"), ""
	}
	return nil, fmt.Sprintf("plan.md no longer has %s; the Question is about a part that changed.", anchor)
}

// threadBodyLimit cuts the text of one Message of the Thread, and
// threadLimit the whole Thread, so that the skill, the Question and the
// command to answer always fit in primeLimit.
const (
	threadBodyLimit = 1200
	threadLimit     = 4 << 10
)

// renderThread prints v as Markdown for an agent, at most primeLimit
// bytes: the Thread loses its oldest replies first, then the ref's text is
// cut.
func renderThread(w io.Writer, v threadView) error {
	var head strings.Builder
	head.WriteString(withoutFrontMatter(string(v.Skill)))
	if v.Plan == nil {
		fmt.Fprintf(&head, "\n## Question\n\n%s\n", v.Note)
		_, err := io.WriteString(w, head.String())
		return err
	}
	p, q := v.Plan, v.Question
	fmt.Fprintf(&head, "\n## Plan: %s %s\n\n- State: %s\n", p.ShortID, p.Title, p.Status.State)
	fmt.Fprintf(&head, "- Author: %s <%s>\n", orDash(p.Status.Author.Name), orDash(p.Status.Author.Email))
	fmt.Fprintf(&head, "- The Question to answer: %s\n", q.ID)
	ref := v.Ref
	if ref == "" {
		ref = "the whole plan"
	}
	fmt.Fprintf(&head, "\n### What the Question is about: %s\n\n", ref)

	var tail strings.Builder
	tail.WriteString("\n### The Thread, oldest first\n\n")
	tail.WriteString(threadLines(v.Thread, q.ID, p.ShortID))
	fmt.Fprintf(&tail, "### Answer\n\nAnswer with `bfc reply %s -m \"<answer>\"`, once. `bfc show %s` has all of the plan and its Discussion.\n", q.ID, p.ShortID)

	if v.RefText == nil {
		_, err := io.WriteString(w, cutAtLine(head.String()+v.RefNote+"\n", primeLimit-tail.Len())+tail.String())
		return err
	}
	_, err := io.WriteString(w, fitDoc(head.String(), v.RefText, tail.String(), refName(v.Ref), p.ShortID))
	return err
}

// refName names the document a ref is in, for the note where it is cut.
func refName(ref string) string {
	switch {
	case ref == "intent.md":
		return ref
	case strings.HasPrefix(ref, "checks/"):
		return "The Plan check"
	}
	return "plan.md"
}

// threadLines lists the Messages of a Thread, each with its author and
// whether it is a Question, open or answered. Within threadLimit: the first
// Message and the Question to answer stay, the oldest of the others are
// left out first.
func threadLines(thread []core.DiscussionMessage, question ulid.ULID, short string) string {
	lines := make([]string, len(thread))
	for i, m := range thread {
		lines[i] = threadLine(m, m.ID == question)
	}
	total := 0
	for _, l := range lines {
		total += len(l)
	}
	cut := 0
	for i := 1; i < len(lines) && total > threadLimit; i++ {
		if thread[i].ID == question {
			continue
		}
		total -= len(lines[i])
		lines[i] = ""
		cut++
	}
	var b strings.Builder
	for i, l := range lines {
		if l == "" {
			if lines[i-1] != "" {
				fmt.Fprintf(&b, "- … %d Messages are left out here; `bfc show %s` has them.\n\n", cut, short)
			}
			continue
		}
		b.WriteString(l)
	}
	return b.String()
}

// threadLine is one Message of the Thread: its ULID, author, what it
// replies to, whether it is a Question, then its text, cut at
// threadBodyLimit.
func threadLine(m core.DiscussionMessage, answer bool) string {
	fields := []string{"- " + m.ID.String(), fmt.Sprintf("%s <%s>", orDash(m.Author.Name), orDash(m.Author.Email))}
	if m.Agent != "" {
		fields[1] += " (through " + m.Agent + ")"
	}
	if m.ReplyTo != "" {
		fields = append(fields, "reply to "+m.ReplyTo)
	}
	switch {
	case answer:
		fields = append(fields, "open Question to "+strings.Join(m.To, ", ")+": the one you answer")
	case m.IsQuestion() && m.Answered:
		fields = append(fields, "Question to "+strings.Join(m.To, ", ")+", answered")
	case m.IsQuestion():
		fields = append(fields, "open Question to "+strings.Join(m.To, ", "))
	}
	body := m.Body
	if len(body) > threadBodyLimit {
		body = cutAtLine(body, threadBodyLimit)
		if body == "" {
			body = strings.ToValidUTF8(m.Body[:threadBodyLimit], "")
		}
		body = strings.TrimRight(body, "\n") + " …(cut)"
	}
	return strings.Join(fields, "  ") + "\n\n  " + strings.ReplaceAll(body, "\n", "\n  ") + "\n\n"
}
