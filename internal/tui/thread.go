package tui

import "context"

// ThreadTurns answers Questions addressed to ai in the Discussion: each turn
// is one new session of the agent that answers one Question in its Thread
// with bfc reply (bfc prime thread). The TUI never records a reply from the
// agent's text (ADR 0012).
type ThreadTurns interface {
	// Turn starts one turn of the agent for the Question with this ULID.
	// The channel carries the agent's text as it streams, an Err when the
	// turn fails, and Answered when the agent's reply answered the
	// Question; it closes when the turn has ended. A turn stopped by
	// cancelling ctx may end without either.
	Turn(ctx context.Context, questionID string) (<-chan ThreadEvent, error)
}

// ThreadEvent is one piece of a thread turn's output.
type ThreadEvent struct {
	Text string // the agent's text, a piece at a time
	Tool string // a command the agent runs now, one line
	Err  error  // the turn failed
	// Answered reports that the Question is answered at the end of the
	// turn.
	Answered bool
}
