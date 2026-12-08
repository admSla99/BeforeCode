---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-08T21:09:24Z
agent: claude-code
task: T-3
done: true
---

Merges are read through gh and shown: one repository-wide gh pr list for the plan list (cached 2 min per Plans ref tip), the merged pull requests in the detail status bar, and Merged:/Done: lines in bfc show and --json.

## Changed
- cmd/bfc/pullrequests.go: repoPullRequests (gh auth status + one gh pr list --state all --limit 100, matched by core.PullRequestPlan).
- cmd/bfc/tuicheck.go: mergeCache (one entry per tip, checkCacheFor); checkCache now keeps the pull requests too (read returns prs and problems); detailMerges fills PlanDetail.MergedPRs/CountedPRs (in-progress from gh, done from Status.MergedPRs).
- cmd/bfc/done.go: checkProblems split into planGhState and readPlanPullRequests.
- cmd/bfc/tui.go: Load runs the repo-wide list only when a plan is in-progress, errors silent; rows get MergedPRs/CountedPRs counts. Detail calls detailMerges for everyone (also agents).
- cmd/bfc/show.go: showMerges; "Merged:     #12" (or "#12 (1 of 2 pull requests)") for in-progress, "Done:       finished because pull requests #12, #14 were merged" for done; JSON merged_prs and counted_prs.
- internal/tui: PlanRow.MergedPRs/CountedPRs (ints), PlanDetail.MergedPRs/CountedPRs; list shows "merged" or "1/2 merged" after the Short ID; detail status bar "#12 merged", "#12 merged (1/2)" or "finished: #12, #14 merged". Positional PlanRow test literals turned into keyed ones. New golden files.
- Tests: cmd/bfc TestMain and e2e TestMain set BFC_GH to a missing file, so no test runs the real gh (the detail and bfc show of in-progress plans now read gh). TestTheDetailCarriesThePlanCheck no longer asserts that the detail starts no gh without a check section.

## Acceptance criteria
- AC-1: TestPlanListMarksMergedPlans, TestTheDetailNamesTheMergedPullRequests (tui); TestThePlanListReadsMergesWithOneGhPrList, TestThePlanListCountsOnlyOpenAndMergedPullRequests, TestTheDetailAndShowNameTheMergedPullRequests (cmd/bfc).
- AC-2: TestThePlanListReadsMergesWithOneGhPrList (one pr list for two loads at one tip, a new one after a new tip, no --search/--head).
- AC-5: TestShowSaysAPlanWasFinishedByItsMerge (text and JSON, no gh).
- AC-9 (list, detail, show): TestWithoutGhNoMergeIsShown.
- AC-12 partly: only gh auth status and gh pr list are used here; tests use fakegh.

## Tests
go build, go vet, go test ./... all pass; golangci-lint no issues. go test -race not run locally (no cgo on this Windows machine); CI runs it.

## Left
none

## Questions
none
