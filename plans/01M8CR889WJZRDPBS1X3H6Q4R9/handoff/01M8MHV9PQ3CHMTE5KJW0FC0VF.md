---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-11-29T21:02:18Z
agent: claude-code
task: T-3
done: true
---

TUI Grill: Skip this Question item, ctrl+x, "Question n of m open", finish confirmation that skips all open Grill Questions

## Changed
internal/tui/grill.go: Grill.Skip in the interface; GrillQuestion.Skipped; open() is now the oldest open Question; options list ends with "Skip this Question"; ctrl+x in the answer line; focus title "Question n of m open" (handled counter); finish (f / ctrl+f) with open Questions shows a confirmation listing them, enter skips all then sums up, esc goes back; skipped Questions are left out of the answered list and count; the next round's turn gets "(skipped by the author; do not ask it again)" as the answer.
internal/tui/keys.go: Skip (ctrl+x), ConfirmSkip (enter), Back (esc).
cmd/bfc/tuigrill.go: tuiGrill.Skip through writeSkip; Snapshot sets Skipped.
Tests that finished with an open Question now confirm the skip (finishSkipping helper). Golden files updated and reviewed. Commit c331927 (local).

## Acceptance criteria
AC-4: TestGrillFinishConfirmationEscGoesBack, TestGrillFinishConfirmationSkipsAll. AC-5: TestGrillSkipItemSkipsTheQuestion, TestGrillCtrlXSkipsAndTheNextRoundStarts. AC-6: same plus the "Question n of m open" checks. AC-7 (Grill part): TestGrillHidesSkippedQuestions. AC-1: TestTUIGrillSkipUnblocksThePlan (adapter, submit + approve). AC-14 partly: views fit 80x24 in the goldens.

## Tests
go build, go test ./... pass, golangci-lint pass. -race could not run locally (no cgo on this Windows machine); CI runs it.

## Left
none

## Questions
none
