---
title: "Steadier and faster tests: fix the timing flakes, share plan-state fixtures, split the slowest tests"
labels: [test]
---

## Problem

About one CI run in ten needs a manual re-run because a test fails at random, mostly on macOS under `-race`. In the `internal/tui` tests the Grill and App tests assume timings: some check the sync count right after the screen changes, although the sync runs asynchronously, and `waitTurns` waits 5 seconds instead of `waitLimit`. In the Desktop app `TestReplyAndAskRunBfc` failed with "TempDir RemoveAll cleanup: directory not empty", because the background sync still writes into the test's directory.

The `cmd/bfc` tests are also the longest part of CI on every system: 424 tests, about 3,500 seconds of test time locally. Most of them first build the same plan state with a series of bfc commands, each starting git several times: `newPlan` is called 99 times, `draftWithPlan` 85, `claimedPlan` 40, `approvedTwoTasks` 20. A few tests take far longer than the rest: `TestReplyFindsTheMessageAmongManyPlans` 162 s, `TestHookAnswersWithin200msWith500Plans` 151 s, `TestSyncTakesNoDoneWithoutAutoOrAMerge` 75 s and `TestDoneStartsNoCheckWithoutAYes` 52 s, the last two running their cases one after another.

## Who it is for

The maintainer and agents whose pull requests and `main` runs fail for no fault of their change, or wait for slow tests.

## How we know it worked

The known flaky tests pass every time when run many times in a row with `-race`. The `cmd/bfc` tests check the same behaviour as before but take clearly less time, measured before and after on the same machine.

## Out of scope

The CI workflows (a separate plan); product code, such as fewer git calls per bfc command; removing tests or weakening what they check.
