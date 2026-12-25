package main

import (
	"context"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/admSla99/BeforeCode/internal/agent"
	"github.com/admSla99/BeforeCode/internal/agent/claude"
	"github.com/admSla99/BeforeCode/internal/core"
	"github.com/admSla99/BeforeCode/internal/index"
	"github.com/admSla99/BeforeCode/internal/store"
	"github.com/admSla99/BeforeCode/internal/tui"
)

// implementTools are the tools a session of `i` may use without asking, on
// top of the edits that acceptEdits allows inside its worktree and the
// permissions of the repository's .claude/settings.json (ADR 0036, ADR
// 0020). They are bfc, and the git commands that read the worktree or
// commit and merge in it: no push, switch, reset or branch command. docs/
// design.md lists them too. Bash(bfc:*) also admits any command wrapped as
// bfc evidence run -- <command> (ADR 0039).
var implementTools = []string{
	"Bash(bfc:*)", "Bash(git status:*)", "Bash(git diff:*)", "Bash(git log:*)", "Bash(git show:*)",
	"Bash(git add:*)", "Bash(git commit:*)", "Bash(git merge:*)",
}

// pullRequestTools are the tools of the last session of a run, which opens
// the plan's pull request (ADR 0021): it finds or opens it, and reads the
// plan and the change.
var pullRequestTools = []string{"Bash(gh pr create:*)", "Bash(gh pr view:*)", "Bash(git log:*)", "Bash(git diff:*)", "Bash(bfc show:*)"}

// implementMode is the permission mode of a non-interactive run: edits
// pass, other tools need AllowedTools or the repository's permissions. The
// run works in a worktree of its own, never in the developer's checkout.
const implementMode = "acceptEdits"

// judgeMode is the permission mode of the Change review and the plan check:
// what their lists do not permit is refused, whatever mode the developer uses.
// Without it the mode auto lets a git diff run that a hook put behind rtk, and
// the session judges a cut diff (ADR 0059).
const judgeMode = "dontAsk"

// implementPrompt is the implementation prompt of the plan that a person
// pastes into Claude Code (p). Asking an agent to implement the whole plan
// includes the pull request, so it opens one when every Task is done, like
// the run (ADR 0024).
func implementPrompt(shortID string) string {
	return promptBody(shortID) + pullRequestEnd(shortID)
}

// taskPrompt is the prompt of the session of `i` for one Task (ADR 0036).
// bfc has claimed the Task and made its worktree, merges the commits into
// the plan branch and hands the Task off as completed, so that a conflict
// can release it with a Handoff instead; the session only commits. Its
// answer is the note of that Handoff.
func taskPrompt(shortID, task, taskBranch, planBranch string) string {
	return "Implement the Task " + task + " of the plan " + shortID + " with BeforeCode.\n\n" +
		"bfc has claimed " + task + " for you and made its worktree, which is your working directory, on the branch " + taskBranch + ", made from the plan branch " + planBranch + ". " +
		"Work only there. Run `bfc prime implement " + shortID + "` and follow it for " + task + ". " +
		"Do not run `bfc start`, `bfc claim` or `bfc handoff`, also where those steps say so: bfc hands " + task + " off as completed once it has merged your commits into " + planBranch + ".\n\n" +
		"Commit your work on " + taskBranch + " with `git add` and `git commit`; do not push, switch branches or change files outside this directory. " +
		"When your work conflicts with " + planBranch + ", you are told so, or a Handoff of " + task + " names the files: run `git merge " + planBranch + "` here, resolve them, run the checks again and commit.\n\n" +
		"While you work, the developer or the First mate may say something to you; each time the message names its sender. " + wordsRule(task) + "\n\n" +
		"When the work must depart from plan.md, record it with `bfc ask " + shortID + "` to the plan author, as `bfc prime implement` shows. " +
		"End every turn with one report, as its last command: " + reportCommands + " " +
		"Look in plan.md, the Grill and the code before you report that you are stuck or need a decision. " +
		"Then stop: do not wait or guess. The First mate, who does not see your session, or the developer answers you here, or the Task waits for them.\n\n" +
		"Never take a Gate (submit, approve, request-changes, withdraw, close, done) or acknowledge: they are for people in the bfc TUI. " +
		"Do not open a pull request: bfc does that after the last Task. " +
		"End your answer with a short summary of what you did and what you checked: it becomes the Handoff's note."
}

