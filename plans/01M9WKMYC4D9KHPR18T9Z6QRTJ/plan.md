## Context

Flaky failures in the first attempt of CI runs (December 2026), and where they come from in the code on `main` (c0b9597):

- `TestAppApproveCallsReviewAndSyncs` (macOS and Windows): `internal/tui/app_test.go:350` checks `f.syncCount()` as soon as the screen shows "approve: done", but the App starts the sync asynchronously after that. `internal/tui/discussion_write_test.go:273` has the same pattern after "Message written".
- `TestGrillFinishAdaptsAWrittenPlanMd` (macOS, `-race`): `waitTurns` in `internal/tui/grill_test.go:455` waits 5 s, not `waitLimit`. Fixed deadlines of 3 or 5 s are also in `grill_test.go:662`, `app_test.go:418` and `:474`, and `watch_test.go:21`.
- `TestGrillEscCancelsTheTurn` was fixed in plan bfc-p2h4 (#196) and is not part of this plan.
- `TestReplyAndAskRunBfc` (Desktop app, macOS): "TempDir RemoveAll cleanup: directory not empty". `Service.write` (`desktop/internal/service/discussion.go:68`) and `Approve` (`approve.go:31`) start `go s.SyncNow(dir)`, and the fake bfc still writes its call log into the test's directory after the test returned. `SetSyncEmitter` lets a test see each finished sync.

Measured locally (12 cores, `go test -json`, 2026-12-14): the 424 tests of `cmd/bfc` take about 3,500 s of test time and 392 s of wall time; on the 4-core Windows runner 10 to 19 minutes. Each bfc command starts git several times (`bfc show --json` 27 times), and most tests build their starting state with bfc commands: `newPlan` is called 99 times, `draftWithPlan` 85, `claimedPlan` 40, `approvedTwoTasks` 20, `approvedPlan` 5. `copyFixture` (`cmd/bfc/fixture_test.go`) already builds a repository once per package run and gives each test its own copy; `newLocalRepo`, `newClone`, `twoClones` and the "many-plans" fixture use it. The slowest tests: `TestReplyFindsTheMessageAmongManyPlans` 162 s (writes 600 plans itself), `TestHookAnswersWithin200msWith500Plans` 151 s, `TestSyncTakesNoDoneWithoutAutoOrAMerge` 75 s (5 cases one after another), `TestDoneStartsNoCheckWithoutAYes` 52 s (3 cases one after another).

## Approach

**Flakes: wait for the condition, never for a fixed time.** In `internal/tui`, one helper `waitSync(t, f, before)` polls `f.syncCount()` until it is greater than `before` and fails after `waitLimit`; it replaces the immediate checks and the hand-written loops. Every fixed 3 or 5 s deadline in the `internal/tui` tests becomes `waitLimit`, so one value governs how patient the tests are under `-race`. Checks that a sync did *not* happen (`!= before`) stay as they are. In the Desktop app, the tests that write a Message or approve wait, through `SetSyncEmitter`, until the background syncs they started have finished before they return. No product code changes for this.

**Fixtures for plan states.** The plan-state helpers start from a fixture instead of running the bfc commands in each test. New builders in `fixture_test.go`, following `buildLocalRepo`, make the local repository with a draft "Payments" plan with `validPlan` (`draftWithPlan`), the approved plan with two Tasks (`approvedTwoTasks` when the title is "Payments" and the repository is fresh) and the same with T-1 claimed by Ada (`claimedPlan`). The builders run bfc in-process like `bfcSteps` and switch the author with `git config`, as `as` does. The helpers keep their signatures and return the copied repository, the Short ID and the ULID read from the copy, so no caller changes. A helper keeps building the state itself where a test needs something the fixture cannot give, such as two different plans in one repository or another title; every test still gets its own copy and never shares a repository with another.

**The slowest tests.** Find where the time goes in the four slowest tests (timings or `-cpuprofile`), then shorten their setup without changing what they check: cases that run one after another become parallel subtests (`t.Run` with `t.Parallel()`), and `TestReplyFindsTheMessageAmongManyPlans` starts from the many-plans fixture instead of writing 600 plans itself, if its check (finding a Message among more plans than fit on one Windows command line) still holds. The same applies to other tests that build a repository per case in a loop.

**Measure.** Before the first change and after the last, run `go test -count=1 -json ./cmd/bfc` locally on the same machine with nothing else running, and put the wall time, the sum of test time and the slowest ten tests of both runs in the pull request.

## Affected areas

- `internal/tui`: `app_test.go`, `discussion_write_test.go`, `grill_test.go`, `aiturn_test.go`, `inbox_test.go`, `watch_test.go`, and a helper next to `waitFor` in `vscreen_test.go`.
- `desktop/internal/service`: `discussion_test.go`, `approve_test.go`.
- `cmd/bfc`: `fixture_test.go` and the plan-state helpers in `review_test.go`, `claim_test.go`, `handoff_test.go`, `hook_test.go`; `ask_test.go`, `autodone_test.go`, `checkturn_test.go` and other tests with sequential cases.
- `CLAUDE.md`, Workflow step 3: one sentence that plan-state helpers start from fixtures.

## Out of scope

- The CI workflows (plan bfc-0wnw).
- Product code, including fewer git calls per bfc command or remembering git's path in `store.Store`.
- Removing a test, a case or an assertion, or loosening what a test checks; `waitLimit` itself.
- `TestGrillEscCancelsTheTurn` and `TestGrillEscBeforeTheQuestionIsRecorded`.
- `internal/store`, `internal/index` and `e2e` tests.

## Tasks

- T-1: Fix the timing flakes in `internal/tui`: add `waitSync`, use it at `app_test.go:350`, `discussion_write_test.go:273` and in the hand-written sync loops, and make every fixed deadline `waitLimit`.
- T-2: Make the Desktop app's write and approve tests wait for their background syncs before they return.
- T-3: Measure the baseline, then add the plan-state fixtures and move `draftWithPlan`, `approvedTwoTasks`, `claimedPlan` and `approvedPlan` onto them.
- T-4: Shorten the four slowest tests and the other tests that build a repository per case in a loop; measure again and put both measurements in the pull request.

## Acceptance criteria

- AC-1: `go test -race -count=30 -run 'TestAppApproveCallsReviewAndSyncs|TestAppDiscussionWriteSyncs|TestGrillFinish' ./internal/tui` passes, and no test in `internal/tui` checks `syncCount()` for a sync that should have happened without waiting through `waitSync`.
- AC-2: No test in `internal/tui` has a deadline other than `waitLimit`.
- AC-3: `go test -race -count=30 -run 'TestReplyAndAskRunBfc|TestApprove' ./internal/service` (in `desktop/`) passes.
- AC-4: `draftWithPlan`, `approvedTwoTasks` (for "Payments" in a fresh repository), `claimedPlan` and `approvedPlan` copy a fixture and run no bfc command to build their state; their signatures are unchanged.
- AC-5: `TestSyncTakesNoDoneWithoutAutoOrAMerge` and `TestDoneStartsNoCheckWithoutAYes` run their cases as parallel subtests, with the same cases and checks.
- AC-6: In the measurement in the pull request, the sum of test time of `cmd/bfc` is at least 30% lower than the baseline and no top-level test of `cmd/bfc` takes more than 60 s.
- AC-7: The number of top-level tests and subtests in `cmd/bfc`, `internal/tui` and `desktop/internal/service` is the same as before, apart from cases that became subtests, and `go test -count=1 ./...` and `golangci-lint run` pass.
