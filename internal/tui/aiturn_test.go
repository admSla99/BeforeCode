package tui

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/charmbracelet/x/exp/teatest/v2"
)

// fakeThread is the test adapter of ThreadTurns: each turn relays what the
// test emits until the test ends it or the turn is stopped.
type fakeThread struct {
	mu        sync.Mutex
	turns     []string // the Questions of the turns started
	ch        chan ThreadEvent
	cancelled int
}

func (f *fakeThread) Turn(ctx context.Context, question string) (<-chan ThreadEvent, error) {
	in, out := make(chan ThreadEvent), make(chan ThreadEvent)
	f.mu.Lock()
	f.turns, f.ch = append(f.turns, question), in
	f.mu.Unlock()
	go func() {
		defer close(out)
		for {
			select {
			case e, ok := <-in:
				if !ok {
					return
				}
				select {
				case out <- e:
				case <-ctx.Done():
					f.stopped()
					return
				}
			case <-ctx.Done():
				f.stopped()
				return
			}
		}
	}()
	return out, nil
}

func (f *fakeThread) stopped() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cancelled++
}

// started waits until n turns have started and returns their Questions.
func (f *fakeThread) started(t *testing.T, n int) []string {
	t.Helper()
	deadline := time.Now().Add(waitLimit)
	for {
		f.mu.Lock()
		turns := slices.Clone(f.turns)
		f.mu.Unlock()
		if len(turns) >= n {
			return turns
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d turns started, want %d", len(turns), n)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// emit sends events on the latest turn.
func (f *fakeThread) emit(evs ...ThreadEvent) {
	f.mu.Lock()
	ch := f.ch
	f.mu.Unlock()
	for _, e := range evs {
		ch <- e
	}
}

// end ends the latest turn.
func (f *fakeThread) end() {
	f.mu.Lock()
	defer f.mu.Unlock()
	close(f.ch)
}

func (f *fakeThread) cancels() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.cancelled
}

// asked is the ULID the fake Plans gives the first Message written.
const asked = "01M8CPYR6YG0RYMTJFTTYP8W01"

// askAI opens the Discussion with the fake AI and sends a Question to ai
// about the whole plan; the fake Plans shows it after the reload. It
// returns when the turn runs.
func askAI(t *testing.T, f *fakeTeam, th *fakeThread, opts AppOptions) *teatest.TestModel {
	t.Helper()
	f.writeFn = func() error { // runs with mu held
		d := f.details["bfc-5v7x"]
		d.Messages = append(append([]MessageRow(nil), d.Messages...), MessageRow{
			ID: asked, By: "Ada Lovelace", At: msgAt(22, 0), To: []string{"ai"}, Question: true, Body: "Does AC-2 cover refunds?",
		})
		d.OpenQuestions++
		f.details["bfc-5v7x"] = d
		return nil
	}
	opts.Thread = th
	tm := openDiscussion(t, f, opts)
	send(tm, "n", "enter")
	waitFor(t, tm, "To (")
	typeText(tm, "ai")
	send(tm, "enter")
	waitFor(t, tm, "Question to ai")
	typeText(tm, "Does AC-2 cover refunds?")
	send(tm, "enter")
	waitFor(t, tm, "The AI is answering")
	if got := th.started(t, 1); !slices.Equal(got, []string{asked}) {
		t.Fatalf("turns = %q", got)
	}
	return tm
}

// bfc-mraj AC-5, AC-10: a Question to ai sent from the Discussion starts a
// turn for it; the turn's text shows under its Thread while it runs.
func TestAppAITurnStartsAfterAQuestionToAI(t *testing.T) {
	f, th := discussionTeam(), &fakeThread{}
	tm := askAI(t, f, th, localMode)
	th.emit(ThreadEvent{Tool: "bfc prime thread " + asked}, ThreadEvent{Text: "AC-2 counts emails; refunds are out of scope, so"})
	waitFor(t, tm, "refunds are out of scope")
	golden(t, screen(t, tm))
}

// bfc-mraj AC-6: esc stops a running turn, stays on the plan and writes
// nothing.
func TestAppAITurnEscStopsIt(t *testing.T) {
	f, th := discussionTeam(), &fakeThread{}
	tm := askAI(t, f, th, localMode)
	send(tm, "esc")
	waitFor(t, tm, "The AI was stopped; nothing was written.")
	out := screen(t, tm)
	if !strings.Contains(out, "Agreed.") || strings.Contains(out, "AI · answering") {
		t.Errorf("after esc:\n%s", out)
	}
	if th.cancels() != 1 {
		t.Errorf("the turn was not stopped: %d", th.cancels())
	}
	if a, r := f.count(&f.asks), f.count(&f.replies); len(a) != 1 || len(r) != 0 {
		t.Errorf("written: asks %q, replies %q", a, r)
	}
}

// bfc-mraj AC-6, AC-10: a failed turn shows its first error line, and
// enter starts it again.
func TestAppAITurnFailsAndEnterRetries(t *testing.T) {
	f, th := discussionTeam(), &fakeThread{}
	tm := askAI(t, f, th, localMode)
	th.emit(ThreadEvent{Err: errors.New("claude: rate limited\nretry in 30s")})
	th.end()
	waitFor(t, tm, "The AI failed: claude: rate limited")
	waitFor(t, tm, "enter ask ai again")
	send(tm, "enter")
	if got := th.started(t, 2); !slices.Equal(got, []string{asked, asked}) {
		t.Errorf("turns = %q", got)
	}
	waitFor(t, tm, "The AI is answering")
	_ = screen(t, tm)
}

// bfc-mraj AC-10: the failed turn on the screen.
func TestAppAITurnFailed(t *testing.T) {
	f, th := discussionTeam(), &fakeThread{}
	tm := askAI(t, f, th, localMode)
	th.emit(ThreadEvent{Text: "Let me read the plan."}, ThreadEvent{Err: errors.New("claude: rate limited\nretry in 30s")})
	th.end()
	waitFor(t, tm, "The AI failed: claude: rate limited")
	golden(t, screen(t, tm))
}

// bfc-mraj AC-6: a turn that ends without a reply says so; enter asks
// again, esc dismisses it.
func TestAppAITurnWithoutAReply(t *testing.T) {
	f, th := discussionTeam(), &fakeThread{}
	tm := askAI(t, f, th, localMode)
	th.emit(ThreadEvent{Text: "I think so."})
	th.end()
	waitFor(t, tm, "The AI ended without a reply.")
	send(tm, "enter")
	th.started(t, 2)
	waitFor(t, tm, "The AI is answering")
	th.end()
	waitFor(t, tm, "The AI ended without a reply.")
	send(tm, "esc")
	waitFor(t, tm, "esc back")
	if out := screen(t, tm); strings.Contains(out, "without a reply") || !strings.Contains(out, "Agreed.") {
		t.Errorf("after esc:\n%s", out)
	}
}

// answerWithAI makes the fake Plans hold the AI's reply to the Question,
// as the agent's bfc reply writes it.
func answerWithAI(f *fakeTeam) {
	f.outside(func() {
		d := f.details["bfc-5v7x"]
		msgs := append([]MessageRow(nil), d.Messages...)
		for i := range msgs {
			if msgs[i].ID == asked {
				msgs[i].Answered = true
			}
		}
		d.Messages = append(msgs, MessageRow{
			ID: "01M8CPYR6YG0RYMTJFTTYP8W02", Depth: 1, By: "Ada Lovelace (through claude-code)", AI: true, At: msgAt(22, 1),
			Body: "No: refunds are out of scope (plan.md, Out of scope), so AC-2 does not count them.",
		})
		d.OpenQuestions--
		f.details["bfc-5v7x"] = d
	})
}

// bfc-mraj AC-7, AC-10: after a turn whose agent replied, the reply shows
// under the Question as the AI's and the Question is answered.
func TestAppAITurnAnswered(t *testing.T) {
	f, th := discussionTeam(), &fakeThread{}
	tm := askAI(t, f, th, localMode)
	th.emit(ThreadEvent{Text: "Replying."})
	answerWithAI(f)
	th.emit(ThreadEvent{Answered: true})
	th.end()
	waitFor(t, tm, "The AI answered.")
	waitFor(t, tm, "(plan.md, Out of scope)")
	golden(t, screen(t, tm))
}

// bfc-mraj AC-7: the app syncs after the AI answered.
func TestAppAITurnAnsweredSyncs(t *testing.T) {
	f, th := discussionTeam(), &fakeThread{}
	tm := askAI(t, f, th, AppOptions{Interval: time.Hour})
	before := f.syncCount()
	answerWithAI(f)
	th.emit(ThreadEvent{Answered: true})
	th.end()
	waitFor(t, tm, "The AI answered.")
	deadline := time.Now().Add(waitLimit)
	for f.syncCount() <= before && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	_ = screen(t, tm)
	if f.syncCount() <= before {
		t.Error("no sync after the AI answered")
	}
}

// openQuestionToAI is a Discussion with an open Question to ai from
// another clone, after the two Threads of discussionTeam.
func openQuestionToAI() *fakeTeam {
	f := discussionTeam()
	d := f.details["bfc-5v7x"]
	d.Messages = append(d.Messages, MessageRow{
		ID: "01M8CPYR6YG0RYMTJFTTYP8PC1", By: "Peter", At: msgAt(21, 30), To: []string{"ai"}, Question: true, Body: "Is T-2 needed?",
	})
	d.OpenQuestions++
	f.details["bfc-5v7x"] = d
	return f
}

// bfc-mraj AC-8: on a selected open Question to ai the help offers A,
// which starts a turn for it; on other Messages it is not offered.
func TestAppAskAIKeyOnAnOpenQuestionToAI(t *testing.T) {
	f, th := openQuestionToAI(), &fakeThread{}
	tm := openDiscussion(t, f, AppOptions{Interval: time.Hour, Local: true, Thread: th})
	waitFor(t, tm, "enter reply")
	typeText(tm, "A") // on Peter's Question to jana: nothing
	send(tm, "down", "down", "down", "down")
	waitFor(t, tm, "▶   Jana Nováková (through claude-code)")
	typeText(tm, "A") // on the AI's answer: nothing
	send(tm, "down")
	waitFor(t, tm, "A ask ai")
	typeText(tm, "A")
	waitFor(t, tm, "The AI is answering")
	if got := th.started(t, 1); !slices.Equal(got, []string{"01M8CPYR6YG0RYMTJFTTYP8PC1"}) {
		t.Errorf("turns = %q", got)
	}
	if out := screen(t, tm); strings.Contains(out, "A ask ai") {
		t.Errorf("A is offered while a turn runs:\n%s", out)
	}
}

// bfc-mraj AC-9: a reply to a Message the AI wrote is a Question to ai and
// starts a turn for it.
func TestAppReplyToTheAIAsksItAgain(t *testing.T) {
	f, th := discussionTeam(), &fakeThread{}
	tm := openDiscussion(t, f, AppOptions{Interval: time.Hour, Local: true, Thread: th})
	send(tm, "down", "down", "down", "down", "enter")
	waitFor(t, tm, "Question to ai: ")
	typeText(tm, "And Switzerland?")
	send(tm, "enter")
	waitFor(t, tm, "The AI is answering")
	if got := f.count(&f.replies); len(got) != 1 || got[0] != "01M8CPYR6YG0RYMTJFTTYP8PB2 to=ai And Switzerland?" {
		t.Errorf("replies = %q", got)
	}
	if got := th.started(t, 1); !slices.Equal(got, []string{asked}) {
		t.Errorf("turns = %q", got)
	}
	_ = screen(t, tm)
}
