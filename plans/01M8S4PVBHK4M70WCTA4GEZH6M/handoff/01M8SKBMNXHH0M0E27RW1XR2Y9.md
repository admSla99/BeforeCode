---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-01T20:04:55Z
agent: claude-code
task: T-2
done: true
---

The confirmation after i says the run opens a pull request; the implement-task skill opens one the request already asked for.

## Changed
- internal/tui/detail.go: the confirmation adds "When every Task is done, it opens a pull request." before "(enter: start, esc: cancel)"; no choice added.
- internal/tui/testdata/TestImplementConfirmation.golden regenerated and reviewed (fits 80x24).
- .beforecode/skills/implement-task/SKILL.md (embedded in bfc): "After the last Task" opens the PR without asking again when the request already asked for it (push, `gh pr view`, open only when none); otherwise offers it as before.
- Commit 42d1db5.

## Acceptance criteria
- AC-1: covered by TestImplementConfirmation (text assertion and golden); Enter/Esc behaviour unchanged (TestImplementRunsInTheBackground, same test's esc step).
- AC-7: covered by TestPrimeImplementOpensAPullRequestAlreadyAskedFor; TestEmbeddedSkillsMatchTheRepository still passes.

## Tests
go build ./..., go test ./... (826 passed), golangci-lint run (no issues). go test -race could not run here (Windows without cgo); CI runs it on Linux and macOS.

## Left
none

## Questions
none
