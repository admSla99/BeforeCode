---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-11-29T21:11:18Z
agent: claude-code
task: T-4
done: true
---

Plan detail: "g opens the Grill to answer or skip them" / "tab to the discussion to answer them", "n Grill Questions skipped", skipped marks in the Discussion tab

## Changed
internal/tui/plans.go: PlanDetail.GrillBlocking, PlanDetail.SkippedGrillQuestions, MessageRow.SkippedBy.
internal/tui/detail.go: the approval hint no longer names bfc show; dim line "n Grill Questions skipped"; Discussion head says "skipped by <name>".
cmd/bfc/tui.go: detail data from core.GrillRounds / core.IsGrillQuestion / DiscussionMessage.Skipped().
Golden TestAppDetailSaysWhyApprovalWaits updated, TestAppDetailPointsToTheGrill new. Commit on the plan branch (local).

## Acceptance criteria
AC-8: TestAppDetailPointsToTheGrill, TestAppDetailSaysWhyApprovalWaits, TestTUIAdapterDetailOfSkippedGrillQuestions (skipping unblocks: approve offered). AC-13: same. AC-3 (Discussion tab): TestAppDiscussionMarksSkippedQuestions.

## Tests
go build, go test ./... pass, golangci-lint pass.

## Left
none

## Questions
none
