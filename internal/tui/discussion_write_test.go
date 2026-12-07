package tui

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/exp/teatest/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

// discussionRefs are the ref choices of planMD, as the adapter gives them.
func discussionRefs() []RefChoice {
	return []RefChoice{
		{Label: "the whole plan"}, {Label: "intent.md", Ref: "intent.md"},
		{Label: "## Context", Ref: "plan.md#context"}, {Label: "## Approach", Ref: "plan.md#approach"},
		{Label: "## Affected areas", Ref: "plan.md#affected-areas"}, {Label: "## Out of scope", Ref: "plan.md#out-of-scope"},
		{Label: "## Tasks", Ref: "plan.md#tasks"}, {Label: "## Acceptance criteria", Ref: "plan.md#acceptance-criteria"},
		{Label: "AC-1: With an invalid card the API returns 402.", Ref: "plan.md#AC-1"},
		{Label: "AC-2: A successful payment sends exactly one confirmation email.", Ref: "plan.md#AC-2"},
		{Label: "AC-3: The feature flag can switch back without a deploy.", Ref: "plan.md#AC-3"},
	}
}

// openDiscussion starts the app, opens bfc-5v7x of f with the ref choices
// and switches to the discussion tab.
func openDiscussion(t *testing.T, f *fakeTeam, opts AppOptions) *teatest.TestModel {
	t.Helper()
	d := f.details["bfc-5v7x"]
	d.Refs = discussionRefs()
	f.details["bfc-5v7x"] = d
	tm := startAppWith(t, f, opts)
	send(tm, "tab", "tab", "tab")
	waitFor(t, tm, "Agreed.")
	return tm
}

// localMode keeps the timer-dependent sync status out of golden files.
var localMode = AppOptions{Interval: time.Hour, Local: true}

// AC-5: n, a heading from the picker, an empty to and a text write a
// Message about that heading with no to.
func TestAppDiscussionNewThreadOnAHeading(t *testing.T) {
	f := discussionTeam()
	tm := openDiscussion(t, f, localMode)
	send(tm, "n")
	waitFor(t, tm, "the whole plan")
	send(tm, "down", "down", "down", "down", "enter")
	waitFor(t, tm, "To (")
	send(tm, "enter")
	waitFor(t, tm, "Message about plan.md#affected-areas")
	typeText(tm, "Is checkout/ in scope?")
	send(tm, "enter")
	waitFor(t, tm, "Message written")
	_ = screen(t, tm)
	if got := f.count(&f.asks); len(got) != 1 || got[0] != "bfc-5v7x to= ref=plan.md#affected-areas Is checkout/ in scope?" {
		t.Errorf("asks = %q", got)
	}
}

// AC-5: with to set, the Message is a Question to those addressees.
func TestAppDiscussionNewQuestion(t *testing.T) {
	f := discussionTeam()
	tm := openDiscussion(t, f, localMode)
	send(tm, "n")
	waitFor(t, tm, "the whole plan")
	send(tm, "enter")
	waitFor(t, tm, "To (")
	typeText(tm, "jana@example.com, ai")
	send(tm, "enter")
	waitFor(t, tm, "Question to jana@example.com, ai")
	typeText(tm, "Ready for review?")
	send(tm, "enter")
	waitFor(t, tm, "Message written")
	_ = screen(t, tm)
	if got := f.count(&f.asks); len(got) != 1 || got[0] != "bfc-5v7x to=jana@example.com,ai ref= Ready for review?" {
		t.Errorf("asks = %q", got)
	}
}

// AC-10: the ref picker fits 80x24 and keeps the selection in view.
func TestAppDiscussionRefPicker(t *testing.T) {
	tm := openDiscussion(t, discussionTeam(), localMode)
	send(tm, "n")
	waitFor(t, tm, "the whole plan")
	for range 9 {
		send(tm, "down")
	}
	waitFor(t, tm, "▶ AC-2")
	golden(t, screen(t, tm))
}

