package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/oklog/ulid/v2"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
)

// checkTools are the only tools a plan check turn may use (ADR 0035): it
// reads the pull request and the code, and stores its result in the plans
// ref. It may not edit files, and of gh it may only run gh pr view. Of bfc
// check it may record and find, not run, which would start another turn
// (plan bfc-0q9e).
var checkTools = []string{
	"Bash(gh pr view:*)",
	"Bash(git fetch:*)", "Bash(git diff:*)", "Bash(git log:*)", "Bash(git show:*)", "Bash(git cat-file:*)",
	"Bash(bfc prime:*)", "Bash(bfc pull:*)", "Bash(bfc bootstrap:*)",
	"Bash(bfc check record:*)", "Bash(bfc check find:*)", "Bash(bfc push:*)",
	"Read", "Grep", "Glob",
}

// checkPrompt is the prompt of a plan check turn. The procedure is the
// plan-check Skill that bfc prime check prints.
func checkPrompt(shortID string, pr int) string {
	n := strconv.Itoa(pr)
	return "Check pull request #" + n + " against plan " + shortID + ": run `bfc prime check " + shortID + "` and follow it. " +
		wholeOutput + " " +
		"Store the result with `bfc check record` and send it with `bfc push`. " +
		"Change no file, and write nothing to GitHub. " +
		"End your answer with one line that counts the criteria met, not met and that you could not verify."
}

// checkTurn is one headless Claude Code turn that checks one pull request
// against its plan, in a new session that has not seen the work it checks
// (ADR 0035).
type checkTurn struct {
	agent    claude.Agent
	task     agent.Task
	work     work
	sessions sessions
	// PR is the pull request it checks.
	PR int
	// Log is where every Event of the turn goes, one JSON line each.
	Log string
}

// newCheckTurn builds the check of pull request pr of the plan v in the
// repository of s; env are the variables of the command's place. The turn's
// Claude Code does not get CLAUDECODE, so that it starts from inside a
// Claude Code session too (bfc check run); Claude Code sets it again for
// the tools of the turn.
func newCheckTurn(ctx context.Context, env []string, s *store.Store, v index.Plan, pr int) (checkTurn, error) {
	loc, err := store.Locate(ctx, s.Root(), env...)
	if err != nil {
		return checkTurn{}, err
	}
	command, model, err := claudeSettings(s)
	if err != nil {
		return checkTurn{}, err
	}
	return checkTurn{
		agent:    claude.New(claude.Options{Command: command, Env: env, Unset: []string{agentEnv}}),
		task:     planCheckTask(v.ShortID, pr, model, loc.Root),
		work:     work{role: rolePlanCheck, plan: v.ShortID},
		sessions: sessionsOf(ctx, s),
		PR:       pr,
		Log:      filepath.Join(loc.GitDir, "beforecode", "check", v.ID.String()+"-"+ulid.Make().String()+".log"),
	}, nil
}

// run runs the turn to its end, writing its Events to Log and handing each
// to progress (which may be nil). It returns the agent's final answer.
func (c checkTurn) run(ctx context.Context, progress func(agent.Event)) (string, error) {
	if err := os.MkdirAll(filepath.Dir(c.Log), 0o755); err != nil {
		return "", err
	}
	log, err := os.OpenFile(c.Log, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return "", err
	}
	defer func() { _ = log.Close() }()
	events, err := c.sessions.start(ctx, c.agent, c.work, c.task)
	if err != nil {
		return "", fmt.Errorf("starting %s: %w", c.agent.CommandLine(c.task)[0], err)
	}
	var result string
	var runErr error
	for e := range events {
		writeLogLine(log, e)
		if progress != nil {
			progress(e)
		}
		switch e.Kind {
		case agent.Result:
			result = e.Text
		case agent.Error:
			if runErr == nil {
				runErr = errors.New(e.Text)
				if limit := limited(e.Err); limit != nil {
					runErr = limit
				}
			}
		}
	}
	return result, runErr
}

func planCheckTask(short string, pr int, model, dir string) agent.Task {
	return agent.Task{Prompt: checkPrompt(short, pr), AllowedTools: checkTools, PermissionMode: judgeMode, Model: model, Dir: dir, Env: []string{runMark(short, "check")}}
}
