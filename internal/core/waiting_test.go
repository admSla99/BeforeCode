package core

import (
	"testing"

	"github.com/oklog/ulid/v2"
)

func msgID(s string) ulid.ULID { return ulid.MustParseStrict(s) }

// Issue #106 AC-1: what waits on a person: unacknowledged Findings of the
// newest check of each pull request on their own plans, plans in review
// they may approve now, and open Questions addressed to them.
func TestWaitingOn(t *testing.T) {
	findings := []PullRequestCheck{
		{Check: Check{PR: 7}, Findings: []Finding{{PR: 7, Criterion: "AC-2"}, {PR: 7, OutOfScope: "Touches billing."}}},
		{Check: Check{PR: 9}, Findings: []Finding{{PR: 9, Criterion: "AC-1", Acknowledged: true}}},
	}
	question := func(id string, to ...string) Message {
		return Message{ID: msgID(id), Author: ben, To: to, Body: "Which cards?"}
	}
	plans := []PlanWork{
		// Ada's plan in progress with Findings and a Question to her.
		{ShortID: "bfc-aaaa", Title: "Payments", Status: Status{State: StateApproved, Author: ada},
			Checks: findings, Messages: []Message{question("01JD3K8Q2W5V7X9Y0Z1A2B3C40", "ADA@example.com")}},
		// Jana's plan in review: Ada may approve it.
		{ShortID: "bfc-bbbb", Title: "Refunds", Status: Status{State: StateInReview, Author: jana, RequiredApprovals: 1}},
		// Jana's plan in review with an open Question: Ada may not approve
		// it yet, and the Question is to Jana.
		{ShortID: "bfc-cccc", Title: "Invoices", Status: Status{State: StateInReview, Author: jana, RequiredApprovals: 1},
			Messages: []Message{question("01JD3K8Q2W5V7X9Y0Z1A2B3C41", "jana@example.com")}},
		// Jana's plan with Findings: not Ada's.
		{ShortID: "bfc-dddd", Title: "Exports", Status: Status{State: StateApproved, Author: jana}, Checks: findings},
		// Ada's closed plan: nothing waits.
		{ShortID: "bfc-eeee", Title: "Old", Status: Status{State: StateClosed, Author: ada}, Checks: findings,
			Messages: []Message{question("01JD3K8Q2W5V7X9Y0Z1A2B3C42", "ada@example.com")}},
		// Ada's done plan: final like closed, nothing waits.
		{ShortID: "bfc-ffff", Title: "Shipped", Status: Status{State: StateDone, Author: ada}, Checks: findings,
			Messages: []Message{question("01JD3K8Q2W5V7X9Y0Z1A2B3C43", "ada@example.com")}},
	}

	w := WaitingOn(ada, plans)

	if len(w.Findings) != 2 || w.Findings[0].ShortID != "bfc-aaaa" || w.Findings[0].Finding.Criterion != "AC-2" ||
		w.Findings[1].Finding.OutOfScope != "Touches billing." || w.Findings[0].Title != "Payments" {
		t.Errorf("findings = %+v", w.Findings)
	}
	if len(w.Reviews) != 1 || w.Reviews[0] != (PlanRef{ShortID: "bfc-bbbb", Title: "Refunds"}) {
		t.Errorf("reviews = %+v", w.Reviews)
	}
	if len(w.Questions) != 1 || w.Questions[0].ShortID != "bfc-aaaa" || w.Questions[0].Message.ID != msgID("01JD3K8Q2W5V7X9Y0Z1A2B3C40") {
		t.Errorf("questions = %+v", w.Questions)
	}
	if w.Empty() {
		t.Errorf("Empty with items")
	}
	if !WaitingOn(ben, nil).Empty() || WaitingOn(ben, nil).Findings == nil {
		t.Errorf("nothing waits: the lists are empty, not nil")
	}
}

