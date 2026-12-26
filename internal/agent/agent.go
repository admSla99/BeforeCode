// Package agent defines the Agent interface that every harness adapter
// implements (docs/design.md, section 6). The adapters live in
// subpackages, Claude Code first in agent/claude. core does not import this
// package.
//
// Task and Event here are the harness's turn and its output, not the Tasks
// of plan.md or the Events of the Plans ref (CONTEXT.md). A session is the
// harness's own conversation id.
package agent

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// Agent runs one harness headless.
type Agent interface {
	// Name is the harness, such as "claude-code".
	Name() string
	// Capabilities says what the harness supports.
	Capabilities() Caps
	// Run starts one turn of the agent on t and returns its output. The
	// channel closes when the harness has exited. A failure after the
	// start, including a cancelled ctx, arrives as an Error; the error
	// return is only for a harness that cannot be started.
	Run(ctx context.Context, t Task) (<-chan Event, error)
}

// Caps are the capabilities of a harness.
type Caps struct {
	Hooks    bool // it runs bfc hooks, such as PreToolUse
	Resume   bool // a Task can continue an earlier Session
	Headless bool // it runs without a terminal
}

// Task is one turn of an agent.
type Task struct {
	Prompt string
	// Session continues an earlier session of the harness: the Session of
	// the Result of the previous turn. Empty starts a new one.
	Session string
	// Tools restricts the built-in tools offered by the harness. Empty keeps
	// its default set, and NoTools offers none; AllowedTools separately
	// controls permission to use them.
	Tools []string
	// AllowedTools are the tools the agent may use without asking, in the
	// harness's own notation (Claude Code: "Read", "Bash(bfc ask:*)").
	AllowedTools []string
	// MCPConfig names the MCP servers of the session, in the harness's own
	// notation (Claude Code: the JSON of a .mcp.json). Empty gives it none.
	MCPConfig string
	// PermissionMode is how the harness handles the permissions of the
	// tools that AllowedTools leaves out, in its own notation (Claude Code:
	// "acceptEdits"). Empty keeps the harness's default.
	PermissionMode string
	// Model is the model the harness runs the turn on, in its own notation
	// (Claude Code: "sonnet"). Empty names none: the harness uses its own
	// default (ADR 0041).
	Model string
	// Effort is how hard the model thinks, in the harness's own notation
	// (Claude Code: "medium"). Empty keeps the developer's setting.
	Effort string
	// MaxCostUSD ends the turn once it cost this many dollars, with an Error
	// whose Err is ErrMaxCost. The harness looks after each request to the
	// model, so the last one may go over it. It counts this turn, not the
	// earlier ones of the Session. 0 sets no limit.
	MaxCostUSD float64
	// Dir is the working directory of the agent.
	Dir string
	// Env is added, as NAME=value, to the environment of this turn after
	// the adapter's own.
	Env []string
	// Words, when not nil, are read while the turn runs: the agent gets each
	// of them as soon as its harness can hand it over, and Run answers with an
	// Event of the kind Read. Words the agent has not read when the turn
	// ends give it one more turn, with a Result of its own. Run stops taking
	// them once the last turn ended, so a sender also watches for the end of
	// the Events; words without an Event were not read.
	Words <-chan Words
}

// Words are what someone says to an agent during its turn.
type Words struct {
	// ID comes back in the Event that says the agent read them.
	ID   string
	Text string
}

// ErrMaxCost is the cause of the Error of a turn that reached
// Task.MaxCostUSD. The session can go on in another turn.
var ErrMaxCost = errors.New("the turn reached its cost limit")

// NoTools are the Tools of a Task that offers no built-in tool.
var NoTools = []string{""}

// Kind is the type of an Event.
type Kind string

// The kinds of Event.
const (
	Text    Kind = "text"     // the agent wrote text
	ToolUse Kind = "tool_use" // the agent calls a tool
	Result  Kind = "result"   // the turn ended; it carries the Session
	Error   Kind = "error"    // the turn or the harness failed
	Read    Kind = "words"    // the agent read the Words named by WordsID
)

// Event is one item of a harness's output, not a plan Event.
type Event struct {
	Kind Kind
	// Text is the text of a Text Event, the final answer of a Result, and
	// the message of an Error.
	Text string
	// Tool, ToolID and Input describe a ToolUse: the tool's name, the id
	// of the call and its input as JSON.
	Tool   string
	ToolID string
	Input  json.RawMessage
	// Session is the conversation the turn belongs to. A Result always
	// carries it; pass it as Task.Session to continue.
	Session string
	// WordsID is the ID of the Words of a Read.
	WordsID string
	// Err is the cause of an Error.
	Err error
	// Usage is what the turn used, on a Result and on the Error of a turn
	// that failed with a report. nil when the harness reported none.
	Usage *Usage
}

// Usage is what one turn of an agent used, without the earlier turns of its
// session.
type Usage struct {
	// Models has one entry for each model of the turn, by name. A harness
	// may use a small helper model beside Task.Model.
	Models []ModelUsage
	// Duration is how long the turn took.
	Duration time.Duration
}

// ModelUsage are the tokens of one model and their cost.
type ModelUsage struct {
	Model string
	// Input are the tokens that were neither read from the cache nor
	// written to it.
	Input, CacheRead, CacheWrite, Output int64
	// CostUSD is the cost at the list prices of the API, also for an
	// account that pays a subscription.
	CostUSD float64
}
