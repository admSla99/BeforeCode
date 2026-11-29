package tui

import (
	"context"
	"fmt"
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func (f *fakeGrill) Skip(_ context.Context, _ string, questionID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.skips = append(f.skips, questionID)
	for i, q := range f.snap.Questions {
		if q.ID == questionID {
			f.snap.Questions[i].Open, f.snap.Questions[i].Skipped, f.snap.Questions[i].Answer = false, true, "Skipped in the Grill."
		}
	}
	return nil
}

func (f *fakeGrill) recordedSkips() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.skips)
}

func ctrlKey(tm interface{ Send(tea.Msg) }, r rune) {
	tm.Send(tea.KeyPressMsg{Code: r, Mod: tea.ModCtrl})
}

// bfc-jzrd AC-5: "Skip this Question" comes after "Write my own answer";
// enter on it skips the Question and goes on to the next open one.
func TestGrillSkipItemSkipsTheQuestion(t *testing.T) {
	t.Parallel()
	g := newFakeGrill().withOpenQuestion("Which currency?", "", "USD", "EUR").withOpenQuestion("Which country?", "")
	tm := newGrillModel(t, g)
	waitFor(t, tm, "› USD")
	for range 3 {
		pressKey(tm, tea.KeyDown)
	}
	waitFor(t, tm, "› Skip this Question")
	pressKey(tm, tea.KeyEnter)
	waitFor(t, tm, "Which country?")
	waitFor(t, tm, "Question 2 of 2 open")
	if got := g.recordedSkips(); !slices.Equal(got, []string{"Q1"}) {
		t.Errorf("skips = %q", got)
	}
	if got := g.recordedAnswers(); len(got) != 0 {
		t.Errorf("answers = %q", got)
	}
	finalGolden(t, tm)
}

// bfc-jzrd AC-5, AC-6, AC-7: ctrl+x in the answer line skips a Question
// without options; once the round is answered or skipped, the next round
// starts and tells the agent which Questions were skipped.
func TestGrillCtrlXSkipsAndTheNextRoundStarts(t *testing.T) {
	t.Parallel()
	g := newFakeGrill().askingRounds()
	tm := newGrillModel(t, g)
	waitFor(t, tm, "Enter starts the Grill")
	pressKey(tm, tea.KeyEnter)
	waitFor(t, tm, "Question 1 of 3 open")
	waitFor(t, tm, "ctrl+x skip")
	answerLine(tm, "One.")
	waitFor(t, tm, "Question 2 of 3 open")
	ctrlKey(tm, 'x')
	waitFor(t, tm, "Question 3 of 3 open")
	answerLine(tm, "Three.")
	waitFor(t, tm, "R2 Q1?")
	if err := tm.Quit(); err != nil {
		t.Fatal(err)
	}
	turns := g.recordedTurns()
	want := []GrillAnswer{{"R1 Q1?", "One."}, {"R1 Q2?", skippedAnswer}, {"R1 Q3?", "Three."}}
	if len(turns) != 2 || fmt.Sprint(turns[1].Answers) != fmt.Sprint(want) {
		t.Errorf("turns = %+v", turns)
	}
	if got := g.recordedSkips(); !slices.Equal(got, []string{"Q2"}) {
		t.Errorf("skips = %q", got)
	}
}

// bfc-jzrd AC-4: finish with open Grill Questions first lists them; esc
// goes back to the Question without writing anything.
func TestGrillFinishConfirmationEscGoesBack(t *testing.T) {
	t.Parallel()
	g := newFakeGrill().withOpenQuestion("Which currency?", "EUR", "USD", "EUR").withOpenQuestion("Which country?", "")
	tm := newGrillModel(t, g)
	waitFor(t, tm, "› EUR (recommended)")
	pressKey(tm, 'f')
	waitFor(t, tm, "skip them and finish")
	waitFor(t, tm, "Which country?")
	finalGolden(t, tm)

	tm = newGrillModel(t, g)
	waitFor(t, tm, "› EUR (recommended)")
	pressKey(tm, 'f')
	waitFor(t, tm, "skip them and finish")
	pressKey(tm, tea.KeyEscape)
	waitFor(t, tm, "enter send answer")
	if err := tm.Quit(); err != nil {
		t.Fatal(err)
	}
	if got := g.recordedSkips(); len(got) != 0 {
		t.Errorf("esc skipped %q", got)
	}
	if turns := g.recordedTurns(); len(turns) != 0 {
		t.Errorf("esc started %+v", turns)
	}
}

// bfc-jzrd AC-1, AC-4: confirming skips every open Grill Question, then
// sums up; ctrl+f in the answer line asks the same.
func TestGrillFinishConfirmationSkipsAll(t *testing.T) {
	t.Parallel()
	g := newFakeGrill().withOpenQuestion("Which currency?", "").withOpenQuestion("Which country?", "")
	tm := newGrillModel(t, g)
	waitFor(t, tm, "Question 1 of 2 open")
	ctrlKey(tm, 'f')
	waitFor(t, tm, "skip them and finish")
	pressKey(tm, tea.KeyEnter)
	waitFor(t, tm, "Summary: success")
	if err := tm.Quit(); err != nil {
		t.Fatal(err)
	}
	if got := g.recordedSkips(); !slices.Equal(got, []string{"Q1", "Q2"}) {
		t.Errorf("skips = %q", got)
	}
	if turns := g.recordedTurns(); len(turns) != 1 || turns[0].Kind != TurnSummary {
		t.Errorf("turns = %+v", turns)
	}
}

// bfc-jzrd AC-7: skipped Questions are not shown again in the Grill.
func TestGrillHidesSkippedQuestions(t *testing.T) {
	t.Parallel()
	g := newFakeGrill().withOpenQuestion("Which currency?", "").withOpenQuestion("Which country?", "")
	g.snap.Questions[0].Open, g.snap.Questions[0].Answer = false, "EUR."
	g.snap.Questions[1].Open, g.snap.Questions[1].Skipped, g.snap.Questions[1].Answer = false, true, "Skipped in the Grill."
	tm := newGrillModel(t, g)
	waitFor(t, tm, "answered (1)")
	finalGolden(t, tm)
}
