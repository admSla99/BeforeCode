package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/oklog/ulid/v2"
	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
	"github.com/admSla99/BeforeCode/internal/tui"
)

// implementTools are the tools a non-interactive run may use without
// asking, on top of the edits that acceptEdits allows and the permissions
// of the repository's .claude/settings.json (ADR 0020). The gh patterns let
// the run find or open the plan's pull request (ADR 0021).
var implementTools = []string{"Bash(bfc:*)", "Bash(git:*)", "Bash(gh pr create:*)", "Bash(gh pr view:*)"}

// implementMode is the permission mode of a non-interactive run: edits
// pass, other tools need AllowedTools or the repository's permissions.
const implementMode = "acceptEdits"

// implementPrompt is the implementation prompt of the plan that a person
// pastes into Claude Code (p). Asking an agent to implement the whole plan
// includes the pull request, so it opens one when every Task is done, like
// the run (ADR 0024).
func implementPrompt(shortID string) string {
	return promptBody(shortID) + pullRequestEnd(shortID)
}

// runPrompt is the prompt of a non-interactive run (i). The person's
// confirmation of the run is their yes to the pull request, so the run
// opens one when every Task is done (ADR 0021). Its last line is what the
// TUI shows as the run's result. The TUI starts the plan check after the
// run, so the run does not (plan bfc-0q9e).
func runPrompt(shortID string) string {
	return promptBody(shortID) + pullRequestEnd(shortID) +
		"Do not run `bfc check run`: under `check.run: auto` bfc starts the plan check itself after this run. " +
		"End your answer with one last line that is the pull request's URL, or says why no pull request was opened."
}

// pullRequestEnd is how both prompts end: the person asked for the pull
// request with the prompt, so the agent opens it without asking again
// (ADR 0021, ADR 0024).
func pullRequestEnd(shortID string) string {
	return "The person who gave you this prompt asked for the pull request already, so do not ask. " +
		"When every Task of " + shortID + " is completed, push the code branch, then run `gh pr view` to find the branch's pull request. " +
		"When there is none, open one with `gh pr create`, following the repository's rules for pull requests, with a line `Plan: " + shortID + "` in its body, so that `bfc check find` finds the plan. " +
		"When a Task ended Paused, open no pull request. " +
		"Never merge the pull request. "
}

// promptBody is what both prompts say: it points to bfc prime implement,
// which holds the steps, and adds only what a run of the whole plan needs.
// Its first step starts the plan when it is not the Current plan: the
// person asked for that by starting the implementation (ADR 0025).
func promptBody(shortID string) string {
	return "Implement the plan " + shortID + " with BeforeCode.\n\n" +
		"First run `bfc prime`. When `bfc prime` does not name " + shortID + " as the Current plan, run `bfc start " + shortID + "`: " +
		"the person asked for it by starting this implementation. " +
		"When `bfc start` refuses because of uncommitted changes, stop and tell the person, without changing anything. " +
		"When it says it created the branch, push it at once with the `git push -u` command it printed, before anything else.\n\n" +
		"Then run `bfc prime implement " + shortID + "` and follow it.\n\n" +
		"Work every open or Paused Task of " + shortID + ", one at a time, in the order bfc offers them: " +
		"claim the Task with `bfc claim " + shortID + " <T-n> --json` before you work on it; when it is finished, " +
		"hand it off with `bfc handoff " + shortID + " <T-n> --done` and run `bfc push`, then take the next Task with `bfc prime implement " + shortID + "`. " +
		"Do not ask the person whether to go on between Tasks.\n\n" +
		"When the work must depart from plan.md or a decision is missing, record it with `bfc ask " + shortID + "` to the plan author, as `bfc prime implement` shows. " +
		"When a check fails or a decision is missing, hand the Task off without `--done`, so that it is Paused, run `bfc push` and stop there.\n\n" +
		"Never take a Gate (submit, approve, request-changes, withdraw, close, done) or acknowledge: they are for people in the bfc TUI. "
}

// tuiImplement is the Implementer of the TUI (ADR 0020): it runs Claude
// Code non-interactively on a plan through the agent adapter and
// keeps the run's output in a log in the clone's git directory.
type tuiImplement struct {
	cmd *cobra.Command
}

var _ tui.Implementer = (*tuiImplement)(nil)

// Prompt implements tui.Implementer.
func (im *tuiImplement) Prompt(shortID string) string { return implementPrompt(shortID) }

// implementSetup is what a run needs: the adapter, its Task and the git
// directory of the clone.
type implementSetup struct {
	agent  claude.Agent
	task   agent.Task
	plan   ulid.ULID
	gitDir string
	branch switchBranch
}

