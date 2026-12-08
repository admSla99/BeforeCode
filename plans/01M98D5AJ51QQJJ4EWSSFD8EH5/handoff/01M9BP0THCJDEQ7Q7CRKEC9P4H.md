---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-08T20:37:46Z
agent: claude-code
task: T-1
done: true
---

Core and storage for merged pull requests: core.MergeState, merged_prs on done, Status.MergedPRs, index schema 7, writeDone with merged pull requests.

## Changed
- internal/core/requirement.go: `core.Merges` and `core.MergeState(prs)` (merged and counted numbers, sorted; AllMerged needs at least one counted and none open; closed-unmerged not counted).
- internal/core/event.go: `Event.MergedPRs`, YAML `merged_prs`, kept only on done (`doneOnly`).
- internal/core/state.go: `Status.MergedPRs`, set from a valid done.
- internal/index/index.go: schema version 7, column `merged_prs` (JSON array).
- cmd/bfc/review.go: `writeDone(ctx, s, query, reason, skipCheck, mergedPRs []int)`; `writeEvent` takes mergedPRs. Callers in done.go and tui.go pass nil.
- Event is no longer comparable with ==; event_test.go and plan_test.go use reflect.DeepEqual.

## Acceptance criteria
- AC-6 (core part): TestMergeState covers open, only closed, none.
- AC-8 (core part): TestDeriveReportsMergedPullRequests, a done with agent stays invalid.
- AC-11: TestADoneEventCarriesMergedPullRequests, TestDeriveReportsMergedPullRequests (done without merged_prs reads as before; unknown fields are ignored by yaml).
- AC-3/AC-4/AC-5 storage part: TestWriteDoneNamesTheMergedPullRequests (cmd/bfc), TestTheIndexKeepsTheMergedPullRequestsOfADone (internal/index). The UI and sync parts are T-3 to T-5.

## Tests
go build ./..., go test ./... (all pass), golangci-lint run (no issues).

## Left
none

## Questions
none
