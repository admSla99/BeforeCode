---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-08T21:21:33Z
agent: claude-code
task: T-4
done: true
---

The detail offers done for merged pull requests: d asks "Mark <id> done: pull requests #… merged? (enter: done, esc: cancel)" without a note, and enter writes done with merged_prs.

## Changed
- internal/tui/plans.go: ActionDoneMerged ("done (merged)", no key of its own); PlanDetail.AllMerged() (in-progress, at least one counted, all merged).
- internal/tui/detail.go: on ActionDone, when CheckProblems is empty and AllMerged, the footer asks the merge question and enter sends ActionDoneMerged with no reason. CheckProblems still take today's skip path first.
- cmd/bfc/tui.go: Review handles ActionDoneMerged: checkPerson, tuiRequireCheck, then mergedForDone reads the pull requests again through gh and writeDone(..., merged).
- cmd/bfc/tuicheck.go: mergedForDone and mergeMissing (errors "has no open or merged pull request" / "still has open pull requests: #14").

## Acceptance criteria
- AC-3: TestDoneOffersTheMergedPullRequests (tui, d + esc + enter), TestTheTUIDoneForMergedPullRequestsNamesThem (cmd/bfc, event merged_prs [12]).
- AC-6: TestTheTUIDoneForMergesRefusesUnmergedPlans (open, only closed, none), TestDoneOffersNoMergeWhileAPullRequestIsOpenOrTheCheckIsMissing.
- AC-7 (detail part): same tui test, the required-check problems path stays.
- AC-8 (detail part): TestAnAgentIsOfferedNoDoneForMerges.

## Tests
go vet, go test ./... (cmd/bfc 429 passed, internal all passed), golangci-lint no issues. -race not available locally (no cgo).

## Left
none

## Questions
none