// reportCommands are the reports that end the turn of a Crewmate (ADR 0058).
const reportCommands = "`bfc crew report done -m <summary>` when the Task is finished, its checks pass and everything is committed; " +
	"`bfc crew report stuck -m <text>` when you cannot go on, such as with a check that you cannot fix: say what fails and what you tried; " +
	"`bfc crew report decision -m <question>` when only a person can decide (a choice plan.md leaves open, access, a sign-in), with 2 to 5 `--option <answer>` and your `--recommend <answer>` when there are likely answers."

// blockedEnd is how the prompt that a person pastes ends the Task of an agent
// that cannot go on without a person (issue #224): the Question, then a Handoff that names it,
// which makes the Task Blocked until the author answers. The runner takes
// it up again after the answer; the agent never waits for it.
func blockedEnd(shortID, task string) string {
	return "then hand the Task off without `--done` with a note that names the Question's ULID under `## Questions`: " +
		"`bfc handoff " + shortID + " " + task + " -m <note>`. The Task is then Blocked: it waits for the author's answer and is taken up again with your Handoff and the answer. " +
		"Run `bfc push` and stop there; do not wait for the answer or guess one."
}

// pullRequestPrompt is the prompt of the last session of a run: bfc has
// merged every Task into the plan branch and pushed it. The person's
// confirmation of the run is their yes to the pull request (ADR 0021).
// Its last line is what the TUI shows as the run's result.
func pullRequestPrompt(shortID, branch string) string {
	return "Every Task of the plan " + shortID + " is merged into the branch " + branch + ", which bfc has pushed. Open its pull request: " +
		"run `gh pr view " + branch + "` to find one, and when there is none, open one with `gh pr create --head " + branch + "`, following the repository's rules for pull requests, " +
		"with a line `Plan: " + shortID + "` in its body, so that `bfc check find` finds the plan. " +
		"The person who started this run asked for the pull request already, so do not ask. " +
		"Do not edit files, push, merge the pull request or run `bfc check run`: under `check.run: auto` bfc starts the plan check itself after this run. " +
		"End your answer with one last line that is the pull request's URL, or says why no pull request was opened."
}

// pullRequestEnd is how both prompts end: the person asked for the pull
// request with the prompt, so the agent opens it without asking again
// (ADR 0021, ADR 0024).
func pullRequestEnd(shortID string) string {
	return "The person who gave you this prompt asked for the pull request already, so do not ask. " +
		"When every Task of " + shortID + " is completed, commit your work and run `bfc prime implement " + shortID + "` once more: by the plan's rigor it says whether a Change review is due (`bfc review " + shortID + " --no-fix` with a long timeout) and what to do with its result; open no pull request before you have done what it asks. " +
		"Then push the code branch and run `gh pr view` to find the branch's pull request. " +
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
		"run its checks with `bfc evidence run -- <command>` (a new test once more with `--rejects` against code it should reject), " +
		"hand it off with `bfc handoff " + shortID + " <T-n> --done` and run `bfc push`, then take the next Task with `bfc prime implement " + shortID + "`. " +
		"Do not ask the person whether to go on between Tasks.\n\n" +
		"When the work must depart from plan.md, record it with `bfc ask " + shortID + "` to the plan author, as `bfc prime implement` shows. " +
		"When only a person can decide (a choice plan.md leaves open, access, a sign-in), ask the plan author once with `bfc ask " + shortID + "`, " + blockedEnd(shortID, "<T-n>") + "\n" +
		"When a check fails and you cannot fix it, hand the Task off without `--done`, so that it is Paused, run `bfc push` and stop there.\n\n" +
		"Never take a Gate (submit, approve, request-changes, withdraw, close, done) or acknowledge: they are for people in the bfc TUI. "
}

// tuiImplement is the Implementer of the TUI (ADR 0020, ADR 0037): Prepare
// works out what the confirmation shows, and Run hands the plan to the
// runner (bfc run), which works its Tasks in a worktree each, outside the
// TUI.
type tuiImplement struct {
	cmd *cobra.Command
}

var _ tui.Implementer = (*tuiImplement)(nil)

