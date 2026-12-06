package tui

import "context"

// Checker runs plan checks from the TUI (ADR 0023): after a
// non-interactive run, and from the plan detail. cmd/bfc implements it
// with Claude Code; tests use a fake.
type Checker interface {
	// Pending returns the pull requests of the plan that a new plan check
	// would bring up to date, when check.run is auto and every Task of the
	// plan is completed; none otherwise.
	Pending(ctx context.Context, shortID string) ([]int, error)
	// Check runs one plan check of pull request pr of the plan, in a new
	// Claude Code turn, to its end. Cancelling ctx stops it.
	Check(ctx context.Context, shortID string, pr int) CheckOutcome
}

// CheckOutcome is the end of one plan check turn: the agent's final
// answer, or an error. Log keeps its whole output.
type CheckOutcome struct {
	PR     int
	Log    string
	Result string
	Err    error
}

// checkStatus is the app's plan checks of one plan, as the detail shows
// them: the one running and those queued, or the last one's outcome.
// shortID is "" before the first check.
type checkStatus struct {
	shortID string
	running bool
	pr      int   // the pull request being checked
	queue   []int // the pull requests checked after it
	last    *CheckOutcome
}

// startChecksMsg asks the app to check these pull requests of the plan.
type startChecksMsg struct {
	shortID string
	prs     []int
}

// checksPendingMsg is what Checker.Pending returned after a run.
type checksPendingMsg struct {
	shortID string
	prs     []int
	err     error
}

// checkDoneMsg is the end of one of the app's checks.
type checkDoneMsg struct{ outcome CheckOutcome }
