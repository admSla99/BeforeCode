// Package claude runs Claude Code headless (claude -p) and turns its
// stream-json output into agent Events.
package claude

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/admSla99/BeforeCode/internal/agent"
)

// Name is the name of this harness, as bfc writes it.
const Name = "claude-code"

// Options configure the adapter.
type Options struct {
	// Command starts Claude Code: claude.command from the config.
	Command string
	// Env is added to the environment of the process.
	Env []string
	// Unset names variables the process does not get, neither from bfc's
	// own environment nor from Env.
	Unset []string
}

// StartedEnv marks every session this adapter starts, so that bfc can tell
// it from a session a developer opened, also when it runs inside another
// one: only what a developer types counts as their words (ADR 0049). A Task
// may give it another value in its Env.
const StartedEnv = "BFC_SESSION"

// environ is the environment of the process: bfc's own with Env and
// StartedEnv added, without the variables named in Unset.
func (a Agent) environ() []string {
	env := append(os.Environ(), a.opts.Env...)
	env = append(env, StartedEnv+"=1")
	if len(a.opts.Unset) == 0 {
		return env
	}
	return slices.DeleteFunc(env, func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return slices.ContainsFunc(a.opts.Unset, func(u string) bool { return envName(name, u) })
	})
}

// envName reports whether name is the variable u: on Windows, where names
// ignore case, in any case.
func envName(name, u string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(name, u)
	}
	return name == u
}

// Agent runs Claude Code.
type Agent struct{ opts Options }

var _ agent.Agent = Agent{}

// New returns an Agent that starts opts.Command.
func New(opts Options) Agent { return Agent{opts: opts} }

// Name implements agent.Agent.
func (Agent) Name() string { return Name }

// CommandLine returns the command and the arguments that Run starts for t,
// so that a person can see them before the run.
func (a Agent) CommandLine(t agent.Task) []string {
	return append([]string{a.opts.Command}, args(t)...)
}

// Capabilities implements agent.Agent.
func (Agent) Capabilities() agent.Caps {
	return agent.Caps{Hooks: true, Resume: true, Headless: true}
}

