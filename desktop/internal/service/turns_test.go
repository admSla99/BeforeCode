package service

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/admSla99/BeforeCode/desktop/internal/bfccli"
)

// recorder collects the turn events of a service.
type recorder struct {
	mu     sync.Mutex
	events []TurnEvent
}

func record(s *Service) *recorder {
	r := &recorder{}
	SetTurnEmitter(s, func(e TurnEvent) { r.mu.Lock(); r.events = append(r.events, e); r.mu.Unlock() })
	return r
}

// wait waits for an event of this kind and returns all events so far.
func (r *recorder) wait(t *testing.T, kind string) []TurnEvent {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		r.mu.Lock()
		evs := append([]TurnEvent(nil), r.events...)
		r.mu.Unlock()
		for _, e := range evs {
			if e.Kind == kind {
				return evs
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no %s event: %+v", kind, r.events)
	return nil
}

func kinds(evs []TurnEvent) string {
	var k []string
	for _, e := range evs {
		k = append(k, e.Kind)
	}
	return strings.Join(k, " ")
}

const question = `{"id":"01Q","author":{"name":"Ada","email":"ada@example.com"},"at":"2026-12-09T10:00:00Z","to":["ai"],"ref":"plan.md#approach","options":[],"recommended":null,"body":"Why?"}`
const reply = `{"id":"01R","author":{"name":"Ada","email":"ada@example.com"},"at":"2026-12-09T10:01:00Z","agent":"claude-code","reply_to":"01Q","options":[],"recommended":null,"body":"Because."}`

func turnRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	writeFile(t, repo, "ask.json", question)
	writeFile(t, repo, "reply.json", question)
	writeFile(t, repo, "answer.json", reply)
	writeFile(t, repo, "sync.json", "pull     up to date with origin\n")
	return repo
}

// AC-1, AC-3: Ask Claude writes a Question to ai with the ref, then runs
// bfc answer: its lines stream, then the reply comes, then a sync.
func TestAskClaudeStreamsAndAnswers(t *testing.T) {
	t.Parallel()
	repo := turnRepo(t)
	writeFile(t, repo, "answer.stream", "Reading the plan.\nWriting the reply.\n")
	s := newService(t, &bfccli.Runner{Path: fakeBfc}, "")
	rec, syncs := record(s), countSyncs(s)
	q, err := s.AskClaude(repo, "bfc-1aaa", "plan.md#approach", "Why?")
	if err != nil || q.ID != "01Q" {
		t.Fatalf("ask: %+v, %v", q, err)
	}
	evs := rec.wait(t, "answered")
	syncs.wait(t, 1) // the sync after the answer
	if got := kinds(evs); got != "started text text answered" {
		t.Errorf("events %q", got)
	}
	last := evs[len(evs)-1]
	if evs[1].Text != "Reading the plan." || last.Reply == nil || last.Reply.ID != "01R" || last.Question != "01Q" || last.Plan != "bfc-1aaa" {
		t.Errorf("events %+v", evs)
	}
	want := []string{"ask|bfc-1aaa|--to|ai|--ref|plan.md#approach|-m|Why?|--json", "answer|01Q|--json"}
	if got := calls(t, repo); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("calls %q", got)
	}
	if s.Answering("bfc-1aaa") != "" {
		t.Error("the turn still runs")
	}
}

