package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/store"
)

// This file is the usage log (ADR 0050): one line for each session that bfc
// started, in the clone, and one file for each that has not ended. Every session
// starts through sessions.start, which starts it here.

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
	roleCrewmate    = "crewmate" // for a question; a crewmate of a Task is roleTask
	roleDoctor      = "doctor"
)

// work says what a session is for: its role, the Short ID of its plan and
// its Task, each "" when it has none, or the ID of its Crewmate for a question.
type work struct{ role, plan, task, crewmate string }

// usageLine is one line of the usage log. It holds no prompt, command or
// answer, and names no person.
type usageLine struct {
	// ID ties the line to the file of the open session.
	ID   string    `json:"id"`
	At   time.Time `json:"at"`
	Role string    `json:"role"`
	Plan string    `json:"plan,omitempty"`
	Task string    `json:"task,omitempty"`
	// Crewmate is the ID of a Crewmate for a question.
	Crewmate string `json:"crewmate,omitempty"`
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
	line := usageLine{ID: ulid.Make().String(), At: began.UTC().Truncate(time.Second), Role: w.role, Plan: w.plan, Task: w.task, Crewmate: w.crewmate}
	mark := l.open(line)
	out := make(chan agent.Event)
	go func() {
		defer close(out)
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
			// Also after a cancel: they say what the turns before it cost.
			offer(ctx, out, held, lastEventWait)
			held = nil
			if e.Kind == agent.Read {
				// Also after a cancel: words that were read must not be
				// given again.
				offer(ctx, out, []agent.Event{e}, lastEventWait)
				continue
			}
			send(e)
		}
		if !line.Reported {
			line.DurationMS = time.Since(began).Milliseconds()
		}
		if l.append(line) {
			_ = os.Remove(mark)
		}
		offer(ctx, out, held, lastEventWait)
	}()
	return out, nil
}

// offer sends the last Events to the caller. Once the caller cancelled it may
// have stopped reading, so then offer gives up after wait.
func offer(ctx context.Context, out chan<- agent.Event, last []agent.Event, wait time.Duration) {
	var timeout <-chan time.Time
	done := ctx.Done()
	for len(last) > 0 {
		select {
		case out <- last[0]:
			last = last[1:]
		case <-done:
			done, timeout = nil, time.After(wait)
		case <-timeout:
			return
		}
	}
}

// openSessions is the directory with one file for each session that has not
// ended: its line without usage. bfc may end before the session does, as
// after Ctrl-C, and then the file stays and stands for the line.
func (l usageLog) openSessions() string {
	return filepath.Join(filepath.Dir(string(l)), "usage-open")
}

// open writes the file of a session that starts and returns its path.
func (l usageLog) open(line usageLine) string {
	if l == "" {
		return ""
	}
	data, err := json.Marshal(line)
	if err != nil || os.MkdirAll(l.openSessions(), 0o755) != nil {
		return ""
	}
	path := filepath.Join(l.openSessions(), line.ID+".json")
	if os.WriteFile(path, data, 0o600) != nil {
		return ""
	}
	return path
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
// lines, and reports whether it did. The log is for the developer's information only: what goes wrong
// here never reaches the session.
func (l usageLog) append(line usageLine) bool {
	if l == "" {
		return false
	}
	data, err := json.Marshal(line)
	if err != nil || os.MkdirAll(filepath.Dir(string(l)), 0o755) != nil {
		return false
	}
	f, err := os.OpenFile(string(l), os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o600)
	if err != nil {
		return false
	}
	// A crash may have cut the last line; this one must not continue it.
	last := []byte{'\n'}
	if info, err := f.Stat(); err == nil && info.Size() > 0 {
		_, _ = f.ReadAt(last, info.Size()-1)
	}
	if last[0] != '\n' {
		data = append([]byte{'\n'}, data...)
	}
	_, err = f.Write(append(data, '\n'))
	return errors.Join(err, f.Close()) == nil
}