// AC-10: the to line fits 80x24.
func TestAppDiscussionToLine(t *testing.T) {
	tm := openDiscussion(t, discussionTeam(), localMode)
	send(tm, "n")
	waitFor(t, tm, "the whole plan")
	for range 9 {
		send(tm, "down")
	}
	send(tm, "enter")
	waitFor(t, tm, "To (")
	typeText(tm, "ai")
	waitFor(t, tm, "ai▌")
	golden(t, screen(t, tm))
}

// AC-6: enter on a Message and a text write a reply to it.
func TestAppDiscussionReply(t *testing.T) {
	f := discussionTeam()
	tm := openDiscussion(t, f, localMode)
	send(tm, "down", "enter")
	waitFor(t, tm, "Reply to Ada Lovelace")
	typeText(tm, "Fine by me.")
	waitFor(t, tm, "Fine by me.▌")
	golden(t, screen(t, tm))
	if got := f.count(&f.replies); len(got) != 0 {
		t.Errorf("replies before enter = %q", got)
	}
}

// AC-6: enter sends the reply with reply_to set to the selected Message.
func TestAppDiscussionReplyIsWritten(t *testing.T) {
	f := discussionTeam()
	tm := openDiscussion(t, f, localMode)
	send(tm, "down", "enter")
	waitFor(t, tm, "Reply to Ada Lovelace")
	typeText(tm, "Fine by me.")
	send(tm, "enter")
	waitFor(t, tm, "Message written")
	_ = screen(t, tm)
	if got := f.count(&f.replies); len(got) != 1 || got[0] != "01M8CPYR6YG0RYMTJFTTYP8PA2 Fine by me." {
		t.Errorf("replies = %q", got)
	}
}

// AC-6: an answer of the addressee shows the Question answered after the
// reload.
func TestAppDiscussionReplyAnswersAfterTheReload(t *testing.T) {
	f := discussionTeam()
	f.writeFn = func() error { // runs with mu held
		d := f.details["bfc-5v7x"]
		d.Messages = append([]MessageRow(nil), d.Messages...)
		d.Messages[0].Answered, d.OpenQuestions = true, 0
		f.details["bfc-5v7x"] = d
		return nil
	}
	tm := openDiscussion(t, f, localMode)
	send(tm, "enter")
	waitFor(t, tm, "Reply to Peter")
	typeText(tm, "No.")
	send(tm, "enter")
	waitFor(t, tm, "to jana@example.com · answered")
	if out := screen(t, tm); strings.Contains(out, "open)") {
		t.Errorf("the tab still counts the answered Question:\n%s", out)
	}
}

// AC-7: esc at every step and an empty text write nothing.
func TestAppDiscussionCancelWritesNothing(t *testing.T) {
	f := discussionTeam()
	tm := openDiscussion(t, f, localMode)
	send(tm, "n")
	waitFor(t, tm, "the whole plan")
	send(tm, "esc", "n", "enter")
	waitFor(t, tm, "To (")
	send(tm, "x", "esc", "n", "enter", "enter")
	waitFor(t, tm, "Message about the whole plan")
	send(tm, "x", "esc", "n", "enter", "enter", " ", "enter")
	send(tm, "enter")
	waitFor(t, tm, "Reply to Peter")
	send(tm, "x", "esc", "enter", " ", "enter")
	send(tm, "esc") // back to the list: everything before it ran
	waitFor(t, tm, "IN-REVIEW")
	_ = screen(t, tm)
	if a, r := f.count(&f.asks), f.count(&f.replies); len(a)+len(r) != 0 {
		t.Errorf("written: asks %q, replies %q", a, r)
	}
}

