---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T13:48:53Z
agent: claude-code
task: T-1
done: true
---

Added bfc check run <id> [--json], pendingChecks, a check turn without CLAUDECODE and narrower checkTools.

## Changed
- cmd/bfc/checkrun.go (new): bfc check run, registered in check.go. Progress on stderr; per pull request "pull request #n: <last line>" and "  log: <path>" on stdout; "no pull request of <id> needs a plan check" when none; fails at the end with "the plan check failed for:" and one line per failed pull request with its log. --json prints [] or [{pr, log, result, error}] (result is the whole answer, error "" on success).
- cmd/bfc/tuicheck.go: pendingChecks(ctx, env, s, v) taken out of tuiChecker.Pending, which keeps its own gates and calls it.
- cmd/bfc/checkturn.go: checkTools have Bash(bfc check record:*) and Bash(bfc check find:*) instead of Bash(bfc check:*); newCheckTurn passes Unset: [CLAUDECODE] to the adapter.
- internal/agent/claude/claude.go: new Options.Unset, variables dropped from the process environment and from Env (case-insensitive on Windows). Plan step 3 said newCheckTurn drops CLAUDECODE from the env it hands the adapter; the adapter adds os.Environ, so dropping needs this option.
- Commit 5f3396e.

## Acceptance criteria
- AC-1: TestCheckRunChecksThePullRequestThatHasNoCheck.
- AC-2: TestCheckRunWithNothingToCheck (checked, no pull request, only a closed one).
- AC-3: TestCheckRunChecksThePullRequestThatHasNoCheck subtests manual and no check section.
- AC-4: TestCheckRunInsideClaudeCode; TestUnsetVariablesDoNotReachClaudeCode in internal/agent/claude.
- AC-5: TestCheckRunGoesOnAfterAFailedTurn.
- AC-6: TestCheckRunJSON.
- AC-7: TestCheckRunWithoutGh (missing, logged out).
- AC-8: TestCheckToolsCannotStartACheckRun; TestDoneOffersTheMissingCheckOnATerminal now expects Bash(bfc check record:*).
- AC-13: TestChecksAfterARunWaitForEveryTask passes unchanged.

## Tests
go build ./... (also CGO_ENABLED=0), go vet ./cmd/bfc, gofmt; go test -count=1 ./cmd/bfc -run 'Check|Done|Pending|TheDetail|TheTUI' (103 passed); go test -count=1 ./internal/agent/... passed. -race needs cgo, not available locally; CI runs it.

## Left
none. T-2 (bfc prime implement note, runPrompt) and T-3 (ADR 0031, docs) remain.

## Questions
none
