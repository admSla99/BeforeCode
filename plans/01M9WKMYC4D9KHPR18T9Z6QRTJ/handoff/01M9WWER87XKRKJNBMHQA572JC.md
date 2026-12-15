---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T12:57:19Z
agent: claude-code
task: T-4
done: false
---

Slowest tests shortened and measured; paused because two tests stay over 60 s (AC-6), Question 01M9WWECXXEN04700TBRSDEXAN

## Changed
Commit 9e6a8dc. Parallel subtests: TestSyncTakesNoDoneWithoutAutoOrAMerge (5 cases), TestDoneStartsNoCheckWithoutAYes (3), TestWithoutGhNoMergeIsShown (2; the only other test that built a repository per case in a loop), same cases and checks. fixture_test.go: writeManyFiles (hash-object --stdin-paths, update-index --index-info, write-tree, commit-tree, update-ref) for hundreds of plans; buildManyPlans uses it and ends with repack -a -d and prune-packed. TestReplyFindsTheMessageAmongManyPlans starts from the many-plans fixture and adds 101 plans (601 besides its own, as before). newPlan searches the plan directories newest first.

## Acceptance criteria
AC-5: covered.
AC-6: partly. Measured with go test -count=1 -json ./cmd/bfc on this machine (12 cores). Baseline: wall 327 s, sum 3154 s; slowest TestHookAnswersWithin200msWith500Plans 178.0, TestReplyFindsTheMessageAmongManyPlans 133.5, TestSyncTakesNoDoneWithoutAutoOrAMerge 67.8, TestTheTUIDoneForMergesRefusesUnmergedPlans 42.3, TestDoneStartsNoCheckWithoutAYes 37.8, TestShowJSONActionsMatchTheTUI 37.6, TestShowJSONListsRefs 34.2, TestARequiredCheckSkipsClosedPullRequestsAndPlansWithout 29.9, TestPrimeThreadStaysWithinTheLimit 29.1, TestReadyListsTheOpenTasks 28.9. Now: wall 188 s, sum 1882 s (−40 %); slowest TestHookAnswersWithin200msWith500Plans 80.6, TestReplyFindsTheMessageAmongManyPlans 74.9, TestShowJSONListsRefs 30.4, TestTheTUIDoneForMergesRefusesUnmergedPlans 28.6, TestShowJSONActionsMatchTheTUI 27.8, TestPrimeThreadStaysWithinTheLimit 23.7, TestClaimsFromTwoClonesAgreeAfterSync 17.9, TestARequiredCheckHoldsBackDone 17.6, TestInboxEmptiesWhenFindingsAreSettled 16.8, TestTheTUISyncMarksAMergedPlanDone 16.0. The two many-plan tests stay over 60 s: their remaining time is internal/index reading each new plan with three git commands (product code, out of scope).
AC-7: cmd/bfc 424 top-level tests, 48 subtests (38 + the 10 cases that became subtests). go test -count=1 ./... and golangci-lint run were not run locally (CLAUDE.md leaves them to CI).

## Tests
go vet ./cmd/bfc ok; go build ./... ok; go test -count=1 -json ./cmd/bfc pass.

## Left
The decision on AC-6 (Question 01M9WWECXXEN04700TBRSDEXAN). Then: pull request with both measurements (above) and the line Plan: bfc-d9kh; check its CI (golangci-lint, -race).

## Questions
01M9WWECXXEN04700TBRSDEXAN: accept the two many-plan tests over 60 s, or widen the plan to fewer git calls in index.Update?
