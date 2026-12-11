---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-11T17:26:17Z
agent: claude-code
task: T-1
done: true
---

The Grill writes plan.md by itself after the summary turn; no y/n confirmation.

## Changed
internal/tui/grill.go: endTurn starts GrillTurn{TurnWritePlan, Force: snap.PlanWritten} after a normal summary turn; the confirm state, its footer line and help are removed; w in phaseEnded (only after a cancelled write turn) restarts the write turn without a question; the summary stays above "Claude is writing plan.md…". internal/tui/keys.go: Yes/No bindings removed. Tests in grill_test.go, grill_rounds_test.go, grill_skip_test.go; the fake holds only chosen turn kinds (holdKinds). Golden TestGrillAsksBeforeReplacingPlanMd removed, TestGrillEscDuringTheWriteEndsTheGrill added. Commit "Grill: write plan.md by itself after the summary".

## Acceptance criteria
AC-1: covered, TestGrillFinishWritesPlanMd, TestGrillFinishesAfterATurnWithoutAQuestion.
AC-2: covered, TestGrillFinishAdaptsAWrittenPlanMd.
AC-3: covered, TestGrillFinishWritesPlanMd.
AC-4: covered, TestGrillEscDuringTheSummaryWritesNothing, TestGrillEscDuringTheWriteEndsTheGrill, TestGrillWRestartsTheCancelledWrite, TestGrillRetriesAFailedWrite.
AC-6: covered, TestAppGrillSyncsAndReturnsOnPlanMd (no w key now).

## Tests
go build ./..., go test ./... (1027 passed), golangci-lint run (no issues). -race not run: no cgo on this Windows machine.

## Left
none; T-2 (write prompt) and T-3 (ADR, design.md) are separate Tasks.

## Questions
none
