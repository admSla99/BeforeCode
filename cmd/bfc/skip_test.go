package main

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/tui"
)

// grillQuestion asks ada a Question as the Grill does: through an agent.
func grillQuestion(t *testing.T, dir, short, text string) string {
	t.Helper()
	setEnv(t, agentEnv, "1")
	defer setEnv(t, agentEnv, "")
	return strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ada@example.com", "--ref", "intent.md", "-m", text))
}

// bfc-jzrd AC-1, AC-2: bfc reply --skip writes a reply by the author with
// skipped: true and no agent, with the fixed text or the reason, and the
// skipped Question no longer blocks submit and approve.
func TestReplySkipUnblocksThePlan(t *testing.T) {
	t.Parallel()
	dir, short, id := draftWithPlan(t)
	q1 := grillQuestion(t, dir, short, "Which cards fail?")
	q2 := grillQuestion(t, dir, short, "How do we know it worked?")

	s1 := strings.TrimSpace(mustBfc(t, dir, "reply", "--skip", q1))
	s2 := strings.TrimSpace(mustBfc(t, dir, "reply", "--skip", q2, "-m", "Not decided yet."))
	for _, c := range []struct{ id, q, body string }{{s1, q1, core.SkipText}, {s2, q2, "Not decided yet."}} {
		m := message(t, dir, id, c.id)
		if !m.Skipped || m.Agent != "" || m.Author != adaP || m.ReplyTo != c.q || m.Body != c.body {
			t.Errorf("skip: %+v", m)
		}
	}
	mustBfc(t, dir, "submit", short)
	as(t, dir, benP)
	mustBfc(t, dir, "approve", short)
	if got := state(t, dir, short); got != "approved" {
		t.Errorf("state %s", got)
	}
}

// bfc-jzrd AC-9: bfc reply --skip refuses a Question that is not a Grill
// Question, someone the Question is not addressed to, and an agent; each
// exits with an error and writes nothing.
func TestReplySkipRefuses(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	grill := grillQuestion(t, dir, short, "Which cards fail?")
	person := strings.TrimSpace(mustBfc(t, dir, "ask", short, "--to", "ada@example.com", "-m", "A note to myself"))
	before := gitIn(t, dir, "rev-parse", plansRef)

	for _, c := range []struct {
		name, id, want string
		setup          func()
	}{
		{"not a Grill Question", person, "not a Grill Question", func() {}},
		{"someone else", grill, "only they can skip it", func() { as(t, dir, benP) }},
		{"inside an agent", grill, "agent", func() { as(t, dir, adaP); setEnv(t, agentEnv, "1") }},
	} {
		c.setup()
		if out, err := bfcIn(t, dir, "reply", "--skip", c.id); err == nil || !strings.Contains(out, c.want) {
			t.Errorf("%s: %v\n%s", c.name, err, out)
		}
	}
	if after := gitIn(t, dir, "rev-parse", plansRef); after != before {
		t.Error("a refused skip wrote to the plans ref")
	}
	setEnv(t, agentEnv, "")
	if out, err := bfcIn(t, dir, "reply", "--skip", grill, "--verbatim"); err == nil || !strings.Contains(out, "--verbatim") {
		t.Errorf("--skip with --verbatim: %v\n%s", err, out)
	}
}

// bfc-jzrd AC-3, AC-10: bfc show and --json mark a skipped Question as
// skipped by the author, and a later real answer replaces the skip.
func TestShowMarksSkippedQuestions(t *testing.T) {
	t.Parallel()
	dir := newLocalRepo(t)
	short, _ := newPlan(t, dir, "Payments")
	q := grillQuestion(t, dir, short, "Which cards fail?")
	sid := strings.TrimSpace(mustBfc(t, dir, "reply", "--skip", q))

	out := mustBfc(t, dir, "show", short)
	if !strings.Contains(out, "Question, skipped by Ada Lovelace") || strings.Contains(out, "Open questions") {
		t.Errorf("bfc show after a skip:\n%s", out)
	}
	type post struct {
		ID        string       `json:"id"`
		Answered  *bool        `json:"answered"`
		Skipped   bool         `json:"skipped"`
		SkippedBy *core.Person `json:"skipped_by"`
	}
	var got struct {
		Messages []post `json:"messages"`
	}
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "show", short, "--json")), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Messages) != 2 || got.Messages[0].SkippedBy == nil || got.Messages[0].SkippedBy.Email != adaP.Email ||
		!*got.Messages[0].Answered || !got.Messages[1].Skipped || got.Messages[1].ID != sid {
		t.Errorf("bfc show --json: %+v", got.Messages)
	}

	mustBfc(t, dir, "reply", q, "-m", "Only 3-D Secure cards.")
	out = mustBfc(t, dir, "show", short)
	if strings.Contains(out, "Question, skipped") || !strings.Contains(out, "Question, answered") {
		t.Errorf("bfc show after a real answer:\n%s", out)
	}
	got.Messages = nil
	if err := json.Unmarshal([]byte(mustBfc(t, dir, "show", short, "--json")), &got); err != nil {
		t.Fatal(err)
	}
	if got.Messages[0].SkippedBy != nil {
		t.Errorf("still skipped after a real answer: %+v", got.Messages[0])
	}
}

