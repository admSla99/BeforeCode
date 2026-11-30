---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-11-30T21:57:14Z
agent: claude-code
task: T-2
done: true
---

The implementation prompt and the non-interactive run of Claude Code on the Current plan, with its log, behind a tui.Implementer.

## Changed
- internal/tui/implement.go (new, types only): Implementer {Prompt, Prepare, Run}, ImplementRun {ShortID, CommandLine, Log}, ImplementEvent {Result, Err}. T-3 wires it into tui.Options and the tasks tab.
- internal/agent/claude/claude.go: Agent.CommandLine(task) returns the command and the arguments Run starts.
- cmd/bfc/implement.go (new): implementPrompt(shortID); tuiImplement: Prepare checks core.CheckImplement (Current plan via currentPlan, person via insideAgent), builds the command line for the confirmation (shell-quoted, the prompt shown as <implementation prompt>) and the log path <git dir>/beforecode/implement/<plan ULID>-<ULID>.log, writing nothing; Run checks again, starts claude with --permission-mode acceptEdits and --allowedTools Bash(bfc:*) Bash(git:*) in the repository root, writes each Event as a JSON line to the log and sends one ImplementEvent at the end (the result text, or the first error).
- Commit on the branch after 8223881.

## Acceptance criteria
- AC-4: covered by TestImplementPromptNamesThePlanAndTheRules.
- AC-6: partly; the command line and log path by TestImplementPrepareShowsTheCommandAndTheLog, the run in the root by TestImplementRunStartsClaudeAndKeepsTheLog. The confirmation screen is T-3.
- AC-7: partly; the result and the error reach the TUI (TestImplementRunStartsClaudeAndKeepsTheLog, TestImplementRunReportsAFailure). The screen is T-3.
- AC-8: covered by TestImplementRunStartsClaudeAndKeepsTheLog (log lines, unchanged git status).
- AC-2: partly; Prepare refuses without the Current plan (naming bfc start) and inside an agent (TestImplementPrepareRefuses).

## Tests
go build ./..., go test ./... (811 passed), golangci-lint run: no issues.

## Left
none

## Questions
none