// setup checks that the plan may be implemented now (core.CheckImplement)
// and builds the run in the repository root.
func (im *tuiImplement) setup(ctx context.Context, shortID string) (implementSetup, error) {
	s, err := openPlans(im.cmd, forReading)
	if err != nil {
		return implementSetup{}, err
	}
	v, err := resolvePlan(ctx, s, shortID)
	if err != nil {
		return implementSetup{}, err
	}
	if err := core.CheckImplement(v.Status, v.Plan, insideAgent(im.cmd) != ""); err != nil {
		return implementSetup{}, err
	}
	branch, err := implementBranch(ctx, s, v)
	if err != nil {
		return implementSetup{}, err
	}
	wd, err := workDir(im.cmd)
	if err != nil {
		return implementSetup{}, err
	}
	loc, err := store.Locate(ctx, wd, extraEnv(im.cmd)...)
	if err != nil {
		return implementSetup{}, err
	}
	command := "claude"
	if cfg, found, err := readConfig(s); err != nil {
		return implementSetup{}, err
	} else if found {
		command = cfg.Command()
	}
	return implementSetup{
		agent: claude.New(claude.Options{Command: command, Env: extraEnv(im.cmd)}),
		task: agent.Task{
			Prompt: runPrompt(v.ShortID), AllowedTools: implementTools,
			PermissionMode: implementMode, Dir: loc.Root,
		},
		plan:   v.ID,
		gitDir: loc.GitDir,
		branch: branch,
	}, nil
}

// switchBranch is the branch the agent switches to with bfc start, with
// where it comes from as the screen shows it.
type switchBranch struct {
	name, kindText string
}

// implementBranch returns the branch bfc start would switch to for the
// plan, or the zero switchBranch when the plan is the Current plan. Unlike
// bfc start it does not fetch: it goes by what the clone knows. Several
// branches that carry the Short ID are bfc start's error.
func implementBranch(ctx context.Context, s *store.Store, v index.Plan) (switchBranch, error) {
	if cur, err := currentPlan(ctx, s); err == nil && cur.ID == v.ID {
		return switchBranch{}, nil
	}
	// In local mode there is no remote, as in runStart.
	remote, err := syncRemote(s, "", false)
	if err != nil {
		remote = ""
	}
	b, err := planBranch(ctx, s, v, remote)
	if err != nil {
		return switchBranch{}, err
	}
	kind := "new"
	switch b.kind {
	case localBranch:
		kind = "local"
	case remoteBranch:
		kind = "from " + remote
	}
	return switchBranch{name: b.name, kindText: kind}, nil
}

// Prepare implements tui.Implementer. It writes nothing.
func (im *tuiImplement) Prepare(ctx context.Context, shortID string) (tui.ImplementRun, error) {
	su, err := im.setup(ctx, shortID)
	if err != nil {
		return tui.ImplementRun{}, err
	}
	line := su.agent.CommandLine(su.task)
	shown := make([]string, 0, len(line))
	for _, a := range line[:len(line)-1] { // the prompt is too long to show
		shown = append(shown, shellQuote(a))
	}
	shown = append(shown, "<implementation prompt>")
	// The run may use other commands only when the settings allow them; a
	// headless run cannot ask (bfc-rw5r). Only whether the file exists is
	// checked, not what it allows.
	settings := filepath.Join(filepath.FromSlash(su.task.Dir), filepath.FromSlash(claude.SettingsPath))
	_, statErr := os.Stat(settings)
	return tui.ImplementRun{
		ShortID:       shortID,
		CommandLine:   strings.Join(shown, " "),
		Log:           filepath.Join(su.gitDir, "beforecode", "implement", su.plan.String()+"-"+ulid.Make().String()+".log"),
		Settings:      settings,
		SettingsFound: statErr == nil,
		Branch:        su.branch.name,
		BranchKind:    su.branch.kindText,
	}, nil
}

// Run implements tui.Implementer. It checks the plan again, then starts
// the agent and writes each of its Events as a JSON line to r.Log.
func (im *tuiImplement) Run(ctx context.Context, r tui.ImplementRun) (<-chan tui.ImplementEvent, error) {
	su, err := im.setup(ctx, r.ShortID)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(r.Log), 0o755); err != nil {
		return nil, err
	}
	log, err := os.OpenFile(r.Log, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	events, err := su.agent.Run(ctx, su.task)
	if err != nil {
		_ = log.Close()
		return nil, fmt.Errorf("starting %s: %w", su.agent.CommandLine(su.task)[0], err)
	}
	out := make(chan tui.ImplementEvent)
	go func() {
		defer close(out)
		defer func() { _ = log.Close() }()
		var result string
		var runErr error
		for e := range events {
			writeLogLine(log, e)
			switch e.Kind {
			case agent.Result:
				result = e.Text
			case agent.Error:
				if runErr == nil {
					runErr = errors.New(e.Text)
				}
			}
		}
		last := tui.ImplementEvent{Result: result, Err: runErr}
		select {
		case out <- last:
		case <-ctx.Done():
		}
	}()
	return out, nil
}

// logLine is one Event of a run in its log.
type logLine struct {
	Kind    agent.Kind      `json:"kind"`
	Text    string          `json:"text,omitempty"`
	Tool    string          `json:"tool,omitempty"`
	ToolID  string          `json:"tool_id,omitempty"`
	Input   json.RawMessage `json:"input,omitempty"`
	Session string          `json:"session,omitempty"`
}

// writeLogLine writes e to the log; a failed write loses only that line.
func writeLogLine(f *os.File, e agent.Event) {
	data, err := json.Marshal(logLine{Kind: e.Kind, Text: e.Text, Tool: e.Tool, ToolID: e.ToolID, Input: e.Input, Session: e.Session})
	if err != nil {
		return
	}
	_, _ = f.Write(append(data, '\n'))
}

// shellQuote quotes s for a POSIX shell when it needs it, so that the
// command line a person sees is one they could run.
func shellQuote(s string) string {
	if s != "" && strings.IndexFunc(s, func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && !strings.ContainsRune("-_./:=@+,", r)
	}) < 0 {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
