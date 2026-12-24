package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

// grillStep passes msg to the screen without running the command it returns:
// the test runs the commands, so it decides when a load arrives.
func grillStep(t *testing.T, m GrillScreen, msg tea.Msg) (GrillScreen, tea.Cmd) {
	t.Helper()
	next, cmd := m.Update(msg)
	return next.(GrillScreen), cmd
}

// staleRound returns the Grill screen of a round of three open Questions.
func staleRound(t *testing.T) (*fakeGrill, GrillScreen) {
	t.Helper()
	g := newFakeGrill().withOpenQuestion("R1 Q1?", "").withOpenQuestion("R1 Q2?", "").withOpenQuestion("R1 Q3?", "")
	m := NewGrill(g, "bfc-5v7x", testTheme)
	m, _ = grillStep(t, m, m.load(0)())
	return g, m
}

// typeAnswer types text and sends it; the command stores the answer.
func typeAnswer(t *testing.T, m GrillScreen, text string) (GrillScreen, tea.Cmd) {
	t.Helper()
	for _, r := range text {
		m, _ = grillStep(t, m, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	return grillStep(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
}

// #336: a snapshot read before a skip was stored and delivered after it does
// not reopen the Question, and the next round starts after the last answer.
func TestGrillOldSnapshotDoesNotReopenAQuestion(t *testing.T) {
	t.Parallel()
	for _, saving := range []bool{false, true} {
		name := "while Q3 waits"
		if saving {
			name = "while the answer to Q3 is stored"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, m := staleRound(t)
			m, store := typeAnswer(t, m, "One.")
			m, _ = grillStep(t, m, store())
			old := m.load(m.loads)() // read now, delivered after the skip
			m, store = grillStep(t, m, tea.KeyPressMsg{Code: 'x', Mod: tea.ModCtrl})
			m, _ = grillStep(t, m, store())
			if !saving {
				m, _ = grillStep(t, m, old)
				if q := m.snap.open(); q == nil || q.Text != "R1 Q3?" {
					t.Fatalf("the open Question is %+v, want R1 Q3?", q)
				}
			}
			m, store = typeAnswer(t, m, "Three.")
			if saving {
				m, _ = grillStep(t, m, old)
			}
			m, _ = grillStep(t, m, store())
			if m.phase != phaseThinking || m.turn.Kind != TurnAsk || m.turn.Round != 2 {
				t.Fatalf("phase = %d, turn = %+v, want round 2 to start", m.phase, m.turn)
			}
		})
	}
}

// #336: a snapshot read before the next round was asked and delivered after
// it does not take the new Question away.
func TestGrillOldSnapshotKeepsTheNextRound(t *testing.T) {
	t.Parallel()
	g, m := staleRound(t)
	old := m.load(1)()
	for i := range g.snap.Questions {
		g.snap.Questions[i].Open, g.snap.Questions[i].Answer = false, "Yes."
	}
	g.snap.Questions = append(g.snap.Questions, GrillQuestion{ID: "Q4", Text: "R2 Q1?", Open: true, Round: 2})
	m, _ = grillStep(t, m, m.load(2)())
	m, _ = grillStep(t, m, old)
	if q := m.snap.open(); m.phase != phaseWaiting || q == nil || q.Text != "R2 Q1?" {
		t.Fatalf("phase = %d, open Question = %+v, notice = %q, want R2 Q1? to wait", m.phase, q, m.notice)
	}
}
