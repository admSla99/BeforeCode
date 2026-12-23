package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/store"
)

// This file is the usage log (ADR 0050): one line for each session that bfc
// starts, in the clone. Every session starts through usageLog.start.

// The roles of the sessions that bfc starts, as the usage log names them.
const (
	roleTask        = "task"
	rolePullRequest = "pull-request"
	roleReview      = "review"
	roleReviewFix   = "review-fix"
	rolePlanCheck   = "plan-check"
	roleGrill       = "grill"
	roleWritePlan   = "write-plan"
	roleThread      = "thread"
	roleFirstmate   = "firstmate"
	roleDoctor      = "doctor"
)

// work says what a session is for: its role, the Short ID of its plan and
// its Task, each "" when it has none.
type work struct{ role, plan, task string }

// usageLine is one line of the usage log. It holds no prompt, command or
// answer, and names no person.
type usageLine struct {
	At   time.Time `json:"at"`
	Role string    `json:"role"`
	Plan string    `json:"plan,omitempty"`
	Task string    `json:"task,omitempty"`
	// DurationMS is what the harness reported, or else what bfc measured.
	DurationMS int64 `json:"duration_ms"`
	// Reported is false for a session that ended without saying what it
	// used, such as one that was stopped.
	Reported bool         `json:"reported"`
	Models   []usageModel `json:"models,omitempty"`
}

type usageModel struct {
	Model      string  `json:"model"`
	Input      int64   `json:"input"`
	CacheRead  int64   `json:"cache_read"`
	CacheWrite int64   `json:"cache_write"`
	Output     int64   `json:"output"`
	CostUSD    float64 `json:"cost_usd"`
}

// usageLog is the path of the usage log of a clone, "" for none.
type usageLog string

// usageLogOf is the usage log of the clone of s. The worktrees of a clone
// share it.
func usageLogOf(ctx context.Context, s *store.Store) usageLog {
	common, err := s.CommonDir(ctx)
	if err != nil {
		return ""
	}
	return usageLog(filepath.Join(filepath.FromSlash(common), "beforecode", "usage.jsonl"))
}

// lastEventWait is how long start offers the last Events to a caller that
// cancelled and may have stopped reading.
const lastEventWait = 5 * time.Second

// start runs t on a as a.Run does and appends the session's line to the log
// when the session has ended. The last Result or Error reaches the caller
// only after that, because a caller may end the process with it.
func (l usageLog) start(ctx context.Context, a agent.Agent, w work, t agent.Task) (<-chan agent.Event, error) {
	began := time.Now()
	in, err := a.Run(ctx, t)
	if err != nil {
		return nil, err
	}
	out := make(chan agent.Event)
	go func() {
		defer close(out)
		line := usageLine{At: began.UTC().Truncate(time.Second), Role: w.role, Plan: w.plan, Task: w.task}
		send := func(e agent.Event) {
			select {
			case out <- e:
			case <-ctx.Done():
			}
		}
		var held []agent.Event
		for e := range in {
			if e.Kind == agent.Result || e.Kind == agent.Error {
				line.add(e.Usage)
				held = append(held, e)
				continue
			}
			for _, h := range held {
				send(h)
			}
			held = nil
			send(e)
		}
		if !line.Reported {
			line.DurationMS = time.Since(began).Milliseconds()
		}
		l.append(line)
		timer := time.NewTimer(lastEventWait)
		defer timer.Stop()
		for _, h := range held {
			select {
			case out <- h:
			case <-timer.C:
				return
			}
		}
	}()
	return out, nil
}

// add adds what a turn used. A session has one turn, but Claude Code may
// report it in parts.
func (l *usageLine) add(u *agent.Usage) {
	if u == nil {
		return
	}
	l.Reported = true
	l.DurationMS += u.Duration.Milliseconds()
	for _, m := range u.Models {
		l.Models = append(l.Models, usageModel{Model: m.Model, Input: m.Input, CacheRead: m.CacheRead, CacheWrite: m.CacheWrite, Output: m.Output, CostUSD: m.CostUSD})
	}
}

// append writes line in one write, so that two sessions never mix their
// lines. The log is for the developer's information only: what goes wrong
// here never reaches the session.
func (l usageLog) append(line usageLine) {
	if l == "" {
		return
	}
	data, err := json.Marshal(line)
	if err != nil || os.MkdirAll(filepath.Dir(string(l)), 0o755) != nil {
		return
	}
	f, err := os.OpenFile(string(l), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	_, _ = f.Write(append(data, '\n'))
	_ = f.Close()
}