// Run implements agent.Agent. It starts
//
//	<command> -p --output-format stream-json --verbose --strict-mcp-config [--mcp-config <json>] [--resume <session>] [--model <model>] [--effort <level>] [--max-budget-usd <dollars>] [--permission-mode <mode>] [--tools <tool>...] [--allowedTools <tool>...] -- <prompt>
//
// in t.Dir, with no MCP servers but those of t, and sends one event for each
// assistant text, tool call and result, and for a limit that refuses a request;
// lines of other types are ignored. A result that reports an
// error, a line that is not JSON, an assistant or result line it cannot
// read and a non-zero exit each become an error event; so does a cancelled
// ctx that stopped the process. After cancelling, a caller may stop reading: Run
// then drops the remaining events and its goroutines end.
//
// With t.Words the prompt and the words go through standard input instead
// (see input), and a cancelled ctx asks Claude Code to end the turn, and the
// command it runs with it, before the process is killed.
func (a Agent) Run(ctx context.Context, t agent.Task) (<-chan agent.Event, error) {
	cmd := exec.CommandContext(ctx, a.opts.Command, args(t)...)
	cmd.Dir = t.Dir
	cmd.Env = append(a.environ(), t.Env...)
	// A process that ignores the kill, or a child that keeps its output
	// open, must not hang Run.
	cmd.WaitDelay = waitDelay
	pr, pw := io.Pipe()
	cmd.Stdout = pw
	stderr := &headWriter{max: maxStderr}
	cmd.Stderr = stderr
	var in *input
	if t.Words != nil {
		stdin, err := cmd.StdinPipe()
		if err != nil {
			return nil, err
		}
		in = newInput(stdin)
		// The process is killed when it has not ended after WaitDelay. A
		// write may block, and Cancel must not.
		cmd.Cancel = func() error {
			go in.interrupt()
			return nil
		}
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	ended := make(chan struct{})
	if in != nil {
		go in.feed(t, ended)
	}
	waited := make(chan error, 1)
	go func() {
		err := cmd.Wait()
		_ = pw.Close()
		close(ended)
		waited <- err
	}()

	ch := make(chan agent.Event)
	go func() {
		defer close(ch)
		// send delivers e unless the caller cancelled and stopped reading. A
		// turn with words reports after a cancel what it read and used, so
		// there send first waits a little for a caller that still reads.
		left := false
		send := func(e agent.Event) {
			if left {
				return
			}
			select {
			case ch <- e:
				return
			case <-ctx.Done():
			}
			if in == nil {
				return
			}
			timer := time.NewTimer(waitDelay)
			defer timer.Stop()
			select {
			case ch <- e:
			case <-timer.C:
				left = true
			}
		}
		failed, results := false, 0
		var refusal *rateLimit
		r := bufio.NewReader(pr)
		for {
			// Keep reading after a cancel, so that the process's output
			// never blocks.
			data, readErr := r.ReadBytes('\n')
			if data = bytes.TrimSpace(data); len(data) > 0 && (in == nil || !in.killed) {
				// The usage of a second result is that of the session too.
				events, l := parse(data, t.Session != "" || results > 0)
				switch l {
				case "result":
					results++
				case "rate_limit_event":
					var session string
					if refusal, session = refusedBy(data); refusal != nil {
						events = []agent.Event{{Kind: agent.Limit, Text: string(data), Session: session}}
					}
				}
				for i, e := range events {
					switch e.Kind {
					case agent.Result:
						refusal = nil
					case agent.Error:
						events[i].Err = refusal.cause(e.Err)
					}
				}
				if in != nil {
					events = append(events, in.answer(l, data, cmd.Process)...)
				}
				for _, e := range events {
					failed = failed || e.Kind == agent.Error
					send(e)
				}
			}
			if readErr != nil {
				break
			}
		}
		err := <-waited
		var last agent.Event
		switch {
		case err != nil && ctx.Err() != nil:
			last = errorEvent(fmt.Errorf("claude was stopped: %w", ctx.Err()), "")
		case err != nil && !failed:
			last = errorEvent(refusal.cause(exitError(err, stderr.String())), "")
		default:
			return
		}
		// The context may be done already: wait a little for a caller
		// that still reads, but not for one that left.
		timer := time.NewTimer(waitDelay)
		defer timer.Stop()
		select {
		case ch <- last:
		case <-timer.C:
		}
	}()
	return ch, nil
}

// rateLimit is what bfc reads of a rate_limit_event.
type rateLimit struct {
	// Status says alone whether requests are refused; the status of a window
	// in the same line does not.
	Status string `json:"status"`
	Type   string `json:"rateLimitType"`
	// ResetsAt is in Unix seconds, 0 when it is not known.
	ResetsAt float64 `json:"resetsAt"`
}

// refusedBy returns the limit of the line of a rate_limit_event that refuses
// requests, nil for every other.
func refusedBy(data []byte) (l *rateLimit, session string) {
	var line struct {
		Session string    `json:"session_id"`
		Info    rateLimit `json:"rate_limit_info"`
	}
	if json.Unmarshal(data, &line) != nil || line.Info.Status != "rejected" {
		return nil, ""
	}
	return &line.Info, line.Session
}

// cause is the cause of a turn that failed with err after the refusal, err
// itself without one. The limits of 5 hours and of a week reset by themselves;
// any other needs a person.
func (l *rateLimit) cause(err error) error {
	if l == nil || errors.Is(err, agent.ErrMaxCost) {
		return err
	}
	if l.Type != "five_hour" && !strings.HasPrefix(l.Type, "seven_day") {
		return &agent.LimitError{Cause: agent.ErrSpendLimit, Message: err.Error()}
	}
	out := &agent.LimitError{Cause: agent.ErrUsageLimit, Message: err.Error()}
	if l.ResetsAt > 0 {
		out.Reset = time.Unix(int64(l.ResetsAt), 0)
	}
	return out
}

// maxStderr is how much of the standard error of claude Run keeps for an
// error event.
const maxStderr = 4096

// headWriter keeps the first max bytes written to it.
type headWriter struct {
	max int
	buf bytes.Buffer
}

func (w *headWriter) Write(p []byte) (int, error) {
	if room := w.max - w.buf.Len(); room > 0 {
		w.buf.Write(p[:min(len(p), room)])
	}
	return len(p), nil
}

func (w *headWriter) String() string { return w.buf.String() }

// waitDelay is how long Run waits for the output to close after the
// process was stopped or exited.
const waitDelay = 5 * time.Second

// exitError describes a failed claude process with its standard error.
func exitError(err error, stderr string) error {
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() > 0 {
		err = fmt.Errorf("claude exited with status %d", exit.ExitCode())
	} else {
		err = fmt.Errorf("claude failed: %w", err)
	}
	if msg := strings.TrimSpace(stderr); msg != "" {
		return fmt.Errorf("%w: %s", err, msg)
	}
	return err
}

// errorEvent returns an Error Event for err.
func errorEvent(err error, session string) agent.Event {
	return agent.Event{Kind: agent.Error, Text: err.Error(), Err: err, Session: session}
}

// args returns the arguments of claude for t.
func args(t agent.Task) []string {
	a := []string{"-p"}
	if t.Words != nil {
		a = append(a, "--input-format", "stream-json", "--replay-user-messages")
	}
	a = append(a, "--output-format", "stream-json", "--verbose", "--strict-mcp-config")
	if t.MCPConfig != "" {
		a = append(a, "--mcp-config", t.MCPConfig)
	}
	if t.Session != "" {
		a = append(a, "--resume", t.Session)
	}
	if t.Model != "" {
		a = append(a, "--model", t.Model)
	}
	if t.Effort != "" {
		a = append(a, "--effort", t.Effort)
	}
	if t.MaxCostUSD > 0 {
		a = append(a, "--max-budget-usd", strconv.FormatFloat(t.MaxCostUSD, 'f', -1, 64))
	}
	if t.PermissionMode != "" {
		a = append(a, "--permission-mode", t.PermissionMode)
	}
	if len(t.Tools) > 0 {
		a = append(a, "--tools")
		a = append(a, t.Tools...)
	}
	if len(t.AllowedTools) > 0 {
		a = append(a, "--allowedTools")
		a = append(a, t.AllowedTools...)
	}
	if t.Words != nil {
		return a // the prompt is the first message of the input
	}
	// After --, a prompt that starts with - is not read as a flag.
	return append(a, "--", t.Prompt)
}

// line is the part of a stream-json line that bfc reads.
type line struct {
	SessionID string `json:"session_id"`
	Message   struct {
		Content []struct {
			Type  string          `json:"type"`
			Text  string          `json:"text"`
			ID    string          `json:"id"`
			Name  string          `json:"name"`
			Input json.RawMessage `json:"input"`
		} `json:"content"`
	} `json:"message"`
	Subtype string   `json:"subtype"`
	Result  string   `json:"result"`
	IsError bool     `json:"is_error"`
	Errors  []string `json:"errors"`
	// ModelUsage is the sum of the session, TurnUsage that of the turn. An
	// older Claude Code prints only the first.
	ModelUsage map[string]modelUsage `json:"modelUsage"`
	TurnUsage  map[string]modelUsage `json:"model_usage_since_last_result"`
	DurationMS int64                 `json:"duration_ms"`
}

// modelUsage is the usage of one model in a result line.
type modelUsage struct {
	Input      int64   `json:"inputTokens"`
	CacheRead  int64   `json:"cacheReadInputTokens"`
	CacheWrite int64   `json:"cacheCreationInputTokens"`
	Output     int64   `json:"outputTokens"`
	CostUSD    float64 `json:"costUSD"`
}

// usage returns what the turn of a result line used. It is nil when the line
// does not say, as for a resumed session that has only the sum of all its
// turns.
func (l line) usage(resumed bool) *agent.Usage {
	models := l.TurnUsage
	if models == nil && !resumed {
		models = l.ModelUsage
	}
	if models == nil {
		return nil
	}
	u := &agent.Usage{Duration: time.Duration(l.DurationMS) * time.Millisecond}
	for _, name := range slices.Sorted(maps.Keys(models)) {
		m := models[name]
		u.Models = append(u.Models, agent.ModelUsage{Model: name, Input: m.Input, CacheRead: m.CacheRead, CacheWrite: m.CacheWrite, Output: m.Output, CostUSD: m.CostUSD})
	}
	return u
}

// overBudget is the subtype of the result of a turn that --max-budget-usd
// ended.
const overBudget = "error_max_budget_usd"

// maxQuoted is how much of a line an Error quotes.
const maxQuoted = 200

// quoted is the start of a line for an Error.
func quoted(data []byte) []byte {
	if len(data) > maxQuoted {
		return data[:maxQuoted]
	}
	return data
}

// parse turns one stream-json line into Events. It reads only the type of
// a line first: a line of a type bfc does not use is ignored whatever its
// other fields hold, and so is JSON that is not an object with a string
// type (#93). resumed says that the turn continues an earlier session. The
// type of the line is returned too, "" when it has none.
func parse(data []byte, resumed bool) (events []agent.Event, lineType string) {
	if !json.Valid(data) {
		return []agent.Event{errorEvent(fmt.Errorf("claude printed a line that is not JSON: %q", quoted(data)), "")}, ""
	}
	var head struct {
		Type json.RawMessage `json:"type"`
	}
	if json.Unmarshal(data, &head) != nil || json.Unmarshal(head.Type, &lineType) != nil {
		return nil, ""
	}
	switch lineType {
	case "assistant", "result":
	default:
		return nil, lineType
	}
	var l line
	if err := json.Unmarshal(data, &l); err != nil {
		return []agent.Event{errorEvent(fmt.Errorf("claude printed a %q line that bfc cannot read: %v: %q", lineType, err, quoted(data)), "")}, lineType
	}
	switch lineType {
	case "assistant":
		for _, c := range l.Message.Content {
			switch c.Type {
			case "text":
				events = append(events, agent.Event{Kind: agent.Text, Text: c.Text, Session: l.SessionID})
			case "tool_use":
				events = append(events, agent.Event{Kind: agent.ToolUse, Tool: c.Name, ToolID: c.ID, Input: c.Input, Session: l.SessionID})
			}
		}
	case "result":
		if !l.IsError {
			events = append(events, agent.Event{Kind: agent.Result, Text: l.Result, Session: l.SessionID, Usage: l.usage(resumed)})
			break
		}
		msg := strings.Join(l.Errors, "; ")
		if msg == "" {
			msg = l.Result
		}
		if msg == "" {
			msg = "claude reported an error"
		}
		failure := errors.New(msg)
		if l.Subtype == overBudget {
			failure = fmt.Errorf("%w: %s", agent.ErrMaxCost, msg)
		}
		failed := errorEvent(failure, l.SessionID)
		failed.Usage = l.usage(resumed)
		events = append(events, failed)
	}
	return events, lineType
}
