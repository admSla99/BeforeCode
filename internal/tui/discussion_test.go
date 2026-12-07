package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// msgAt is a time of a Message in the fake Discussion.
func msgAt(hour, minute int) time.Time { return time.Date(2026, 11, 26, hour, minute, 0, 0, time.UTC) }

// discussionMessages are two Threads: an open Question to a person with a
// reply that does not answer it, and an answered Question to ai on a
// heading plan.md no longer has.
func discussionMessages() []MessageRow {
	return []MessageRow{
		{ID: "01M8CPYR6YG0RYMTJFTTYP8PA1", By: "Peter", At: msgAt(20, 57), To: []string{"jana@example.com"}, Ref: "plan.md#AC-2",
			Question: true, Body: "Does AC-2 count the email of a retried payment?"},
		{ID: "01M8CPYR6YG0RYMTJFTTYP8PA2", Depth: 1, By: "Ada Lovelace", At: msgAt(21, 3), Body: "I think it should not."},
		{ID: "01M8CPYR6YG0RYMTJFTTYP8PA3", Depth: 2, By: "Peter", At: msgAt(21, 5), Body: "Agreed."},
		{ID: "01M8CPYR6YG0RYMTJFTTYP8PB1", By: "Jana Nováková", At: msgAt(21, 10), To: []string{"ai"}, Ref: "plan.md#rollout", Stale: true,
			Question: true, Answered: true, Body: "Which regions switch first?"},
		{ID: "01M8CPYR6YG0RYMTJFTTYP8PB2", Depth: 1, By: "Jana Nováková (through claude-code)", AI: true, At: msgAt(21, 12),
			Body: "Germany and Austria, then the rest of the EU once the error rate stays below 1% for a week."},
	}
}

// discussionTeam is the team whose bfc-5v7x has the Discussion above.
func discussionTeam() *fakeTeam {
	f := newFakeTeam()
	d := f.details["bfc-5v7x"]
	d.Messages, d.OpenQuestions = discussionMessages(), 1
	f.details["bfc-5v7x"] = d
	return f
}

// AC-2, AC-3: the fourth tab counts the open Questions and lists the
// Threads, replies indented, with author, time, to, open or answered, ref
// and stale.
func TestAppDiscussionTab(t *testing.T) {
	tm := startAppWith(t, discussionTeam(), AppOptions{Interval: time.Hour, Local: true})
	send(tm, "tab", "tab", "tab")
	waitFor(t, tm, "Agreed.")
	golden(t, screen(t, tm))
}

// AC-2: without open Questions the tab is named discussion.
func TestAppDiscussionTabNameWithoutOpenQuestions(t *testing.T) {
	f := discussionTeam()
	d := f.details["bfc-5v7x"]
	d.OpenQuestions = 0
	f.details["bfc-5v7x"] = d
	tm := startAppWith(t, f, AppOptions{Interval: time.Hour, Local: true})
	waitFor(t, tm, "discussion")
	if out := screen(t, tm); strings.Contains(out, "open)") {
		t.Errorf("the tab counts open Questions that are not there:\n%s", out)
	}
}

// AC-2: Tab goes from tasks to discussion and back to plan.md.
func TestAppDiscussionTabIsAfterTasks(t *testing.T) {
	tm := startAppWith(t, discussionTeam(), AppOptions{Interval: time.Hour, Local: true})
	send(tm, "tab", "tab")
	waitFor(t, tm, "No Tasks")
	send(tm, "tab")
	waitFor(t, tm, "Agreed.")
	send(tm, "tab") // the checks tab comes after discussion (bfc-1jnh AC-7)
	waitFor(t, tm, "No plan checks yet.")
	send(tm, "tab")
	waitFor(t, tm, "Affected areas")
}

// AC-3: ↓ moves the selection to the next Message.
func TestAppDiscussionSelection(t *testing.T) {
	tm := startAppWith(t, discussionTeam(), AppOptions{Interval: time.Hour, Local: true})
	send(tm, "tab", "tab", "tab")
	waitFor(t, tm, "Agreed.")
	send(tm, "down", "down", "down", "down", "down", "up")
	waitFor(t, tm, "▶ Jana Nováková · 11-26 21:10")
	out := screen(t, tm)
	if strings.Count(out, "▶") != 1 {
		t.Errorf("not exactly one selected Message:\n%s", out)
	}
}

// AC-3: with more Messages than lines, the selection stays in view.
func TestAppDiscussionScrollsToTheSelection(t *testing.T) {
	f := discussionTeam()
	d := f.details["bfc-5v7x"]
	for i := range 30 {
		d.Messages = append(d.Messages, MessageRow{ID: fmt.Sprintf("01M8CPYR6YG0RYMTJFTTYP8PC%d", i), By: "Peter", At: msgAt(22, i), Body: fmt.Sprintf("Note %d.", i)})
	}
	f.details["bfc-5v7x"] = d
	tm := startAppWith(t, f, AppOptions{Interval: time.Hour, Local: true})
	send(tm, "tab", "tab", "tab")
	waitFor(t, tm, "Agreed.")
	for range len(d.Messages) - 1 {
		send(tm, "down")
	}
	waitFor(t, tm, "Note 29.")
	if out := screen(t, tm); !strings.Contains(out, "▶ Peter · 11-26 22:29") {
		t.Errorf("the selected Message is not on the screen:\n%s", out)
	}
}

// AC-4: a plan without Messages says how to start the Discussion.
func TestAppDiscussionEmpty(t *testing.T) {
	tm := startAppWith(t, newFakeTeam(), AppOptions{Interval: time.Hour, Local: true})
	send(tm, "tab", "tab", "tab")
	waitFor(t, tm, "No Discussion yet")
	if out := screen(t, tm); !strings.Contains(out, "n to start one") {
		t.Errorf("no hint how to start the Discussion:\n%s", out)
	}
}

// bfc-jzrd AC-3: a skipped Question is marked skipped by its author.
func TestAppDiscussionMarksSkippedQuestions(t *testing.T) {
	f := discussionTeam()
	d := f.details["bfc-5v7x"]
	d.Messages[3].SkippedBy = "Jana Nováková"
	f.details["bfc-5v7x"] = d
	tm := startAppWith(t, f, AppOptions{Interval: time.Hour, Local: true})
	send(tm, "tab", "tab", "tab")
	waitFor(t, tm, "skipped by Jana Nováková")
}