// Prompt implements tui.Implementer.
func (im *tuiImplement) Prompt(shortID string) string { return implementPrompt(shortID) }

// implementSetup is what a run needs: the adapter, the plan, the branch its
// Tasks are merged into and the directories of the clone.
type implementSetup struct {
	parallel int
	agent    claude.Agent
	model    string
	plan     index.Plan
	root     string // the developer's checkout, where the last session runs
	branch   switchBranch
	// worktrees is the directory beneath which each Task's worktree lies.
	worktrees string
	// remote is "" in local mode.
	remote string
	// run is where the runner keeps its files in this clone.
	run runDir
}

// setup checks that the plan may be implemented now (core.CheckImplement)
// and works out where the run works.
func (im *tuiImplement) setup(ctx context.Context, shortID string) (implementSetup, error) {
	return newImplementSetup(ctx, im.cmd, shortID, false)
}

// newImplementSetup is setup for any command. The runner (runner true) also
// takes a plan whose Tasks are all claimed or completed, which it continues
// or ends; `i` needs an open or Paused Task to start.
func newImplementSetup(ctx context.Context, cmd *cobra.Command, shortID string, runner bool) (implementSetup, error) {
	s, err := openPlans(cmd, forReading)
	if err != nil {
		return implementSetup{}, err
	}
	v, err := resolvePlan(ctx, s, shortID)
	if err != nil {
		return implementSetup{}, err
	}
	mark, _ := lookupEnv(cmd, runEnv)
	inside := insideAgent(cmd) != "" && (!runner || mark != firstmateMark)
	if err := core.CheckImplement(v.Status, v.Plan, inside); err != nil && (!runner || inside || !core.HasWork(v.Status.State)) {
		return implementSetup{}, err
	}
	// In local mode there is no remote, as in runStart.
	remote, err := syncRemote(s, "", false)
	if err != nil {
		remote = ""
	}
	b, err := planBranch(ctx, s, v, remote)
	if err != nil {
		return implementSetup{}, err
	}
	wd, err := workDir(cmd)
	if err != nil {
		return implementSetup{}, err
	}
	loc, err := store.Locate(ctx, wd, extraEnv(cmd)...)
	if err != nil {
		return implementSetup{}, err
	}
	command, model, err := claudeSettings(s)
	if err != nil {
		return implementSetup{}, err
	}
	probe, err := s.TaskWorktreePath(ctx, v.ShortID, "T-1")
	if err != nil {
		return implementSetup{}, err
	}
	common, err := s.CommonDir(ctx)
	if err != nil {
		return implementSetup{}, err
	}
	cfg, _, err := readConfig(s)
	if err != nil {
		return implementSetup{}, err
	}
	return implementSetup{
		parallel: cfg.Parallel(),
		agent:    claude.New(claude.Options{Command: command, Env: extraEnv(cmd)}),
		model:    model, plan: v, root: loc.Root,
		branch:    switchBranch{name: b.name, kindText: b.kindText(remote)},
		worktrees: path.Dir(probe),
		remote:    remote,
		run:       runDir(filepath.Join(common, filepath.FromSlash(runDirName))),
	}, nil
}

// switchBranch is a plan branch with where it comes from as the screen
// shows it.
type switchBranch struct {
	name, kindText string
}

// kindText is where the branch comes from, as the screen says it.
func (b planBranchRef) kindText(remote string) string {
	switch b.kind {
	case localBranch:
		return "local"
	case remoteBranch:
		return "from " + remote
	}
	return "new"
}

// implementBranch returns the branch bfc start would switch to for the
// plan, or the zero switchBranch when the plan is the Current plan. Unlike
// bfc start it does not fetch: it goes by what the clone knows. Several
// branches that carry the Short ID are bfc start's error. The prompt of p
// names it; the run of i merges into it instead.
func implementBranch(ctx context.Context, s *store.Store, v index.Plan) (switchBranch, error) {
	if cur, err := currentPlan(ctx, s); err == nil && cur.ID == v.ID {
		return switchBranch{}, nil
	}
	remote, err := syncRemote(s, "", false)
	if err != nil {
		remote = ""
	}
	b, err := planBranch(ctx, s, v, remote)
	if err != nil {
		return switchBranch{}, err
	}
	return switchBranch{name: b.name, kindText: b.kindText(remote)}, nil
}

