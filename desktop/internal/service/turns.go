package service

import (
	"context"
	"errors"
	"strings"
	"sync"

	"github.com/admSla99/BeforeCode/desktop/internal/bfccli"
)

// ClaudeInstallURL is where to get Claude Code when it is missing.
const ClaudeInstallURL = "https://docs.anthropic.com/en/docs/claude-code/overview"

// TurnEvent reports a Claude turn on a Question to the window: Kind is
// "started", "text" (a line the agent wrote, in Text), "answered" (Reply
// is the reply Message), "stopped", or "failed" (Error is bfc's error;
// MissingClaude is set when the claude command is not installed).
type TurnEvent struct {
	Plan          string   `json:"plan"`
	Question      string   `json:"question"`
	Kind          string   `json:"kind"`
	Text          string   `json:"text"`
	Error         string   `json:"error"`
	MissingClaude bool     `json:"missingClaude"`
	InstallURL    string   `json:"installURL"`
	Reply         *Message `json:"reply"`
}

// turns runs at most one bfc answer per plan.
type turns struct {
	mu      sync.Mutex
	running map[string]*turn // by plan
	emit    func(TurnEvent)
}

type turn struct {
	question string
	cancel   context.CancelFunc
	done     chan struct{}
}

// ErrTurnRunning is returned when Claude is already answering on a plan.
var ErrTurnRunning = errors.New("another Question on this plan is being answered by Claude; wait for it or stop it")

func (t *turns) send(e TurnEvent) {
	t.mu.Lock()
	emit := t.emit
	t.mu.Unlock()
	if emit != nil {
		emit(e)
	}
}

// AskClaude writes a Question to ai on the plan, about ref ("" for the
// whole plan), and starts a turn that answers it.
func (s *Service) AskClaude(dir, plan, ref, body string) (Message, error) {
	if s.Answering(plan) != "" {
		return Message{}, ErrTurnRunning
	}
	args := []string{"ask", plan, "--to", "ai"}
	if ref != "" {
		args = append(args, "--ref", ref)
	}
	q, err := bfccli.JSON[Message](context.Background(), s.bfc, dir, append(args, "-m", body, "--json")...)
	if err != nil {
		return Message{}, err
	}
	return q, s.Answer(dir, plan, q.ID)
}

// AskClaudeAgain replies to a Message of the AI with a new Question to ai
// in its Thread and starts a turn that answers it.
func (s *Service) AskClaudeAgain(dir, plan, messageID, body string) (Message, error) {
	if s.Answering(plan) != "" {
		return Message{}, ErrTurnRunning
	}
	q, err := bfccli.JSON[Message](context.Background(), s.bfc, dir, "reply", messageID, "--to", "ai", "-m", body, "--json")
	if err != nil {
		return Message{}, err
	}
	return q, s.Answer(dir, plan, q.ID)
}

// Answering is the Question Claude is answering on the plan, or "".
func (s *Service) Answering(plan string) string {
	s.turns.mu.Lock()
	defer s.turns.mu.Unlock()
	if t := s.turns.running[plan]; t != nil {
		return t.question
	}
	return ""
}

// Answer starts bfc answer on an open Question to ai of the plan, in the
// background: it reports the agent's lines, then the reply or the error,
// and syncs after a reply. One turn runs per plan.
func (s *Service) Answer(dir, plan, question string) error {
	s.turns.mu.Lock()
	if s.turns.running == nil {
		s.turns.running = map[string]*turn{}
	}
	if s.turns.running[plan] != nil {
		s.turns.mu.Unlock()
		return ErrTurnRunning
	}
	ctx, cancel := context.WithCancel(context.Background())
	t := &turn{question: question, cancel: cancel, done: make(chan struct{})}
	s.turns.running[plan] = t
	s.turns.mu.Unlock()

	ev := func(kind string) TurnEvent { return TurnEvent{Plan: plan, Question: question, Kind: kind} }
	s.turns.send(ev("started"))
	go func() {
		defer close(t.done)
		defer cancel()
		out, err := s.bfc.Stream(ctx, dir, func(line string) {
			if strings.HasPrefix(line, "Error:") {
				return
			}
			e := ev("text")
			e.Text = line
			s.turns.send(e)
		}, "answer", question, "--json")
		s.turns.mu.Lock()
		delete(s.turns.running, plan)
		s.turns.mu.Unlock()
		switch {
		case ctx.Err() != nil:
			s.turns.send(ev("stopped"))
		case err != nil:
			e := ev("failed")
			e.Error = err.Error()
			e.MissingClaude = errors.Is(err, bfccli.ErrNotFound) || strings.Contains(e.Error, "not installed")
			if e.MissingClaude {
				e.InstallURL = ClaudeInstallURL
			}
			s.turns.send(e)
		default:
			e := ev("answered")
			var reply Message
			if jerr := jsonUnmarshal(out, &reply); jerr != nil {
				e.Kind, e.Error = "failed", "bfc answer printed no reply: "+jerr.Error()
			} else {
				e.Reply = &reply
			}
			s.turns.send(e)
			s.SyncNow(dir)
		}
	}()
	return nil
}

// StopAnswer stops the turn on the plan, if one runs, and waits for it to
// end; bfc answer writes nothing then.
func (s *Service) StopAnswer(plan string) {
	s.turns.mu.Lock()
	t := s.turns.running[plan]
	s.turns.mu.Unlock()
	if t != nil {
		t.cancel()
		<-t.done
	}
}

// StopAll stops every running turn, the First mate's included, for closing
// the window.
func (s *Service) StopAll() {
	s.stopFirstmate()
	s.turns.mu.Lock()
	var plans []string
	for p := range s.turns.running {
		plans = append(plans, p)
	}
	s.turns.mu.Unlock()
	for _, p := range plans {
		s.StopAnswer(p)
	}
}