// bfc-jzrd AC-7, AC-10: bfc prime grill marks a skipped Question and tells
// the agent not to ask it again; a later real answer is shown instead.
func TestPrimeGrillMarksSkippedQuestions(t *testing.T) {
	t.Parallel()
	p := paymentsPlan(core.StateDraft)
	p.Plan, p.Status.RequiredApprovals, p.Status.Approvers = nil, 0, nil
	asked := core.Message{
		ID: ulid.MustParseStrict("01JD3K8Q2W5V7X9Y0Z1A2B3C5A"), Author: adaP, At: primeAt, Agent: claudeCode,
		To: []string{"ada@example.com"}, Ref: "intent.md", Body: "Which cards fail?",
	}
	skipped := core.Message{
		ID: ulid.MustParseStrict("01JD3K8Q2W5V7X9Y0Z1A2B3C5B"), Author: adaP, At: primeAt,
		ReplyTo: asked.ID.String(), Skipped: true, Body: core.SkipText,
	}
	golden(t, renderGrillString(t, topicView{Skill: testGrillSkill, Plan: p, Current: true, Messages: []core.Message{asked, skipped}}))

	answer := core.Message{
		ID: ulid.MustParseStrict("01JD3K8Q2W5V7X9Y0Z1A2B3C5C"), Author: adaP, At: primeAt,
		ReplyTo: asked.ID.String(), Body: "Only 3-D Secure cards.",
	}
	out := renderGrillString(t, topicView{Skill: testGrillSkill, Plan: p, Current: true, Messages: []core.Message{asked, skipped, answer}})
	if strings.Contains(out, "(skipped") || !strings.Contains(out, "(answered)") {
		t.Errorf("after a real answer:\n%s", out)
	}
}

// bfc-jzrd AC-1, AC-7: the TUI's Grill adapter skips with the code of bfc
// reply --skip; the snapshot marks the Question skipped and closed, and the
// plan can be submitted and approved.
func TestTUIGrillSkipUnblocksThePlan(t *testing.T) {
	t.Parallel()
	dir, short, id := draftWithPlan(t)
	q := grillQuestion(t, dir, short, "Which cards fail?")
	g := grillIn(t, dir)
	if err := g.Skip(context.Background(), short, q); err != nil {
		t.Fatal(err)
	}
	snap, err := g.Snapshot(context.Background(), short)
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Questions) != 1 || snap.Questions[0].Open || !snap.Questions[0].Skipped || len(snap.Others) != 0 {
		t.Errorf("snapshot after a skip: %+v", snap)
	}
	if err := g.Skip(context.Background(), short, q); err == nil {
		t.Error("a skipped Question was skipped again")
	}
	msgs := strings.Fields(gitIn(t, dir, "ls-tree", "--name-only", plansRef+":"+core.PlanDir(id)+"/messages"))
	if len(msgs) != 2 {
		t.Errorf("messages %q", msgs)
	}
	mustBfc(t, dir, "submit", short)
	as(t, dir, benP)
	mustBfc(t, dir, "approve", short)
}

