---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T12:42:48Z
agent: claude-code
task: T-3
done: true
---

Baseline measured; draftWithPlan, approvedTwoTasks, claimedPlan and approvedPlan start from fixtures

## Changed
Commit 11497b3. cmd/bfc/fixture_test.go: fixtureDir (split from copyFixture); plan-state builders buildDraft, buildApprovedTwoTasks, buildClaimed, buildApproved, each on a copy of the local fixture (or of another plan-state fixture), with the file plan ("<short> <ulid>") next to repo; copyPlanFixture and fetchPlanFixture. draftWithPlan, claimedPlan, approvedPlan copy their fixture; approvedTwoTasks for "Payments" fetches the fixture's plans ref into dir without force (a fast-forward only when dir is still the fresh newLocalRepo; otherwise it builds the plan itself, as for other titles). Signatures unchanged. A test that set variables with setEnv (only TestTUIAdapterLoadsThePlansLikeBfcList, which sets the commit time with clock) still builds the state itself (hasEnv in review_test.go). bfcRun now uses noConfigDir like bfcIn. CLAUDE.md Workflow step 3: one sentence on the plan-state fixtures.

## Acceptance criteria
AC-4: covered; the four helpers copy or fetch a fixture and run no bfc command, apart from the fallbacks above, which plan.md allows.
AC-6: partly. Baseline before any change (12 cores, go test -count=1 -json ./cmd/bfc): wall 327 s (package 326.5 s), sum of test time 3154 s, 424 top-level tests, 38 subtests. Slowest: TestHookAnswersWithin200msWith500Plans 178.0, TestReplyFindsTheMessageAmongManyPlans 133.5, TestSyncTakesNoDoneWithoutAutoOrAMerge 67.8, TestTheTUIDoneForMergesRefusesUnmergedPlans 42.3, TestDoneStartsNoCheckWithoutAYes 37.8, TestShowJSONActionsMatchTheTUI 37.6, TestShowJSONListsRefs 34.2, TestARequiredCheckSkipsClosedPullRequestsAndPlansWithout 29.9, TestPrimeThreadStaysWithinTheLimit 29.1, TestReadyListsTheOpenTasks 28.9. After T-3: wall 239 s, sum 1952 s, 424 top-level, 38 subtests; slowest TestHookAnswersWithin200msWith500Plans 97.5, TestReplyFindsTheMessageAmongManyPlans 63.5, TestSyncTakesNoDoneWithoutAutoOrAMerge 42.1. T-4 still has to bring every test under 60 s.
AC-7: test counts unchanged for cmd/bfc (424/38).

## Tests
go vet ./cmd/bfc ok; go build ./... ok; go test -count=1 -json ./cmd/bfc pass.

## Left
none for T-3

## Questions
none