// AC-7: an invalid to is refused by the adapter and shown in the status
// line.
func TestAppDiscussionShowsARefusal(t *testing.T) {
	f := discussionTeam()
	f.writeFn = func() error { return errors.New(`--to "jana" is neither an email address nor ai`) }
	tm := openDiscussion(t, f, localMode)
	before := f.syncCount()
	send(tm, "n", "enter")
	waitFor(t, tm, "To (")
	typeText(tm, "jana")
	send(tm, "enter")
	waitFor(t, tm, "Question to jana")
	typeText(tm, "Hi")
	send(tm, "enter")
	waitFor(t, tm, "neither an email address nor ai")
	if out := screen(t, tm); !strings.Contains(out, "Agreed.") {
		t.Errorf("the Discussion is gone after the refusal:\n%s", out)
	}
	if f.syncCount() != before {
		t.Error("a refused write started a sync")
	}
}

// AC-7, AC-10: on a closed plan the tab only reads: n and enter do nothing
// and are not offered.
func TestAppDiscussionOnAFinalPlanOnlyReads(t *testing.T) {
	f := discussionTeam()
	d := f.details["bfc-5v7x"]
	d.State, d.Editable, d.Actions = core.StateClosed, false, nil
	f.details["bfc-5v7x"] = d
	tm := openDiscussion(t, f, localMode)
	send(tm, "n", "enter", "tab") // the tab switch shows the keys ran
	waitFor(t, tm, "No plan checks yet.")
	send(tm, "tab", "tab", "tab", "tab")
	waitFor(t, tm, "Agreed.")
	out := screen(t, tm)
	if strings.Contains(out, "the whole plan") || strings.Contains(out, "Reply to") {
		t.Errorf("a closed plan offers writing:\n%s", out)
	}
	if strings.Contains(out, "n new") || strings.Contains(out, "enter reply") {
		t.Errorf("the help line offers writing on a closed plan:\n%s", out)
	}
}

// AC-10: the help line offers enter reply and n new only on the discussion
// tab.
func TestAppDiscussionHelpLine(t *testing.T) {
	tm := openDiscussion(t, discussionTeam(), localMode)
	waitFor(t, tm, "enter reply • n new")
	send(tm, "tab", "tab") // past the checks tab to plan.md
	waitFor(t, tm, "Affected areas")
	if out := screen(t, tm); strings.Contains(out, "n new") || strings.Contains(out, "enter reply") {
		t.Errorf("plan.md offers writing a Message:\n%s", out)
	}
}

// AC-10: with every action of a reviewer the help line still fits 80
// cells and keeps the actions, back and quit; the hints the screen shows
// anyway (↑↓, the tabs) give way.
func TestAppDiscussionHelpLineFits(t *testing.T) {
	f := discussionTeam()
	d := f.details["bfc-5v7x"]
	d.Actions = []ReviewAction{ActionApprove, ActionRequestChanges, ActionClose}
	f.details["bfc-5v7x"] = d
	tm := openDiscussion(t, f, localMode)
	waitFor(t, tm, "c close")
	lines := strings.Split(screen(t, tm), "\n")
	help := strings.TrimRight(lines[len(lines)-1], " ")
	if w := len([]rune(help)); w > 80 || strings.Contains(help, "…") {
		t.Errorf("help line is %d cells or cut: %q", w, help)
	}
	for _, want := range []string{"enter reply", "n new", "a approve", "r changes", "c close", "esc back", "q quit"} {
		if !strings.Contains(help, want) {
			t.Errorf("help line %q lacks %q", help, want)
		}
	}
}

// AC-8: a successful write starts a sync and reloads the detail.
func TestAppDiscussionWriteSyncs(t *testing.T) {
	f := discussionTeam()
	tm := openDiscussion(t, f, AppOptions{Interval: time.Hour})
	before := f.syncCount()
	_, loads := f.counts()
	send(tm, "enter")
	waitFor(t, tm, "Reply to Peter")
	typeText(tm, "Yes.")
	send(tm, "enter")
	waitFor(t, tm, "Message written")
	_ = screen(t, tm)
	if f.syncCount() <= before {
		t.Error("no sync after the write")
	}
	if _, after := f.counts(); after <= loads {
		t.Error("the detail did not reload after the write")
	}
}
