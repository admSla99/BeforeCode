---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-01T19:56:00Z
agent: claude-code
task: T-1
done: true
---

The non-interactive run has its own prompt that opens the pull request; gh pr create/view are allowed.

## Changed
- cmd/bfc/implement.go: promptBody holds the shared text; implementPrompt (p) adds the old "Do not open a pull request" sentence unchanged; runPrompt (i) asks to push, find the PR with `gh pr view`, else `gh pr create` with `Plan: <id>`, none after a Paused Task, never merge, URL as the last line. setup passes runPrompt to the agent. implementTools gains 'Bash(gh pr create:*)' and 'Bash(gh pr view:*)'.
- cmd/bfc/implement_test.go: new tests, updated command-line and run tests.
- Commit 90c4403.

## Acceptance criteria
- AC-2: covered by TestImplementPrepareShowsTheCommandAndTheLog and TestImplementRunStartsClaudeAndKeepsTheLog.
- AC-3, AC-4: covered by TestRunPromptOpensThePullRequest.
- AC-5: covered by TestImplementPromptLeavesThePullRequestToThePerson.
- AC-6: TestRunPromptOpensThePullRequest and TestImplementPromptNamesThePlanAndTheRules check no `bfc start`; no network code was added.

## Tests
go build ./..., go test ./... (825 passed), golangci-lint run (no issues).

## Left
none

## Questions
none
