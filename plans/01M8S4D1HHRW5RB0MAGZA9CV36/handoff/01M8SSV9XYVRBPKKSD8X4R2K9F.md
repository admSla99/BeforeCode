---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-01T21:58:19Z
agent: claude-code
task: T-2
done: true
---

The confirmation warns that the run may use only the commands allowed in <root>/.claude/settings.json, with "(not found)" when it is missing

## Changed
internal/tui/detail.go: implementLines adds, between the log path and the pull request line, the line "Besides the tools above, it may run only the commands allowed in" and the wrapped path (styleWarn), followed by " (not found)" when SettingsFound is false. internal/tui/implement_test.go: the fake fills Settings/SettingsFound (noSettings switch); new TestImplementConfirmationWithoutSettings; goldens updated and reviewed by eye.

## Acceptance criteria
AC-1: covered by TestImplementConfirmation.
AC-2: covered by TestImplementConfirmationWithoutSettings (and TestImplementConfirmation for the found case without "(not found)").
AC-3: both goldens show the whole confirmation at 80x24 with the help line on the bottom row.
AC-5: command line and p prompt untouched; existing tests pass.

## Tests
go build ./..., go test ./... (828 passed), golangci-lint run: no issues.

## Left
none

## Questions
none