// AC-4, AC-8: one turn per plan; Stop ends it and nothing is reported as
// answered.
func TestOneTurnPerPlanAndStop(t *testing.T) {
	t.Parallel()
	repo := turnRepo(t)
	writeFile(t, repo, "answer.hang", "")
	s := newService(t, &bfccli.Runner{Path: fakeBfc}, "")
	rec := record(s)
	if err := s.Answer(repo, "bfc-1aaa", "01Q"); err != nil {
		t.Fatal(err)
	}
	if s.Answering("bfc-1aaa") != "01Q" {
		t.Error("no running turn")
	}
	if err := s.Answer(repo, "bfc-1aaa", "01X"); err != ErrTurnRunning {
		t.Errorf("second turn: %v", err)
	}
	if _, err := s.AskClaude(repo, "bfc-1aaa", "", "Another?"); err != ErrTurnRunning {
		t.Errorf("ask while running: %v", err)
	}
	if err := s.Answer(repo, "bfc-2bbb", "01Y"); err != nil {
		t.Errorf("a turn on another plan: %v", err)
	}
	s.StopAnswer("bfc-1aaa")
	evs := rec.wait(t, "stopped")
	for _, e := range evs {
		if e.Kind == "answered" && e.Plan == "bfc-1aaa" {
			t.Errorf("a stopped turn answered: %+v", e)
		}
	}
	s.StopAll()
	if s.Answering("bfc-1aaa") != "" || s.Answering("bfc-2bbb") != "" {
		t.Error("turns still run after StopAll")
	}
	_ = os.Remove(filepath.Join(repo, "answer.hang"))
}

// AC-5, AC-6: a failed turn carries bfc's error and can be retried on the
// same Question; a missing claude is named as such.
func TestFailedTurnAndRetry(t *testing.T) {
	t.Parallel()
	repo := turnRepo(t)
	writeFile(t, repo, "answer.stream", "Error: the Claude Code turn failed: rate limited\n")
	writeFile(t, repo, "answer.err", "")
	s := newService(t, &bfccli.Runner{Path: fakeBfc}, "")
	rec, syncs := record(s), countSyncs(s)
	if err := s.Answer(repo, "bfc-1aaa", "01Q"); err != nil {
		t.Fatal(err)
	}
	evs := rec.wait(t, "failed")
	f := evs[len(evs)-1]
	if f.Error != "the Claude Code turn failed: rate limited" || f.MissingClaude {
		t.Errorf("failed: %+v", f)
	}
	if strings.Contains(kinds(evs), "text") {
		t.Errorf("the error line streamed as text: %+v", evs)
	}

	// Retry: the same Question again, now answered.
	_ = os.Remove(filepath.Join(repo, "answer.err"))
	_ = os.Remove(filepath.Join(repo, "answer.stream"))
	if err := s.Answer(repo, "bfc-1aaa", "01Q"); err != nil {
		t.Fatal(err)
	}
	rec.wait(t, "answered")
	syncs.wait(t, 1) // the sync after the answer
	if got := calls(t, repo); strings.Join(got, " ") != "answer|01Q|--json answer|01Q|--json" {
		t.Errorf("calls %q", got)
	}

	writeFile(t, repo, "answer.stream", "Error: cannot start Claude Code: \"claude\" is not installed or not on PATH (the claude.command of .beforecode/config.yaml names it): exec: not found\n")
	writeFile(t, repo, "answer.err", "")
	rec2 := record(s)
	if err := s.Answer(repo, "bfc-1aaa", "01Q"); err != nil {
		t.Fatal(err)
	}
	evs = rec2.wait(t, "failed")
	if f := evs[len(evs)-1]; !f.MissingClaude || f.InstallURL == "" {
		t.Errorf("missing claude: %+v", f)
	}
}

// AC-7: Ask Claude again replies to the AI's Message with a Question to ai.
func TestAskClaudeAgain(t *testing.T) {
	t.Parallel()
	repo := turnRepo(t)
	s := newService(t, &bfccli.Runner{Path: fakeBfc}, "")
	rec, syncs := record(s), countSyncs(s)
	if _, err := s.AskClaudeAgain(repo, "bfc-1aaa", "01R", "And refunds?"); err != nil {
		t.Fatal(err)
	}
	rec.wait(t, "answered")
	syncs.wait(t, 1) // the sync after the answer
	want := "reply|01R|--to|ai|-m|And refunds?|--json answer|01Q|--json"
	if got := strings.Join(calls(t, repo), " "); got != want {
		t.Errorf("calls %q", got)
	}
}
