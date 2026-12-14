package tui

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/exp/teatest/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

// fakeGrill is the test adapter of Grill: an in-memory Grill whose agent
// follows a script.
type fakeGrill struct {
	mu      sync.Mutex
	snap    GrillSnapshot
	turns   []GrillTurn
	answers []string
	skips   []string
	// script returns what the agent of a turn writes; ask, when set, is
	// the Question it records before the turn ends.
	script func(t GrillTurn) (text string, ask string, err error)
	// hold, when set, keeps every turn running until it is closed; with
	// holdKinds set, only turns of those kinds.
	hold      chan struct{}
	holdKinds []GrillTurnKind
	// tool, when set, is a command the agent runs in every turn.
	tool string
	// askLate records the Question only after hold is closed.
	askLate bool
	// noSave makes the write-plan turn end without storing plan.md.
	noSave bool
	// answerHold, when set, keeps Answer from returning until it is closed.
	answerHold chan struct{}
	n          int
}

func newFakeGrill() *fakeGrill {
	return &fakeGrill{
		snap: GrillSnapshot{ShortID: "bfc-5v7x", Title: "Payments via Stripe", State: core.StateDraft,
			Author: "Jana Nováková", AuthorEmail: "jana@example.com"},
		script: func(t GrillTurn) (string, string, error) {
			switch t.Kind {
			case TurnSummary:
				return "Summary: success is a test-card checkout. Next: write plan.md.", "", nil
			case TurnWritePlan:
				return "Wrote plan.md.", "", nil
			}
			return "", "", nil
		},
	}
}

// questions are what the scripted agent asks, in order.
var questions = []string{
	"What observable result would prove it worked?",
	"What happens when a card payment fails?",
	"Is stock held while a payment is pending?",
}

// asking makes the agent ask the next of questions in every Grill turn.
func (f *fakeGrill) asking() *fakeGrill {
	base := f.script
	f.script = func(t GrillTurn) (string, string, error) {
		if t.Kind != TurnAsk {
			return base(t)
		}
		q := questions[f.askedCount()%len(questions)]
		return q, q, nil
	}
	return f
}

// nextRound is the round new Questions belong to, like core.GrillRounds:
// the last round while one of its Questions is open, else a new one; mu is
// held.
func (f *fakeGrill) nextRound() int {
	last, open := 0, false
	for _, q := range f.snap.Questions {
		if q.Round > last {
			last, open = q.Round, false
		}
		if q.Round == last && q.Open {
			open = true
		}
	}
	if open {
		return last
	}
	return last + 1
}

// askedCount is the number of Questions asked so far; mu is held.
func (f *fakeGrill) askedCount() int { return len(f.snap.Questions) }

func (f *fakeGrill) Snapshot(context.Context, string) (GrillSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	s := f.snap
	s.Questions = slices.Clone(s.Questions)
	s.Others = slices.Clone(s.Others)
	return s, nil
}

func (f *fakeGrill) Turn(ctx context.Context, _ string, t GrillTurn) (<-chan GrillEvent, error) {
	f.mu.Lock()
	f.turns = append(f.turns, t)
	text, ask, err := f.script(t)
	hold, tool, late := f.hold, f.tool, f.askLate
	if len(f.holdKinds) > 0 && !slices.Contains(f.holdKinds, t.Kind) {
		hold = nil
	}
	f.mu.Unlock()
	ch := make(chan GrillEvent)
	go func() {
		defer close(ch)
		send := func(e GrillEvent) bool {
			select {
			case ch <- e:
				return true
			case <-ctx.Done():
				return false
			}
		}
		// The text streams in two pieces.
		half := len(text) / 2
		if !send(GrillEvent{Text: text[:half]}) {
			return
		}
		if tool != "" && !send(GrillEvent{Tool: tool}) {
			return
		}
		// ask holds the Questions of the round, separated by NUL.
		record := func() {
			if ask == "" {
				return
			}
			f.mu.Lock()
			defer f.mu.Unlock()
			round := f.nextRound()
			for _, a := range strings.Split(ask, "\x00") {
				f.n++
				f.snap.Questions = append(f.snap.Questions, GrillQuestion{ID: "Q" + string(rune('0'+f.n)), Text: a, Open: true, Round: round})
			}
		}
		if !late {
			record()
		}
		if hold != nil {
			select {
			case <-hold:
			case <-ctx.Done():
				ch <- GrillEvent{Err: ctx.Err()}
				return
			}
		}
		if late {
			record()
		}
		if !send(GrillEvent{Text: text[half:]}) {
			return
		}
		if err != nil {
			send(GrillEvent{Err: err})
			return
		}
		if t.Kind == TurnWritePlan && !f.noSave {
			f.mu.Lock()
			f.snap.PlanWritten = true
			f.mu.Unlock()
			send(GrillEvent{PlanSaved: true})
		}
	}()
	return ch, nil
}

