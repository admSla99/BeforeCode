package core

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	"go.yaml.in/yaml/v3"
)

// Message is one post in the discussion of a Plan, stored as
// plans/<plan ULID>/messages/<message ULID>.md (ADR 0002 section 7).
type Message struct {
	ID     ulid.ULID // from the file name
	Author Person
	At     time.Time
	Agent  string // set when an AI wrote the text
	// To lists email addresses and/or "ai"; a Message with To is a
	// Question.
	To      []string
	ReplyTo string // ULID of the Message this one replies to
	Ref     string // the part of the plan it is about, see CheckRef
	// Options are the likely answers of a Question, in the order the asker
	// gave them, and Recommended is the one the asker recommends (see
	// CheckOptions). An answer is always plain text: nothing records which
	// option was picked.
	Options     []string
	Recommended string
	// Skipped marks a reply that skips a Grill Question instead of
	// answering it (ADR 0019). It still counts as the answer, until a
	// later real answer replaces it.
	Skipped bool
	Body    string
}

// IsQuestion reports whether m is addressed to someone.
func (m Message) IsQuestion() bool { return len(m.To) > 0 }

// Acknowledges returns the Plan check m acknowledges (ADR 0013 section 7):
// m is about the check (ref checks/<ULID>), written by a person (no Agent),
// and neither a Question nor a reply, as bfc acknowledge writes it. A
// Question or a reply about a check is discussion.
func (m Message) Acknowledges() (ulid.ULID, bool) {
	id, ok := CheckOfRef(m.Ref)
	return id, ok && m.Agent == "" && !m.IsQuestion() && m.ReplyTo == ""
}

type messageFile struct {
	Author  Person    `yaml:"author"`
	At      time.Time `yaml:"at"`
	Agent   string    `yaml:"agent,omitempty"`
	To      []string  `yaml:"to,flow,omitempty"`
	ReplyTo string    `yaml:"reply_to,omitempty"`
	Ref     string    `yaml:"ref,omitempty"`
	// Optional fields added without a format bump (ADR 0002): older
	// readers ignore them.
	Options     []string `yaml:"options,flow,omitempty"`
	Recommended string   `yaml:"recommended,omitempty"`
	Skipped     bool     `yaml:"skipped,omitempty"`
}

// EncodeMessage returns the file content of m, with LF line endings. The ID
// is the file name and is not part of the content.
func EncodeMessage(m Message) []byte {
	var b bytes.Buffer
	b.WriteString("---\n")
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	err := enc.Encode(messageFile{
		Author: m.Author, At: m.At.UTC().Truncate(time.Second),
		Agent: m.Agent, To: m.To, ReplyTo: m.ReplyTo, Ref: m.Ref,
		Options: m.Options, Recommended: m.Recommended, Skipped: m.Skipped,
	})
	if err != nil {
		panic(err) // plain strings always encode
	}
	body := strings.TrimSpace(strings.ReplaceAll(m.Body, "\r\n", "\n"))
	b.WriteString("---\n\n" + body + "\n")
	return b.Bytes()
}