// Issue #224 AC-2: a Question an agent asked when it released a Task shows
// in the author's Inbox with the Task it blocks; a Question no Handoff names
// blocks nothing.
func TestWaitingOnNamesTheTaskAQuestionBlocks(t *testing.T) {
	t.Parallel()
	asked := msgID("01JD3K8Q2W5V7X9Y0Z1A2B3C40")
	plain := msgID("01JD3K8Q2W5V7X9Y0Z1A2B3C41")
	handoff := msgID("01JD3K8Q2W5V7X9Y0Z1A2B3C50")
	second := msgID("01JD3K8Q2W5V7X9Y0Z1A2B3C51")
	pl := PlanWork{ShortID: "bfc-aaaa", Title: "Payments",
		Status: Status{State: StateInProgress, Author: ada, Tasks: map[string]TaskStatus{
			"T-2":  {State: TaskPaused, Handoff: handoff.String()},
			"T-10": {State: TaskPaused, Handoff: second.String()},
		}},
		Handoffs: []Handoff{
			{ID: handoff, Task: "T-2", Note: "Stopped.\n\n## Questions\n" + asked.String()},
			{ID: second, Task: "T-10", Note: "Same decision: " + asked.String()},
		},
		Messages: []Message{
			{ID: asked, Author: ben, To: []string{"ada@example.com"}, Body: "Which format?"},
			{ID: plain, Author: ben, To: []string{"ada@example.com"}, Body: "Unrelated"},
		}}

	w := WaitingOn(ada, []PlanWork{pl})

	if len(w.Questions) != 2 {
		t.Fatalf("questions = %+v, want both", w.Questions)
	}
	if got := w.Questions[0].Blocks; len(got) != 2 || got[0] != "T-2" || got[1] != "T-10" {
		t.Errorf("the Question the Handoff names blocks %v, want T-2 then T-10", got)
	}
	if got := w.Questions[1].Blocks; len(got) != 0 {
		t.Errorf("a Question no Handoff names blocks %v, want nothing", got)
	}
}

// Issue #265 AC-2: a draft the person wrote waits for them to submit it once
// its Grill is finished (no open Question to them) and its plan.md passes
// CheckSubmit; a template plan.md, which the caller leaves nil, does not.
func TestWaitingOnListsDraftsReadyToSubmit(t *testing.T) {
	t.Parallel()
	toAda := Message{ID: msgID("01JD3K8Q2W5V7X9Y0Z1A2B3C40"), Author: ben, Agent: "claude-code", To: []string{"ada@example.com"}, Body: "Per user or per repo?"}
	toAI := Message{ID: msgID("01JD3K8Q2W5V7X9Y0Z1A2B3C41"), Author: ada, To: []string{AI}, Body: "Is it cached?"}
	draft := func(short string, author Person, plan string, msgs ...Message) PlanWork {
		pw := PlanWork{ShortID: short, Title: short, Status: Status{ShortID: short, State: StateDraft, Author: author}, Messages: msgs}
		if plan != "" {
			pw.Plan = []byte(plan)
		}
		return pw
	}
	plans := []PlanWork{
		draft("bfc-aaaa", ada, goodPlan),
		// A Question to someone else does not hold the Grill.
		draft("bfc-bbbb", ada, goodPlan, toAI),
		draft("bfc-cccc", ada, goodPlan, toAda),
		draft("bfc-dddd", ada, ""),
		draft("bfc-eeee", ada, "## Tasks\n\n- T-1: Do it.\n"),
		draft("bfc-ffff", jana, goodPlan),
	}

	w := WaitingOn(ada, plans)

	var got []string
	for _, r := range w.Submits {
		got = append(got, r.ShortID)
	}
	if len(got) != 2 || got[0] != "bfc-aaaa" || got[1] != "bfc-bbbb" {
		t.Errorf("submits = %v, want bfc-aaaa and bfc-bbbb", got)
	}
	if len(w.Questions) != 1 || !w.Questions[0].Grill {
		t.Errorf("the agent's Question to the author is a Grill Question: %+v", w.Questions)
	}
	if !WaitingOn(ada, plans[3:5]).Empty() {
		t.Errorf("a draft without a valid plan.md waits on nobody")
	}
}

// Issue #265 AC-1: only a Question an agent asked the plan author is a Grill
// Question, which the Inbox offers to skip.
func TestWaitingQuestionSaysWhetherItIsOfTheGrill(t *testing.T) {
	t.Parallel()
	pl := PlanWork{ShortID: "bfc-aaaa", Status: Status{State: StateDraft, Author: ada}, Messages: []Message{
		{ID: msgID("01JD3K8Q2W5V7X9Y0Z1A2B3C40"), Author: ben, To: []string{"ada@example.com"}, Body: "From a person"},
		{ID: msgID("01JD3K8Q2W5V7X9Y0Z1A2B3C41"), Author: ben, Agent: "claude-code", To: []string{"ada@example.com"}, Body: "From the Grill"},
	}}
	w := WaitingOn(ada, []PlanWork{pl})
	if len(w.Questions) != 2 || w.Questions[0].Grill || !w.Questions[1].Grill {
		t.Errorf("questions = %+v", w.Questions)
	}
	other := PlanWork{ShortID: "bfc-bbbb", Status: Status{State: StateInReview, Author: jana}, Messages: []Message{
		{ID: msgID("01JD3K8Q2W5V7X9Y0Z1A2B3C42"), Author: jana, Agent: "claude-code", To: []string{"ada@example.com"}, Body: "Asked a reviewer"},
	}}
	if w := WaitingOn(ada, []PlanWork{other}); len(w.Questions) != 1 || w.Questions[0].Grill {
		t.Errorf("an agent's Question to someone not the author is no Grill Question: %+v", w.Questions)
	}
}
