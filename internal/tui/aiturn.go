package tui

import (
	"context"
	"slices"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/admSla99/BeforeCode/internal/core"
)

// aiTurn is the turn of the agent that answers a Question to ai in the
// Discussion. The detail screen owns it: one at a time, and leaving the
// detail stops it. The zero value is no turn.
type aiTurn struct {
	question string // the ULID of the Question; "" when there is no turn
	seq      int    // tells the events of this turn from a stopped one's
	running  bool
	text     string // the agent's text so far
	tool     string // the command the agent runs now
	answered bool
	err      error // the turn failed
	cancel   context.CancelFunc
}

// over reports whether the turn ended without an answer: it failed or the
// agent wrote no reply. Enter asks again.
func (t aiTurn) over() bool { return t.question != "" && !t.running }

// aiTurnStartedMsg is the result of ThreadTurns.Turn.
type aiTurnStartedMsg struct {
	seq int
	ch  <-chan ThreadEvent
	err error
}

// aiTurnEventMsg is one event of a turn; ok is false when it has ended.
type aiTurnEventMsg struct {
	seq int
	ch  <-chan ThreadEvent
	ev  ThreadEvent
	ok  bool
}

// AITurnEndedMsg reports the end of a turn of the agent in the
// Discussion. The agent wrote its reply in this clone when Answered is set,
// after which the app syncs; the detail reloads either way.
type AITurnEndedMsg struct{ Answered bool }

// asksAI reports whether a Message to these addressees asks the AI.
func asksAI(to []string) bool {
	return slices.ContainsFunc(to, func(a string) bool { return strings.EqualFold(strings.TrimSpace(a), core.AI) })
}

// startTurn starts a turn for the Question with this ULID, unless the AI
// is not available or a turn runs.
func (m *PlanDetailScreen) startTurn(question string) tea.Cmd {
	if m.thread == nil || m.turn.running || question == "" {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	seq := m.turn.seq + 1
	m.turn = aiTurn{question: question, seq: seq, running: true, cancel: cancel}
	m.status, m.failed = "", false
	th := m.thread
	return func() tea.Msg {
		ch, err := th.Turn(ctx, question)
		return aiTurnStartedMsg{seq, ch, err}
	}
}

// readTurn waits for the next event of a turn.
func readTurn(seq int, ch <-chan ThreadEvent) tea.Cmd {
	return func() tea.Msg {
		ev, ok := <-ch
		return aiTurnEventMsg{seq, ch, ev, ok}
	}
}

// stopTurn stops a running turn and forgets the turn.
func (m *PlanDetailScreen) stopTurn() {
	if m.turn.cancel != nil {
		m.turn.cancel()
	}
	m.turn = aiTurn{seq: m.turn.seq}
}

// updateTurn handles the messages of a turn; ok is false for others.
func (m PlanDetailScreen) updateTurn(msg tea.Msg) (_ PlanDetailScreen, _ tea.Cmd, ok bool) {
	switch msg := msg.(type) {
	case aiTurnStartedMsg:
		if msg.seq != m.turn.seq || !m.turn.running {
			return m, nil, true
		}
		if msg.err != nil {
			m.turn.running, m.turn.err = false, msg.err
			m.turn.cancel()
			m.refresh()
			return m, nil, true
		}
		return m, readTurn(msg.seq, msg.ch), true
	case aiTurnEventMsg:
		if msg.seq != m.turn.seq || !m.turn.running {
			return m, nil, true
		}
		if !msg.ok {
			m.turn.running = false
			m.turn.cancel()
			answered := m.turn.answered
			if answered {
				m.status, m.failed = "The AI answered.", false
				m.turn = aiTurn{seq: m.turn.seq}
			}
			m.rendered = ""
			m.refresh()
			return m, func() tea.Msg { return AITurnEndedMsg{Answered: answered} }, true
		}
		switch ev := msg.ev; {
		case ev.Err != nil:
			m.turn.err = ev.Err
		case ev.Answered:
			m.turn.answered = true
		case ev.Tool != "":
			m.turn.tool = ev.Tool
		default:
			m.turn.text += ev.Text
		}
		m.rendered = ""
		m.refresh()
		return m, readTurn(msg.seq, msg.ch), true
	case AITurnEndedMsg:
		// The AI's reply was written in this clone: no news to its reader.
		m.wrote = msg.Answered
		return m, m.load, true
	}
	return m, nil, false
}

// pressTurn handles the keys of a turn: esc stops a running one, and after
// one ended without an answer enter asks again and esc dismisses it. ok is
// false for a key the rest of the screen handles.
func (m PlanDetailScreen) pressTurn(msg tea.KeyPressMsg) (_ tea.Model, _ tea.Cmd, ok bool) {
	switch {
	case m.turn.running && key.Matches(msg, m.keys.StopTurn):
		m.stopTurn()
		m.status, m.failed = "The AI was stopped; nothing was written.", false
	case m.turn.over() && key.Matches(msg, m.keys.AskAgain):
		cmd := m.startTurn(m.turn.question)
		m.rendered = ""
		m.refresh()
		return m, cmd, true
	case m.turn.over() && key.Matches(msg, m.keys.Dismiss):
		m.stopTurn()
	default:
		return m, nil, false
	}
	m.rendered = ""
	m.refresh()
	return m, nil, true
}

// canAskAI reports whether the key that starts a turn is offered: the
// selected Message is an open Question to ai and no turn runs.
func (m PlanDetailScreen) canAskAI() bool {
	if m.thread == nil || m.turn.running || m.doc != DocDiscussion || !m.writable() || len(m.detail.Messages) == 0 {
		return false
	}
	r := m.detail.Messages[min(m.msgAt, len(m.detail.Messages)-1)]
	return r.Question && !r.Answered && r.SkippedBy == "" && asksAI(r.To)
}

// turnLines are the lines of the turn above the status bar.
func (m PlanDetailScreen) turnLines() []string {
	t := m.turn
	switch {
	case t.running && t.tool != "":
		return []string{styleDim.Render("The AI is answering · runs " + t.tool)}
	case t.running:
		return []string{styleDim.Render("The AI is answering…")}
	case t.err != nil:
		return []string{styleError.Render("The AI failed: " + firstLine(t.err.Error()))}
	case t.over():
		return []string{styleWarn.Render("The AI ended without a reply.")}
	}
	return nil
}

// turnUnder returns the lines of the turn's text, to show under the
// Thread of the Question at depth depth.
func (m PlanDetailScreen) turnUnder(depth int) []string {
	indent := "    " + strings.Repeat("  ", depth+1)
	lines := []string{"  " + strings.Repeat("  ", depth+1) + styleDim.Render("AI · "+m.turnState())}
	for _, l := range wrap(strings.TrimSpace(m.turn.text), m.width-len(indent)) {
		lines = append(lines, indent+l)
	}
	return lines
}

// turnState is the state of the turn in a word or two.
func (m PlanDetailScreen) turnState() string {
	switch t := m.turn; {
	case t.running:
		return "answering…"
	case t.err != nil:
		return "failed"
	}
	return "no reply"
}
