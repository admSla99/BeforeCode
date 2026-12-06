package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/store"
	"github.com/admSla99/BeforeCode/internal/tui"
)

// tuiThread is the thread-turn adapter of the TUI: it runs Claude Code
// headless in this clone to answer one Question to ai. The agent writes its
// reply with bfc reply, so its author is the clone's git author and its
// agent claude-code; the adapter writes nothing.
type tuiThread struct {
	cmd *cobra.Command
}

// Tools a thread turn may use: read the plan, its Thread and the
// repository, and write the reply.
var threadTools = []string{"Bash(bfc prime:*)", "Bash(bfc show:*)", "Bash(bfc reply:*)", "Read", "Grep", "Glob"}

// threadPrompt is what the agent is told: each turn is a new session, and
// bfc prime thread holds the whole Thread.
func threadPrompt(question ulid.ULID, short string) string {
	return fmt.Sprintf("Answer Question %s on plan %s: run `bfc prime thread %s` and follow it.", question, short, question)
}

// Turn starts one turn for the Question with this ULID.
func (a *tuiThread) Turn(ctx context.Context, questionID string) (<-chan tui.ThreadEvent, error) {
	id, err := ulid.ParseStrict(questionID)
	if err != nil {
		return nil, fmt.Errorf("not the ULID of a Question: %q", questionID)
	}
	s, err := openPlans(a.cmd, forReading)
	if err != nil {
		return nil, err
	}
	planID, err := findMessage(ctx, s, id)
	if err != nil {
		return nil, err
	}
	v, err := loadPlan(ctx, s, planID)
	if err != nil {
		return nil, err
	}
	wd, err := workDir(a.cmd)
	if err != nil {
		return nil, err
	}
	loc, err := store.Locate(ctx, wd, extraEnv(a.cmd)...)
	if err != nil {
		return nil, err
	}
	command := "claude"
	if cfg, found, err := readConfig(s); err != nil {
		return nil, err
	} else if found {
		command = cfg.Command()
	}
	ag := claude.New(claude.Options{Command: command, Env: extraEnv(a.cmd)})
	events, err := ag.Run(ctx, agent.Task{Prompt: threadPrompt(id, v.ShortID), AllowedTools: threadTools, Dir: loc.Root})
	if err != nil {
		return nil, err
	}
	out := make(chan tui.ThreadEvent)
	go a.relay(ctx, id, planID, events, out)
	return out, nil
}

// relay passes the agent's events on and, once the turn ended without an
// error, whether the Question is answered.
func (a *tuiThread) relay(ctx context.Context, question, plan ulid.ULID, events <-chan agent.Event, out chan<- tui.ThreadEvent) {
	defer close(out)
	// On an early return the agent's events are drained, so that it never
	// blocks on a send.
	defer func() {
		go func() {
			for range events {
			}
		}()
	}()
	send := func(e tui.ThreadEvent) bool {
		select {
		case out <- e:
			return true
		case <-ctx.Done():
			return false
		}
	}
	wrote := false
	for e := range events {
		var ev tui.ThreadEvent
		switch e.Kind {
		case agent.Text:
			ev.Text = e.Text
			if wrote {
				ev.Text = "\n\n" + e.Text
			}
			wrote = true
		case agent.ToolUse:
			ev.Tool = toolCommand(e)
		case agent.Error:
			send(tui.ThreadEvent{Err: errors.New(firstLine(e.Text))})
			return
		default:
			continue
		}
		if !send(ev) {
			return
		}
	}
	if ctx.Err() != nil {
		return // stopped: no one waits for the end
	}
	answered, err := a.answered(question, plan)
	switch {
	case err != nil:
		send(tui.ThreadEvent{Err: err})
	case answered:
		send(tui.ThreadEvent{Answered: true})
	}
}

// answered reports whether the Question has its answer in the Plans ref
// now.
func (a *tuiThread) answered(question, plan ulid.ULID) (bool, error) {
	s, err := openPlans(a.cmd, forReading)
	if err != nil {
		return false, err
	}
	msgs, err := readMessages(context.Background(), s, plan)
	if err != nil {
		return false, err
	}
	_, ok := core.AnswerOf(msgs, question)
	return ok, nil
}