func (f *fakeGrill) Answer(_ context.Context, _ string, questionID, text string) error {
	if f.answerHold != nil {
		<-f.answerHold
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.answers = append(f.answers, questionID+" "+text)
	for i, q := range f.snap.Questions {
		if q.ID == questionID {
			f.snap.Questions[i].Open, f.snap.Questions[i].Answer = false, text
		}
	}
	return nil
}

func (f *fakeGrill) recordedTurns() []GrillTurn {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.turns)
}

// newGrillModel starts the Grill screen of bfc-5v7x in an 80x24 terminal.
func newGrillModel(t *testing.T, g *fakeGrill) *teatest.TestModel {
	t.Helper()
	return newTestModel(t, NewGrill(g, "bfc-5v7x"), 80, 24)
}

// finishSkipping finishes from the answer line and confirms skipping the
// open Questions (ADR 0019).
func finishSkipping(t *testing.T, tm *teatest.TestModel) {
	t.Helper()
	tm.Send(tea.KeyPressMsg{Code: 'f', Mod: tea.ModCtrl})
	waitFor(t, tm, "skip them and finish")
	pressKey(tm, tea.KeyEnter)
}

func typeText(tm *teatest.TestModel, s string) {
	for _, r := range s {
		tm.Send(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

func pressKey(tm *teatest.TestModel, code rune) {
	tm.Send(tea.KeyPressMsg{Code: code, Text: printable(code)})
}

func printable(r rune) string {
	if r >= 32 && r < 127 {
		return string(r)
	}
	return ""
}

// finalGolden quits and compares the final view with the golden file.
func finalGolden(t *testing.T, tm *teatest.TestModel) {
	t.Helper()
	tm.Send(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	out := tm.FinalModel(t, teatest.WithFinalTimeout(5*time.Second)).(GrillScreen).View().Content
	golden(t, ansi.Strip(out))
}

// AC-2: before the first turn the screen says how to start; the header
// names the plan, the status bar the author.
func TestGrillBeforeTheFirstTurn(t *testing.T) {
	t.Parallel()
	tm := newGrillModel(t, newFakeGrill())
	waitFor(t, tm, "Enter starts the Grill")
	finalGolden(t, tm)
}

// AC-2, AC-3: a turn streams the agent's text, then the screen waits for
// the answer to the Question the agent recorded; the answer is stored and
// starts the next turn; answered Questions are listed below the open one.
func TestGrillAsksAndRecordsTheAnswer(t *testing.T) {
	t.Parallel()
	g := newFakeGrill().asking()
	tm := newGrillModel(t, g)
	waitFor(t, tm, "Enter starts the Grill")
	pressKey(tm, tea.KeyEnter)
	waitFor(t, tm, "send answer")
	typeText(tm, "A test-card checkout turns the order paid.")
	pressKey(tm, tea.KeyEnter)
	waitFor(t, tm, "answered (1)")
	waitFor(t, tm, questions[1])
	waitFor(t, tm, "send answer")
	finalGolden(t, tm)

	g.mu.Lock()
	defer g.mu.Unlock()
	if want := []string{"Q1 A test-card checkout turns the order paid."}; !slices.Equal(g.answers, want) {
		t.Errorf("answers = %q, want %q", g.answers, want)
	}
	if len(g.turns) != 2 || g.turns[0].Kind != TurnAsk || g.turns[0].Round != 1 || len(g.turns[0].Answers) != 0 ||
		g.turns[1].Round != 2 || len(g.turns[1].Answers) != 1 || g.turns[1].Answers[0] != (GrillAnswer{questions[0], "A test-card checkout turns the order paid."}) {
		t.Errorf("turns = %+v", g.turns)
	}
}

// #92: a turn that ends without a recorded Question means the agent has
// nothing left to ask. It is not an error: the screen shows what the agent
// wrote and offers to finish, and f starts the summary.
func TestGrillTurnWithoutAQuestionOffersToFinish(t *testing.T) {
	t.Parallel()
	g := newFakeGrill()
	base := g.script
	g.script = func(turn GrillTurn) (string, string, error) {
		if turn.Kind == TurnAsk {
			return "Nothing is left to ask: the Intent says who, what and how we know it worked.", "", nil
		}
		return base(turn)
	}
	tm := newGrillModel(t, g)
	waitFor(t, tm, "Enter starts the Grill")
	pressKey(tm, tea.KeyEnter)
	waitFor(t, tm, "f finish")
	finalGolden(t, tm)
}

// #92: f after a turn without a Question finishes the Grill, even before
// any Question was asked.
func TestGrillFinishesAfterATurnWithoutAQuestion(t *testing.T) {
	t.Parallel()
	g := newFakeGrill()
	base := g.script
	g.script = func(turn GrillTurn) (string, string, error) {
		if turn.Kind == TurnAsk {
			return "Nothing is left to ask.", "", nil
		}
		return base(turn)
	}
	tm := newGrillModel(t, g)
	waitFor(t, tm, "Enter starts the Grill")
	pressKey(tm, tea.KeyEnter)
	waitFor(t, tm, "f finish")
	pressKey(tm, 'f')
	turns := waitTurns(t, g, 3)
	if err := tm.Quit(); err != nil {
		t.Fatal(err)
	}
	if turns[0].Kind != TurnAsk || turns[1].Kind != TurnSummary || turns[2].Kind != TurnWritePlan {
		t.Errorf("turns = %+v", turns)
	}
}

// AC-4: a failed turn shows the reason, and Enter retries.
func TestGrillAgentErrorAndRetry(t *testing.T) {
	t.Parallel()
	g := newFakeGrill().asking()
	fail := true
	base := g.script
	g.script = func(turn GrillTurn) (string, string, error) {
		if fail {
			fail = false
			return "", "", errors.New("claude exited with status 1: rate limited")
		}
		return base(turn)
	}
	tm := newGrillModel(t, g)
	waitFor(t, tm, "Enter starts the Grill")
	pressKey(tm, tea.KeyEnter)
	waitFor(t, tm, "rate limited")
	waitFor(t, tm, "enter retry")
	pressKey(tm, tea.KeyEnter)
	waitFor(t, tm, "send answer")
	waitFor(t, tm, questions[0])
	if n := len(g.recordedTurns()); n != 2 {
		t.Errorf("%d turns, want 2", n)
	}
}

// AC-4: Esc during a turn stops it. Before the agent recorded its Question
// the screen is idle; after, it waits for the answer.
func TestGrillEscCancelsTheTurn(t *testing.T) {
	t.Parallel()
	g := newFakeGrill().asking()
	g.hold = make(chan struct{}) // turns run until cancelled
	tm := newGrillModel(t, g)
	waitFor(t, tm, "Enter starts the Grill")
	pressKey(tm, tea.KeyEnter)
	waitFor(t, tm, "agent is thinking")
	// The screen shows "agent is thinking" as soon as the turn starts, but
	// the fake agent records its Question later, in the turn's goroutine.
	// Esc before that ends the turn without a Question, which
	// TestGrillEscBeforeTheQuestionIsRecorded covers; here Esc comes after.
	waitAsked(t, g, 1)
	pressKey(tm, tea.KeyEscape)
	waitFor(t, tm, "Turn cancelled")
	waitFor(t, tm, "send answer")
	waitFor(t, tm, questions[0])
	finalGolden(t, tm)
}

// waitAsked waits until the fake agent has recorded at least n Questions.
func waitAsked(t *testing.T, f *fakeGrill, n int) {
	t.Helper()
	count := func() int {
		f.mu.Lock()
		defer f.mu.Unlock()
		return f.askedCount()
	}
	deadline := time.Now().Add(waitLimit)
	for count() < n {
		if time.Now().After(deadline) {
			t.Fatalf("waitAsked: %d Questions after %s, want %d", count(), waitLimit, n)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// AC-4: Esc in any other state asks the app to return to the plan detail.
func TestGrillEscLeaves(t *testing.T) {
	t.Parallel()
	m := NewGrill(newFakeGrill(), "bfc-5v7x")
	next, _ := m.Update(m.load(0)())
	_, cmd := next.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if cmd == nil {
		t.Fatal("esc does nothing")
	}
	if _, ok := cmd().(closeGrillMsg); !ok {
		t.Errorf("esc sends %T, want closeGrillMsg", cmd())
	}
}

// AC-6: when sync brings an answer to the open Question from elsewhere, the
// answer line closes and Enter continues; Messages from others appear.
func TestGrillSyncBringsAnAnswerFromElsewhere(t *testing.T) {
	t.Parallel()
	g := newFakeGrill().asking()
	tm := newGrillModel(t, g)
	waitFor(t, tm, "Enter starts the Grill")
	pressKey(tm, tea.KeyEnter)
	waitFor(t, tm, "send answer")
	g.mu.Lock()
	g.snap.Questions[0].Open, g.snap.Questions[0].Answer = false, "Answered in the CLI."
	g.snap.Others = append(g.snap.Others, GrillMessage{Who: "Peter Horváth", Text: "Should refunds stay out?"})
	g.mu.Unlock()
	tm.Send(reloadGrillMsg{})
	waitFor(t, tm, "answered elsewhere")
	waitFor(t, tm, "Should refunds stay out?")
	finalGolden(t, tm)
}

// #92: a Question that sync brings while nothing was left to ask is shown
// and waits for its answer.
func TestGrillSyncBringsAQuestionAfterNothingWasLeft(t *testing.T) {
	t.Parallel()
	g := newFakeGrill()
	base := g.script
	g.script = func(turn GrillTurn) (string, string, error) {
		if turn.Kind == TurnAsk {
			return "Nothing is left to ask.", "", nil
		}
		return base(turn)
	}
	tm := newGrillModel(t, g)
	waitFor(t, tm, "Enter starts the Grill")
	pressKey(tm, tea.KeyEnter)
	waitFor(t, tm, "f finish")
	g.mu.Lock()
	g.snap.Questions = append(g.snap.Questions, GrillQuestion{ID: "01JD3K8Q2W5V7X9Y0Z1A2B3C9Z", Text: "Which currencies?", Open: true})
	g.mu.Unlock()
	tm.Send(reloadGrillMsg{})
	waitFor(t, tm, "send answer")
	waitFor(t, tm, "Which currencies?")
	finalGolden(t, tm)
}

// waitTurns waits until the fake agent was asked for n turns and returns
// them.
func waitTurns(t *testing.T, g *fakeGrill, n int) []GrillTurn {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for len(g.recordedTurns()) < n && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	turns := g.recordedTurns()
	if len(turns) < n {
		t.Fatalf("turns = %+v, want %d", turns, n)
	}
	return turns
}

// finishToWrite starts a Grill whose write turn runs until it is
// cancelled, answers nothing and finishes; it returns once plan.md is being
// written.
func finishToWrite(t *testing.T, g *fakeGrill) *teatest.TestModel {
	t.Helper()
	g.hold, g.holdKinds = make(chan struct{}), []GrillTurnKind{TurnWritePlan}
	tm := newGrillModel(t, g)
	waitFor(t, tm, "Enter starts the Grill")
	pressKey(tm, tea.KeyEnter)
	waitFor(t, tm, "send answer")
	finishSkipping(t, tm)
	waitFor(t, tm, "writing plan.md")
	return tm
}

// bfc-agh0 AC-1, AC-3: after f the summary turn runs and the write turn
// follows with no other key, without Force; the summary stays on the screen.
func TestGrillFinishWritesPlanMd(t *testing.T) {
	t.Parallel()
	g := newFakeGrill().asking()
	tm := finishToWrite(t, g)
	waitFor(t, tm, "Claude is writing plan.md")
	if out := screen(t, tm); !strings.Contains(out, "Summary: success is a test-card checkout") {
		t.Errorf("the summary is gone while plan.md is written:\n%s", out)
	}
	turns := waitTurns(t, g, 3)
	if kinds := []GrillTurnKind{turns[0].Kind, turns[1].Kind, turns[2].Kind}; !slices.Equal(kinds, []GrillTurnKind{TurnAsk, TurnSummary, TurnWritePlan}) || turns[2].Force {
		t.Errorf("turns = %+v", turns)
	}
	if err := tm.Quit(); err != nil {
		t.Fatal(err)
	}
}

// bfc-agh0 AC-2: when plan.md is written, the write turn follows with Force
// and the screen asks nothing.
func TestGrillFinishAdaptsAWrittenPlanMd(t *testing.T) {
	t.Parallel()
	g := newFakeGrill().asking()
	g.snap.PlanWritten = true
	tm := finishToWrite(t, g)
	if out := screen(t, tm); strings.Contains(out, "Replace it") || strings.Contains(out, "already written") {
		t.Errorf("the screen asks before replacing plan.md:\n%s", out)
	}
	if turns := waitTurns(t, g, 3); turns[2].Kind != TurnWritePlan || !turns[2].Force {
		t.Errorf("turns = %+v", turns)
	}
	if err := tm.Quit(); err != nil {
		t.Fatal(err)
	}
}

// bfc-agh0 AC-4: Esc during the summary turn starts no write turn.
func TestGrillEscDuringTheSummaryWritesNothing(t *testing.T) {
	t.Parallel()
	g := newFakeGrill().asking()
	g.hold, g.holdKinds = make(chan struct{}), []GrillTurnKind{TurnSummary}
	tm := newGrillModel(t, g)
	waitFor(t, tm, "Enter starts the Grill")
	pressKey(tm, tea.KeyEnter)
	waitFor(t, tm, "send answer")
	finishSkipping(t, tm)
	waitFor(t, tm, "summing up")
	pressKey(tm, tea.KeyEscape)
	waitFor(t, tm, "Turn cancelled")
	waitFor(t, tm, "Enter continues the Grill")
	if err := tm.Quit(); err != nil {
		t.Fatal(err)
	}
	if turns := g.recordedTurns(); len(turns) != 2 || turns[1].Kind != TurnSummary {
		t.Errorf("turns = %+v", turns)
	}
}

// bfc-agh0 AC-4: Esc during the write turn ends the Grill with the summary
// on the screen and w to write plan.md.
func TestGrillEscDuringTheWriteEndsTheGrill(t *testing.T) {
	t.Parallel()
	g := newFakeGrill().asking()
	tm := finishToWrite(t, g)
	pressKey(tm, tea.KeyEscape)
	waitFor(t, tm, "Turn cancelled")
	waitFor(t, tm, "w write plan.md")
	finalGolden(t, tm)
}

// bfc-agh0 AC-4: w in the ended state starts the write turn again without
// any question, with Force when plan.md is written.
func TestGrillWRestartsTheCancelledWrite(t *testing.T) {
	t.Parallel()
	g := newFakeGrill().asking()
	g.snap.PlanWritten = true
	tm := finishToWrite(t, g)
	pressKey(tm, tea.KeyEscape)
	waitFor(t, tm, "w write plan.md")
	pressKey(tm, 'w')
	waitFor(t, tm, "Claude is writing plan.md")
	turns := waitTurns(t, g, 4)
	if turns[3].Kind != TurnWritePlan || !turns[3].Force {
		t.Errorf("turns = %+v", turns)
	}
	if out := screen(t, tm); strings.Contains(out, "Replace it") {
		t.Errorf("w asks before replacing plan.md:\n%s", out)
	}
	if err := tm.Quit(); err != nil {
		t.Fatal(err)
	}
}

// bfc-agh0 AC-4: Enter retries a write turn that failed, with its Force.
func TestGrillRetriesAFailedWrite(t *testing.T) {
	t.Parallel()
	g := newFakeGrill().asking()
	g.snap.PlanWritten = true
	base := g.script
	fail := true
	g.script = func(turn GrillTurn) (string, string, error) {
		if turn.Kind == TurnWritePlan && fail {
			fail = false
			return "", "", errors.New("rate limited")
		}
		return base(turn)
	}
	tm := newGrillModel(t, g)
	waitFor(t, tm, "Enter starts the Grill")
	pressKey(tm, tea.KeyEnter)
	waitFor(t, tm, "send answer")
	finishSkipping(t, tm)
	waitFor(t, tm, "rate limited")
	waitFor(t, tm, "enter retry")
	pressKey(tm, tea.KeyEnter)
	turns := waitTurns(t, g, 4)
	if turns[3].Kind != TurnWritePlan || !turns[3].Force {
		t.Errorf("turns = %+v", turns)
	}
	if err := tm.Quit(); err != nil {
		t.Fatal(err)
	}
}

// openGrill starts the app with a Grill, opens the plan bfc-5v7x and
// presses g.
func openGrill(t *testing.T, f *fakeTeam, g *fakeGrill) *teatest.TestModel {
	t.Helper()
	app := NewApp(f, f, AppOptions{Interval: time.Hour, Grill: g})
	app.now = func() time.Time { return t0 }
	tm := newTestModel(t, app, 80, 24)
	toPlanList(t, tm)
	send(tm, "enter")
	waitFor(t, tm, "g grill")
	send(tm, "g")
	waitFor(t, tm, "Enter starts the Grill")
	return tm
}

// AC-1: g on the plan detail opens the Grill; esc returns to the detail.
func TestAppGrillOpensFromTheDetailAndEscReturns(t *testing.T) {
	f := newFakeTeam()
	tm := openGrill(t, f, newFakeGrill())
	send(tm, "esc")
	waitFor(t, tm, "Affected areas")
	if out := screen(t, tm); !strings.Contains(out, "bfc-5v7x") || strings.Contains(out, "Enter starts the Grill") {
		t.Errorf("not back on the detail:\n%s", out)
	}
}

// AC-1: a closed plan offers no Grill.
func TestAppNoGrillForAClosedPlan(t *testing.T) {
	f := newFakeTeam()
	d := f.details["bfc-5v7x"]
	d.State, d.Editable, d.Actions = core.StateClosed, false, nil
	f.details["bfc-5v7x"] = d
	app := NewApp(f, f, AppOptions{Interval: time.Hour, Grill: newFakeGrill()})
	tm := newTestModel(t, app, 80, 24)
	toPlanList(t, tm)
	send(tm, "enter")
	waitFor(t, tm, "Affected areas")
	send(tm, "g", "tab")
	waitFor(t, tm, "Problem") // tab still switched documents: g did nothing
	if out := screen(t, tm); strings.Contains(out, "g grill") || strings.Contains(out, "Enter starts the Grill") {
		t.Errorf("a closed plan offers the Grill:\n%s", out)
	}
}

// AC-6, AC-7: every answer is a local change the app syncs after; writing
// plan.md returns to the detail on plan.md and syncs.
func TestAppGrillSyncsAndReturnsOnPlanMd(t *testing.T) {
	f := newFakeTeam()
	g := newFakeGrill().asking()
	tm := openGrill(t, f, g)
	before := f.syncCount()
	send(tm, "enter")
	waitFor(t, tm, "send answer")
	typeText(tm, "Paid without anyone touching it.")
	send(tm, "enter")
	waitFor(t, tm, "answered (1)")
	deadline := time.Now().Add(5 * time.Second)
	for f.syncCount() <= before && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if f.syncCount() <= before {
		t.Error("no sync after the answer")
	}
	waitFor(t, tm, "send answer")
	finishSkipping(t, tm)
	waitFor(t, tm, "Affected areas") // the detail, on plan.md, with no other key
	if out := screen(t, tm); strings.Contains(out, "Grill finished") {
		t.Errorf("still on the Grill:\n%s", out)
	}
}

// AC-6: a sync that brings changes reloads the Grill.
func TestAppSyncReloadsTheGrill(t *testing.T) {
	f := newFakeTeam()
	g := newFakeGrill()
	tm := openGrill(t, f, g)
	g.mu.Lock()
	g.snap.Others = append(g.snap.Others, GrillMessage{Who: "Peter Horváth", Text: "Refunds?"})
	g.mu.Unlock()
	f.mu.Lock()
	f.syncFn = func() SyncResult { return SyncResult{Outcome: SyncOK, Changed: true} }
	f.mu.Unlock()
	tm.Send(syncTickMsg{})
	waitFor(t, tm, "Peter Horváth: Refunds?")
	_ = screen(t, tm)
}

// While the agent runs a command, the screen shows it, so a long turn
// without text still shows progress.
func TestGrillShowsTheAgentsCommand(t *testing.T) {
	t.Parallel()
	g := newFakeGrill().asking()
	g.hold = make(chan struct{})
	g.tool = "bfc ask bfc-5v7x --to jana@example.com"
	tm := newGrillModel(t, g)
	waitFor(t, tm, "Enter starts the Grill")
	pressKey(tm, tea.KeyEnter)
	waitFor(t, tm, "› bfc ask bfc-5v7x --to jana@example.com")
	close(g.hold)
	waitFor(t, tm, "send answer")
	if err := tm.Quit(); err != nil {
		t.Fatal(err)
	}
}

// AC-4: Esc before the agent recorded its Question leaves the Grill idle.
func TestGrillEscBeforeTheQuestionIsRecorded(t *testing.T) {
	t.Parallel()
	g := newFakeGrill().asking()
	g.hold, g.askLate = make(chan struct{}), true
	tm := newGrillModel(t, g)
	waitFor(t, tm, "Enter starts the Grill")
	pressKey(tm, tea.KeyEnter)
	waitFor(t, tm, "agent is thinking")
	pressKey(tm, tea.KeyEscape)
	waitFor(t, tm, "Turn cancelled")
	waitFor(t, tm, "enter start the Grill")
	if err := tm.Quit(); err != nil {
		t.Fatal(err)
	}
}

// While the answer is being stored, a second Enter stores nothing more and
// starts no second turn.
func TestGrillStoresAnAnswerOnce(t *testing.T) {
	t.Parallel()
	g := newFakeGrill().asking()
	tm := newGrillModel(t, g)
	waitFor(t, tm, "Enter starts the Grill")
	pressKey(tm, tea.KeyEnter)
	waitFor(t, tm, "send answer")
	g.mu.Lock()
	g.answerHold = make(chan struct{})
	g.mu.Unlock()
	typeText(tm, "Paid on its own.")
	pressKey(tm, tea.KeyEnter)
	waitFor(t, tm, "saving…")
	pressKey(tm, tea.KeyEnter)
	typeText(tm, "x")
	close(g.answerHold)
	waitFor(t, tm, "answered (1)")
	waitFor(t, tm, "send answer")
	if err := tm.Quit(); err != nil {
		t.Fatal(err)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.answers) != 1 || len(g.turns) != 2 || len(g.turns[1].Answers) != 1 || g.turns[1].Answers[0].Answer != "Paid on its own." {
		t.Errorf("answers = %q, turns = %+v", g.answers, g.turns)
	}
}

// AC-4: a failed summary is retried as a summary.
func TestGrillRetriesTheTurnThatFailed(t *testing.T) {
	t.Parallel()
	g := newFakeGrill().asking()
	base := g.script
	fail := true
	g.script = func(turn GrillTurn) (string, string, error) {
		if turn.Kind == TurnSummary && fail {
			fail = false
			return "", "", errors.New("rate limited")
		}
		return base(turn)
	}
	tm := newGrillModel(t, g)
	waitFor(t, tm, "Enter starts the Grill")
	pressKey(tm, tea.KeyEnter)
	waitFor(t, tm, "send answer")
	finishSkipping(t, tm)
	waitFor(t, tm, "rate limited")
	waitFor(t, tm, "enter retry") // the open Question was skipped
	pressKey(tm, tea.KeyEnter)
	if turns := waitTurns(t, g, 4); turns[2].Kind != TurnSummary || turns[3].Kind != TurnWritePlan {
		t.Errorf("turns = %+v", turns)
	}
	if err := tm.Quit(); err != nil {
		t.Fatal(err)
	}
}

// A turn that fails after the agent recorded its Question waits for the
// answer; the error stays on the notice line.
func TestGrillErrorAfterTheQuestionWaitsForTheAnswer(t *testing.T) {
	t.Parallel()
	g := newFakeGrill()
	g.script = func(GrillTurn) (string, string, error) {
		return "Which cards fail?", "Which cards fail?", errors.New("connection reset")
	}
	tm := newGrillModel(t, g)
	waitFor(t, tm, "Enter starts the Grill")
	pressKey(tm, tea.KeyEnter)
	waitFor(t, tm, "connection reset")
	waitFor(t, tm, "send answer")
	if err := tm.Quit(); err != nil {
		t.Fatal(err)
	}
}

// AC-7: a write-plan turn that ends without storing plan.md is an error,
// not a return to the detail.
func TestGrillWritePlanWithoutSavingIsAnError(t *testing.T) {
	t.Parallel()
	g := newFakeGrill().asking()
	g.noSave = true
	tm := newGrillModel(t, g)
	waitFor(t, tm, "Enter starts the Grill")
	pressKey(tm, tea.KeyEnter)
	waitFor(t, tm, "send answer")
	finishSkipping(t, tm)
	waitFor(t, tm, "without saving plan.md")
	if err := tm.Quit(); err != nil {
		t.Fatal(err)
	}
}

// Esc that comes after the write-plan turn stored plan.md still reports the
// edit, so the app syncs and shows it.
func TestGrillLateEscStillReportsTheSavedPlan(t *testing.T) {
	t.Parallel()
	m := NewGrill(newFakeGrill(), "bfc-5v7x")
	m.loaded, m.phase, m.turn = true, phaseWriting, GrillTurn{Kind: TurnWritePlan}
	m.cancel = func() {}
	next, _ := m.Update(grillEventMsg{ev: GrillEvent{PlanSaved: true}})
	next, _ = next.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	_, cmd := next.Update(grillEventMsg{done: true})
	if cmd == nil {
		t.Fatal("no message after the turn")
	}
	if msg, ok := cmd().(PlanEditedMsg); !ok || !msg.Changed {
		t.Errorf("after the turn: %#v, want PlanEditedMsg{Changed: true}", cmd())
	}
}

// AC-4: ctrl+c during a turn stops the agent and quits once it has ended.
func TestGrillCtrlCStopsTheTurnFirst(t *testing.T) {
	t.Parallel()
	m := NewGrill(newFakeGrill(), "bfc-5v7x")
	cancelled := false
	m.loaded, m.phase, m.turn = true, phaseThinking, GrillTurn{Kind: TurnAsk}
	m.cancel = func() { cancelled = true }
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if !cancelled || cmd != nil {
		t.Fatalf("ctrl+c must cancel and wait: cancelled=%v cmd=%v", cancelled, cmd != nil)
	}
	_, cmd = next.Update(grillEventMsg{done: true})
	if cmd == nil {
		t.Fatal("no quit after the turn ended")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Errorf("after the turn: %T, want tea.QuitMsg", cmd())
	}
}
