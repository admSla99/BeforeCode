---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T12:24:32Z
agent: claude-code
task: T-1
done: true
---

internal/tui tests wait for syncs with waitSync; every deadline is waitLimit

## Changed
Commit 116470d. internal/tui/vscreen_test.go: new waitSync(t, f, before) next to waitFor; it polls f.syncCount() until it is greater than before and fails after waitLimit. waitSync replaces the immediate checks in TestAppApproveCallsReviewAndSyncs (app_test.go, before screen() quits) and TestAppDiscussionWriteSyncs (discussion_write_test.go), and the hand-written loops in app_test.go (TestAppSyncsOnTheInterval as waitSync(t, f, 3), the acknowledge test), aiturn_test.go, grill_test.go (TestAppGrillSyncsAndReturnsOnPlanMd) and inbox_test.go (4 loops). Fixed deadlines became waitLimit: waitEdits, waitTurns, waitReads (watch_test.go), time.After in implement_test.go, and every teatest.WithFinalTimeout (app, grill, implement, inbox, planlist tests). The negative checks (syncCount() != before, == 0) are unchanged. No test, case or golden file changed.

## Acceptance criteria
AC-1: covered. No syncCount() check for an expected sync is left outside waitSync. The -count=30 run passed without -race; -race could not run locally (no C compiler, CGO off) and is left to CI on Linux and macOS.
AC-2: covered. grep for time.Second, time.After and WithFinalTimeout in internal/tui/*_test.go finds only waitLimit and the durations that sync_test.go formats as data.

## Tests
go vet ./internal/tui ok; go build ./... ok; go test -count=30 -run 'TestAppApproveCallsReviewAndSyncs|TestAppDiscussionWriteSyncs|TestGrillFinish' ./internal/tui ok (9.5 s); go test -count=1 ./internal/tui ok (13.4 s).

## Left
none

## Questions
none
