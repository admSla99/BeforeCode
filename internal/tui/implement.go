package tui

import (
	"context"
	"time"
)

// Implementer starts an agent on the Tasks of a plan from the tasks tab
// (ADR 0020). cmd/bfc implements it with Claude Code; tests use a fake.
type Implementer interface {
	// Prompt returns the implementation prompt of the plan: what a person
	// pastes into Claude Code and what Run passes to it.
	Prompt(shortID string) string
	// Prepare returns the run that Run would start for the plan, for the
	// confirmation. It refuses a plan that may not be implemented now.
	Prepare(ctx context.Context, shortID string) (ImplementRun, error)
	// Run starts the run. The channel sends the agent's result and any
	// error, and closes when the agent has exited; cancelling ctx stops
	// the agent.
	Run(ctx context.Context, r ImplementRun) (<-chan ImplementEvent, error)
}

// ImplementRun is one non-interactive run on a plan, as the confirmation
// shows it.
type ImplementRun struct {
	ShortID string
	// CommandLine is the command that starts the agent, ready to show.
	CommandLine string
	// Log is the file that keeps the whole output of the run.
	Log string
	// Settings is the absolute path of the repository's Claude Code
	// settings, where the commands the run may use besides those on the
	// command line are allowed; SettingsFound says whether it exists.
	Settings      string
	SettingsFound bool
	// Branch and BranchKind are the plan branch the run merges the Tasks'
	// commits into, and where it comes from ("new", "local" or "from
	// origin"). The run never switches the developer's checkout to it.
	Branch     string
	BranchKind string
	// Worktrees is the directory that holds a worktree for each Task, as
	// <Worktrees>/T-<n>, on the branch <Branch>--T-<n>.
	Worktrees string
	// Tools are the tools the session may use without asking, besides the
	// edits inside its worktree.
	Tools []string
	// HeldBy is the checkout that has Branch checked out, "" when none has:
	// the merge of a Task waits while one does.
	HeldBy string
}

// ImplementEvent is what the TUI learns of a run: the agent's result text,
// or an error. The run's whole output is in its log only.
type ImplementEvent struct {
	Result string
	Err    error
}

// implementStatus is the app's run, as the detail shows it: running, or
// ended with its result or error. shortID is "" before the first run.
type implementStatus struct {
	shortID string
	running bool
	since   time.Time
	log     string
	result  string
	err     error
}

// implementDoneMsg is the end of the app's run.
type implementDoneMsg struct{ event ImplementEvent }

// quitAskedMsg stands for a screen's quit: the app asks first while a run
// goes (ADR 0020).
type quitAskedMsg struct{}