// ParseMessage reads the Message with the given ID from its file content.
// It fails when the front matter is missing or broken, or has no author
// email or time.
func ParseMessage(id ulid.ULID, data []byte) (Message, error) {
	fm, body, ok := splitFrontMatter(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")))
	if !ok {
		return Message{}, fmt.Errorf("message %s: front matter between two --- lines is missing", id)
	}
	var f messageFile
	if err := yaml.Unmarshal(fm, &f); err != nil {
		return Message{}, fmt.Errorf("message %s: %w", id, err)
	}
	if f.Author.Email == "" || f.At.IsZero() {
		return Message{}, fmt.Errorf("message %s: %w", id, errors.New("author email and at are required"))
	}
	return Message{
		ID: id, Author: f.Author, At: f.At, Agent: f.Agent, To: f.To, ReplyTo: f.ReplyTo, Ref: f.Ref,
		Options: f.Options, Recommended: f.Recommended, Skipped: f.Skipped, Body: strings.TrimSpace(string(body)),
	}, nil
}

// MinOptions and MaxOptions bound the number of options of a Question.
const (
	MinOptions = 2
	MaxOptions = 5
)

// CheckOptions reports why the options and recommended answer of m are not
// valid: options belong only to a Question, which has MinOptions to
// MaxOptions of them, each non-empty, one line and unique; recommended needs
// options and must equal one of them. A Message without either is valid.
func CheckOptions(m Message) error {
	if len(m.Options) == 0 {
		if m.Recommended != "" {
			return errors.New("a recommended answer without options; give the options too")
		}
		return nil
	}
	if !m.IsQuestion() {
		return errors.New("options belong to a Question; say whom it is for")
	}
	if n := len(m.Options); n < MinOptions || n > MaxOptions {
		return fmt.Errorf("a Question has %d to %d options, not %d", MinOptions, MaxOptions, n)
	}
	seen := make(map[string]bool, len(m.Options))
	for i, o := range m.Options {
		switch {
		case strings.TrimSpace(o) == "":
			return fmt.Errorf("option %d is empty", i+1)
		case strings.ContainsAny(o, "\r\n"):
			return fmt.Errorf("option %d is not one line: %q", i+1, o)
		case seen[o]:
			return fmt.Errorf("option %q is given twice", o)
		}
		seen[o] = true
	}
	if m.Recommended != "" && !seen[m.Recommended] {
		return fmt.Errorf("the recommended answer %q is not one of the options", m.Recommended)
	}
	return nil
}

// refAnchor is the part after "plan.md#": AC-<n>, or a GitHub-style heading
// slug (lowercase letters, digits, "-" and "_").
var refAnchor = regexp.MustCompile(`^(?:AC-[1-9][0-9]*|[\p{Ll}\p{Lo}\p{N}_-]+)$`)

// CheckRef reports why ref is not one of the forms of ADR 0002 section 7
// and ADR 0013 section 7: intent.md, plan.md, plan.md#<heading anchor>,
// plan.md#AC-<n> or checks/<check ULID>. It does not check that the
// heading, criterion or check exists: a stale ref is kept.
func CheckRef(ref string) error {
	switch ref {
	case "intent.md", "plan.md":
		return nil
	}
	if anchor, ok := strings.CutPrefix(ref, "plan.md#"); ok && refAnchor.MatchString(anchor) {
		return nil
	}
	if _, ok := CheckOfRef(ref); ok {
		return nil
	}
	return fmt.Errorf("ref %q is not intent.md, plan.md, plan.md#<heading anchor> (such as plan.md#affected-areas), plan.md#AC-<n> or checks/<check ULID>", ref)
}

// checksRef is the prefix of a ref to a Plan check.
const checksRef = "checks/"

// CheckRefOf is the ref of a Message about the check with this ULID.
func CheckRefOf(check ulid.ULID) string { return checksRef + check.String() }

// CheckOfRef returns the check a ref of the form checks/<ULID> names.
func CheckOfRef(ref string) (ulid.ULID, bool) {
	s, ok := strings.CutPrefix(ref, checksRef)
	if !ok {
		return ulid.ULID{}, false
	}
	id, err := ulid.ParseStrict(s)
	return id, err == nil && id.String() == s
}

// AI is the word in To that addresses a Question to the AI.
const AI = "ai"

// OpenQuestions returns the Questions among msgs that are not answered, in
// the order of msgs. A Question is answered by a direct reply whose author
// email is in To and that has no Agent, or, for AI, by a direct reply with
// an Agent (ADR 0002 section 7). Other replies are discussion.
func OpenQuestions(msgs []Message) []Message {
	replies := map[string][]Message{}
	for _, m := range msgs {
		if m.ReplyTo != "" {
			replies[m.ReplyTo] = append(replies[m.ReplyTo], m)
		}
	}
	var open []Message
	for _, q := range msgs {
		if q.IsQuestion() && !answered(q, replies[q.ID.String()]) {
			open = append(open, q)
		}
	}
	return open
}

// AskedAlready returns the open Questions among msgs that an agent asked one
// of the people in to about the same part of the plan as ref (issue #304).
// AI is no person. The part is the same when the refs are equal, when one of
// them is empty, the whole plan, and when one is plan.md and the other a part
// of it.
func AskedAlready(msgs []Message, to []string, ref string) []Message {
	return slices.DeleteFunc(OpenQuestions(msgs), func(q Message) bool {
		same := slices.ContainsFunc(to, func(a string) bool { return a != AI && toPerson(q, Person{Email: a}) })
		return q.Agent == "" || !same || !samePart(q.Ref, ref)
	})
}

func samePart(a, b string) bool {
	within := func(part, whole string) bool {
		return whole == "" || whole == "plan.md" && strings.HasPrefix(part, "plan.md#")
	}
	return a == b || within(a, b) || within(b, a)
}

// DiscussionMessage is a Message as the Discussion lists it.
type DiscussionMessage struct {
	Message
	// Depth is 0 for the first Message of a Thread, 1 for a reply to it,
	// and so on.
	Depth int
	// Answered is set for a Question that is answered (see OpenQuestions),
	// and Answer is its answer, which may be a skip (ADR 0019).
	Answered bool
	Answer   Message
}

// Skipped reports whether the Message is a Question whose answer is a skip.
func (p DiscussionMessage) Skipped() bool { return p.Answered && p.Answer.Skipped }

// Discussion returns every Message of msgs, given in ULID order, as the
// Threads read: each Thread in the order of its first Message, each reply
// after the Message it replies to, oldest first (ADR 0002 section 7). A
// reply to a Message that is not in msgs starts a Thread of its own, and
// replies in a cycle are listed last, so no Message is left out.
func Discussion(msgs []Message) []DiscussionMessage {
	known := make(map[string]bool, len(msgs))
	for _, m := range msgs {
		known[m.ID.String()] = true
	}
	replies := map[string][]Message{}
	for _, m := range msgs {
		if known[m.ReplyTo] {
			replies[m.ReplyTo] = append(replies[m.ReplyTo], m)
		}
	}
	out := make([]DiscussionMessage, 0, len(msgs))
	seen := make(map[ulid.ULID]bool, len(msgs))
	var walk func(m Message, depth int)
	walk = func(m Message, depth int) {
		if seen[m.ID] {
			return
		}
		seen[m.ID] = true
		rs := replies[m.ID.String()]
		p := DiscussionMessage{Message: m, Depth: depth}
		if m.IsQuestion() {
			p.Answer, p.Answered = firstAnswer(m, rs)
		}
		out = append(out, p)
		for _, r := range rs {
			walk(r, depth+1)
		}
	}
	for _, m := range msgs {
		if !known[m.ReplyTo] {
			walk(m, 0)
		}
	}
	for _, m := range msgs {
		walk(m, 0)
	}
	return out
}

func answered(q Message, replies []Message) bool {
	_, ok := firstAnswer(q, replies)
	return ok
}

// firstAnswer returns the answer of q among replies, direct replies to q
// in ULID order: the first one that answers it and is not a skip, else the
// first skip (ADR 0019).
func firstAnswer(q Message, replies []Message) (Message, bool) {
	var skip Message
	skipped := false
	for _, r := range replies {
		switch {
		case !answers(q, r):
		case !r.Skipped:
			return r, true
		case !skipped:
			skip, skipped = r, true
		}
	}
	return skip, skipped
}

// answers reports whether the direct reply r answers q, as a skip or not.
func answers(q, r Message) bool {
	for _, to := range q.To {
		if to == AI && r.Agent != "" || r.Agent == "" && strings.EqualFold(to, r.Author.Email) {
			return true
		}
	}
	return false
}

// AnswerOf returns the Message among msgs, in ULID order, that answers the
// Question with this ID (the rule of OpenQuestions); ok is false while it
// is open, or when the Question is not among msgs.
func AnswerOf(msgs []Message, question ulid.ULID) (answer Message, ok bool) {
	var q *Message
	var replies []Message
	for i, m := range msgs {
		switch {
		case m.ID == question:
			q = &msgs[i]
		case m.ReplyTo == question.String():
			replies = append(replies, m)
		}
	}
	if q == nil {
		return Message{}, false
	}
	return firstAnswer(*q, replies)
}

// CheckOpenQuestions reports why the plan with Status st cannot be approved
// while the given Questions are open, or nil when there are none (ADR 0002
// section 4).
func CheckOpenQuestions(st Status, open []Message) error {
	if len(open) == 0 {
		return nil
	}
	noun := "Questions"
	if len(open) == 1 {
		noun = "Question"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s has %d open %s; answer them with bfc reply <ULID> before approving:", st.ShortID, len(open), noun)
	for _, q := range open {
		fmt.Fprintf(&b, "\n  %s  to %s  %s", q.ID, strings.Join(q.To, ", "), firstLine(q.Body))
	}
	return errors.New(b.String())
}

// firstLine is the first line of s.
func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}

// Thread returns the Messages of the Thread that holds the Message with
// this ULID, as Discussion gives them, oldest first; nil when msgs has no
// such Message.
func Thread(msgs []Message, id ulid.ULID) []DiscussionMessage {
	var thread []DiscussionMessage
	found := false
	for _, p := range Discussion(msgs) {
		if p.Depth == 0 {
			if found {
				break
			}
			thread = thread[:0]
		}
		thread = append(thread, p)
		found = found || p.ID == id
	}
	if !found {
		return nil
	}
	slices.SortFunc(thread, func(a, b DiscussionMessage) int { return a.ID.Compare(b.ID) })
	return thread
}
