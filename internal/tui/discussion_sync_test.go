package tui

import (
	"strings"
	"testing"
)

// AC-9: Messages that a reload brings show a notice, and the tab name
// follows the new open count.
func TestAppDiscussionNoticesNewMessages(t *testing.T) {
	f := discussionTeam()
	tm := openDiscussion(t, f, watching(f, true))
	f.outside(func() {
		d := f.details["bfc-5v7x"]
		d.Messages = append(append([]MessageRow(nil), d.Messages...),
			MessageRow{ID: "01M8CPYR6YG0RYMTJFTTYP8PD1", By: "Peter", At: msgAt(22, 0), To: []string{"jana@example.com"}, Question: true, Body: "And refunds?"},
			MessageRow{ID: "01M8CPYR6YG0RYMTJFTTYP8PD2", Depth: 1, By: "Ada Lovelace", At: msgAt(22, 1), Body: "Out of scope."})
		d.OpenQuestions = 2
		f.details["bfc-5v7x"] = d
	})
	waitFor(t, tm, "2 new Messages in the discussion")
	golden(t, screen(t, tm))
}

// AC-9: a Message written here is no news to its writer.
func TestAppDiscussionOwnMessageIsNoNotice(t *testing.T) {
	f := discussionTeam()
	f.writeFn = func() error { // runs with mu held
		d := f.details["bfc-5v7x"]
		d.Messages = append(append([]MessageRow(nil), d.Messages...), MessageRow{ID: "01M8CPYR6YG0RYMTJFTTYP8PE1", Depth: 1, By: "Ada Lovelace", At: msgAt(22, 0), Body: "Mine."})
		f.details["bfc-5v7x"] = d
		return nil
	}
	tm := openDiscussion(t, f, localMode)
	send(tm, "enter")
	waitFor(t, tm, "Reply to Peter")
	typeText(tm, "Mine.")
	send(tm, "enter")
	waitFor(t, tm, "    Mine.")
	if out := screen(t, tm); strings.Contains(out, "new Message") {
		t.Errorf("the own Message is announced as new:\n%s", out)
	}
}
