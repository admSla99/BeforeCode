package service

import (
	"context"

	"github.com/admSla99/BeforeCode/desktop/internal/bfccli"
)

// InboxData is the read-only Inbox reported by bfc inbox --json.
type InboxData struct {
	Identity  Person          `json:"identity"`
	Findings  []InboxFinding  `json:"findings"`
	Reviews   []InboxPlan     `json:"reviews"`
	Merges    []InboxMerge    `json:"merges"`
	Questions []InboxQuestion `json:"questions"`
	Work      InboxWork       `json:"work"`
}
type InboxPlan struct {
	Plan    string `json:"plan"`
	ShortID string `json:"short_id"`
	Title   string `json:"title"`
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