// sessionTask is the agent Task of the session on one Task of the plan.
func (su implementSetup) sessionTask(task, dir string) agent.Task {
	return agent.Task{
		Prompt:       taskPrompt(su.plan.ShortID, task, core.TaskBranchName(su.branch.name, task), su.branch.name),
		AllowedTools: implementTools, PermissionMode: implementMode, Model: su.model, Dir: dir,
		Env: []string{runMark(su.plan.ShortID, task)},
	}
}

// Prepare implements tui.Implementer. It writes nothing.
func (im *tuiImplement) Prepare(ctx context.Context, shortID string) (tui.ImplementRun, error) {
	su, err := im.setup(ctx, shortID)
	if err != nil {
		return tui.ImplementRun{}, err
	}
	s, err := openPlans(im.cmd, forReading)
	if err != nil {
		return tui.ImplementRun{}, err
	}
	role, err := loadRole(ctx, s, roleTask)
	if err != nil {
		return tui.ImplementRun{}, err
	}
	// The runner gives the prompt through the input, where words can follow it
	// (hearing). A person who runs the line gives it as an argument.
	line := su.agent.CommandLine(role.equip(su.sessionTask("T-<n>", su.root)))
	shown := make([]string, 0, len(line))
	for _, a := range line[:len(line)-1] { // the prompt is too long to show
		shown = append(shown, shellQuote(a))
	}
	shown = append(shown, "<implementation prompt of the Task>")
	// The run may use other commands only when the settings allow them; a
	// headless run cannot ask (bfc-rw5r). Only whether the file exists is
	// checked, not what it allows.
	settings := filepath.Join(filepath.FromSlash(su.root), filepath.FromSlash(claude.SettingsPath))
	_, statErr := os.Stat(settings)
	held, err := s.BranchCheckout(ctx, su.branch.name)
	if err != nil {
		return tui.ImplementRun{}, err
	}
	return tui.ImplementRun{
		ShortID:       shortID,
		CommandLine:   strings.Join(shown, " "),
		Log:           filepath.Join(string(su.run), su.plan.ShortID, "T-<n>.log"),
		Settings:      settings,
		SettingsFound: statErr == nil,
		Branch:        su.branch.name,
		BranchKind:    su.branch.kindText,
		Worktrees:     filepath.FromSlash(su.worktrees),
		Tools:         implementTools,
		HeldBy:        filepath.FromSlash(held),
	}, nil
}

// Run implements tui.Implementer. It hands the plan to the runner (ADR
// 0037), which outlives the TUI: it starts a detached runner, or gives the
// plan to the one that is alive, and the one event says which. The Tasks'
// output is in their logs, and bfc run status lists what the runner does.
func (im *tuiImplement) Run(ctx context.Context, r tui.ImplementRun) (<-chan tui.ImplementEvent, error) {
	su, err := im.setup(ctx, r.ShortID)
	if err != nil {
		return nil, err
	}
	line, err := startRunner(im.cmd, su.run, su.plan.ShortID)
	if err != nil {
		return nil, err
	}
	out := make(chan tui.ImplementEvent, 1)
	out <- tui.ImplementEvent{Result: line}
	close(out)
	return out, nil
}

// logLine is one Event of a run in its log. At is when it was written, nil in
// the lines of an older bfc.
type logLine struct {
	At      *time.Time      `json:"at,omitempty"`
	Kind    agent.Kind      `json:"kind"`
	Text    string          `json:"text,omitempty"`
	Tool    string          `json:"tool,omitempty"`
	ToolID  string          `json:"tool_id,omitempty"`
	Input   json.RawMessage `json:"input,omitempty"`
	Session string          `json:"session,omitempty"`
	// ID and From are those of words that the Crewmate read.
	ID   string `json:"id,omitempty"`
	From string `json:"from,omitempty"`
}

// writeLogLine writes e to the log.
func writeLogLine(f *os.File, e agent.Event) {
	now := time.Now().UTC()
	writeLog(f, logLine{At: &now, Kind: e.Kind, Text: e.Text, Tool: e.Tool, ToolID: e.ToolID, Input: e.Input, Session: e.Session})
}

// writeLog writes one line; a failed write loses only that line.
func writeLog(f *os.File, l logLine) {
	data, err := json.Marshal(l)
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