// bfc-jzrd AC-3, AC-8, AC-13: a reviewer blocked only by a Grill Question
// learns it is a Grill block but may not skip it; the author may. Once it
// is skipped, approve is offered, the detail counts the skipped Grill
// Question and the Discussion marks it.
// A plan blocked by another Question is not a Grill-only block.
func TestTUIAdapterDetailOfSkippedGrillQuestions(t *testing.T) {
	t.Parallel()
	dir, short, _ := draftWithPlan(t)
	mustBfc(t, dir, "submit", short)
	q := grillQuestion(t, dir, short, "Which cards fail?")
	as(t, dir, janaP)
	d, err := reviewAdapter(t, dir).Detail(context.Background(), short)
	if err != nil {
		t.Fatal(err)
	}
	if d.BlockingQuestions != 1 || !d.GrillBlocking || d.SkippedGrillQuestions != 0 {
		t.Errorf("blocked by a Grill Question: %d, %v, %d", d.BlockingQuestions, d.GrillBlocking, d.SkippedGrillQuestions)
	}
	if d.SkippableGrillQuestions != 0 {
		t.Errorf("the reviewer may skip %d Grill Questions", d.SkippableGrillQuestions)
	}

	as(t, dir, adaP)
	if d, err = reviewAdapter(t, dir).Detail(context.Background(), short); err != nil {
		t.Fatal(err)
	}
	if d.SkippableGrillQuestions != 1 {
		t.Errorf("the author may skip %d Grill Questions, want 1", d.SkippableGrillQuestions)
	}
	mustBfc(t, dir, "reply", "--skip", q)
	as(t, dir, janaP)
	if d, err = reviewAdapter(t, dir).Detail(context.Background(), short); err != nil {
		t.Fatal(err)
	}
	if d.BlockingQuestions != 0 || !slices.Contains(d.Actions, tui.ActionApprove) || d.SkippedGrillQuestions != 1 {
		t.Errorf("after the skip: %d, %v, %d", d.BlockingQuestions, d.Actions, d.SkippedGrillQuestions)
	}
	if len(d.Messages) != 2 || d.Messages[0].SkippedBy != adaP.Name || !d.Messages[0].Answered {
		t.Errorf("Discussion: %+v", d.Messages)
	}

	mustBfc(t, dir, "ask", short, "--to", "ada@example.com", "-m", "Why?")
	if d, err = reviewAdapter(t, dir).Detail(context.Background(), short); err != nil {
		t.Fatal(err)
	}
	if d.BlockingQuestions != 1 || d.GrillBlocking {
		t.Errorf("blocked by a person's Question: %d, %v", d.BlockingQuestions, d.GrillBlocking)
	}
}

// bfc-jzrd AC-11: bfc prime plan lists skipped Grill Questions under "Not
// decided in the Grill"; one answered after its skip is not listed.
func TestPrimePlanListsSkippedQuestions(t *testing.T) {
	t.Parallel()
	p := paymentsPlan(core.StateDraft)
	p.Plan, p.Status.RequiredApprovals, p.Status.Approvers = nil, 0, nil
	ask := func(id, body string) core.Message {
		return core.Message{ID: ulid.MustParseStrict(id), Author: adaP, At: primeAt, Agent: claudeCode, To: []string{"ada@example.com"}, Ref: "intent.md", Body: body}
	}
	reply := func(id string, q core.Message, skipped bool, body string) core.Message {
		return core.Message{ID: ulid.MustParseStrict(id), Author: adaP, At: primeAt, ReplyTo: q.ID.String(), Skipped: skipped, Body: body}
	}
	q1, q2 := ask("01JD3K8Q2W5V7X9Y0Z1A2B3C5A", "Which cards fail?"), ask("01JD3K8Q2W5V7X9Y0Z1A2B3C5B", "Who is told?")
	msgs := []core.Message{q1, q2,
		reply("01JD3K8Q2W5V7X9Y0Z1A2B3C5C", q1, true, core.SkipText),
		reply("01JD3K8Q2W5V7X9Y0Z1A2B3C5D", q2, true, "Not decided yet."),
		reply("01JD3K8Q2W5V7X9Y0Z1A2B3C5E", q2, false, "The customer."),
	}
	golden(t, renderPlanTopicString(t, topicView{Skill: testPlanSkill, Template: testPlanTemplate, Plan: p, Current: true, Messages: msgs}))
}

// bfc-jzrd AC-11, AC-12: the built-in skills say what to do with skipped
// Questions and how the author skips open ones.
func TestSkillsTellAboutSkippedQuestions(t *testing.T) {
	t.Parallel()
	plan := string(builtInSkill(planSkill))
	for _, want := range []string{"Not decided in the Grill", "stated assumption", "Out of scope"} {
		if !strings.Contains(plan, want) {
			t.Errorf("write-plan lacks %q", want)
		}
	}
	grill := string(builtInSkill(grillSkill))
	if !strings.Contains(grill, "bfc reply --skip <id>") {
		t.Error("grill-intent lacks bfc reply --skip <id>")
	}
}
