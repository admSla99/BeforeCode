package service

import (
	"context"
	"errors"
	"strings"

	"github.com/admSla99/BeforeCode/desktop/internal/bfccli"
)

// InboxData is the Inbox reported by bfc inbox --json.
type InboxData struct {
	Identity Person         `json:"identity"`
	Findings []InboxFinding `json:"findings"`
	Reviews  []InboxPlan    `json:"reviews"`
	// Submits are the drafts that wait only for the developer to submit
	// them (#265).
	Submits   []InboxSubmit   `json:"submits"`
	Merges    []InboxMerge    `json:"merges"`
	Questions []InboxQuestion `json:"questions"`
	Work      InboxWork       `json:"work"`
}
type InboxPlan struct {
	Plan    string `json:"plan"`
	ShortID string `json:"short_id"`
	Title   string `json:"title"`
}

// InboxSubmit is a draft to submit. Approve says that its author may approve
// it in the same step (ADR 0049); false from a bfc without it.
type InboxSubmit struct {
	InboxPlan
	Approve bool `json:"approve"`
}
type InboxFinding struct {
	InboxPlan
	PR         int    `json:"pr"`
	Check      string `json:"check"`
	Criterion  string `json:"criterion"`
	OutOfScope string `json:"out_of_scope"`
}
type InboxMerge struct {
	InboxPlan
	PR int `json:"pr"`
}
type InboxQuestion struct {
	InboxPlan
	ID     string   `json:"id"`
	Author Person   `json:"author"`
	At     string   `json:"at"`
	To     []string `json:"to"`
	Ref    string   `json:"ref"`
	Body   string   `json:"body"`
	// Options are the likely answers and Recommended the one the asker
	// recommends, "" when none; Grill says it may be skipped (#265).
	Options     []string `json:"options"`
	Recommended string   `json:"recommended"`
	Grill       bool     `json:"grill"`
}
type InboxTask struct {
	ID     string  `json:"id"`
	Text   string  `json:"text"`
	State  string  `json:"state"`
	Holder *Person `json:"holder"`
	Agent  string  `json:"agent"`
}
type InboxYourPlan struct {
	InboxPlan
	Labels []string    `json:"labels"`
	State  string      `json:"state"`
	Done   []InboxTask `json:"done"`
	Now    []InboxTask `json:"now"`
	Next   []InboxTask `json:"next"`
}
type InboxWorkTask struct {
	InboxPlan
	Task InboxTask `json:"task"`
}
type InboxPausedTask struct {
	InboxWorkTask
	Note string `json:"note"`
}
type InboxWork struct {
	Yours  []InboxYourPlan   `json:"yours"`
	Ready  []InboxWorkTask   `json:"ready"`
	Paused []InboxPausedTask `json:"paused"`
	Alone  bool              `json:"alone"`
}

// Inbox reads the chosen clone through bfc; task and waiting rules stay in core.
func (s *Service) Inbox(dir string) (InboxData, error) {
	return bfccli.JSON[InboxData](context.Background(), s.bfc, dir, "inbox", "--json")
}

// AnswerQuestion records the developer's answer to the Question with this
// ULID, an option or their own words, with bfc reply --verbatim: the words
// are the person's even when the app runs inside an agent's environment, so
// a Grill counts them as the answer. A sync and a First mate wake follow:
// the last answer of a Grill round is what it waits on to ask the next.
func (s *Service) AnswerQuestion(dir, messageID, body string) (Message, error) {
	if strings.TrimSpace(body) == "" {
		return Message{}, errors.New("give the answer")
	}
	return s.write(dir, []string{"reply", messageID, "--verbatim", "-m", body, "--json"}, true)
}

// SkipQuestion skips the Grill Question with this ULID with bfc reply
// --skip (ADR 0019); bfc refuses any other Question. A sync and a First mate
// wake follow, as after an answer.
func (s *Service) SkipQuestion(dir, messageID string) (Message, error) {
	return s.write(dir, []string{"reply", messageID, "--skip", "--json"}, true)
}
