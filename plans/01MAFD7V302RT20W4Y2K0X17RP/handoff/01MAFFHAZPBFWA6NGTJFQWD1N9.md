---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-22T18:17:06Z
agent: claude-code
task: T-2
done: true
checks:
  - command: go test -count=2 -run ^TestWork ./cmd/bfc
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t117.646s"
  - command: go test -C C:/Users/Adam/AppData/Local/Temp/claude/56b5b34abfbe05e3/6b18af18-67d5-4380-b320-6291a995fe00/scratchpad/mut -count=1 -run ^TestWork ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestWorkStartsNoGhWhileTasksAreLeft (30.07s)
          work_test.go:261: phase = &{Name:stopped Message:The run was interrupted before it finished the plan. WaitsOn:[{Name:Ada Lovelace Email:ada@example.com}] Command:bfc run bfc-1e6t --background}
          work_test.go:264: gh ran:
              auth status
              pr list --state all --limit 100 --json number,state,headRefName,headRefOid,body
      --- FAIL: TestWorkShowsAQueuedPlan (7.33s)
          work_test.go:331: with a runner: &{Name:ready Message:Nothing works on the plan; open Tasks: 2 of 2. WaitsOn:[{Name:Ada Lovelace Email:ada@example.com}] Command:bfc run bfc-1e6t --background}
      --- FAIL: TestWorkTellsTheRunnersClaimFromOthers (6.62s)
          work_test.go:306: someone's Claim: &{Name:stopped Message:The run was interrupted before it finished the plan. WaitsOn:[{Name:Ada Lovelace Email:ada@example.com}] Command:bfc run bfc-1e6t --background}
      --- FAIL: TestWorkShowsEachTask (45.36s)
          work_test.go:204: T-2 = {taskJSON:{ID:T-2 Text:Wire the flag,
              behind the setting. State:claimed Holder:0x1703c60085c0 Agent:claude-code} Since:0x1703c65456b0 WaitsFor:[T-1]}, want claimed by an agent, waiting for nothing
      --- FAIL: TestWorkAfterTheLastTask (50.98s)
          work_test.go:241: --local started gh:
              auth status
              pr list --state all --limit 100 --json number,state,headRefName,headRefOid,body
              auth status
              pr list --state all --limit 100 --json number,state,headRefName,headRefOid,body --search bfc-1e6t
              auth status
              pr list --state all --limit 100 --json number,state,headRefName,headRefOid,body
              auth status
              pr list --state all --limit 100 --json number,state,headRefName,headRefOid,body --search bfc-1e6t
          work_test.go:244: --local: &{Name:no-pull-request Message:Every Task is completed, but no pull request is open or merged. WaitsOn:[{Name:Ada Lovelace Email:ada@example.com}] Command:bfc run bfc-1e6t --background}
      --- FAIL: TestWorkSaysWhyARunStopped (53.76s)
          work_test.go:286: completed since: &{Name:stopped Message:T-1 failed: boom WaitsOn:[{Name:Ada Lovelace Email:ada@example.com}] Command:bfc run bfc-1e6t --background}
      --- FAIL: TestWorkAsksBeforeItSaysTheRunnerWorks (57.68s)
          work_test.go:219: phase = &{Name:working Message:The runner works on the plan. WaitsOn:[] Command:}, want asking for T-1 of Ada
      --- FAIL: TestWorkShowsTheStepsAfterTheLastTask (36.62s)
          work_test.go:353: a blocking review: &{Name:merge Message:Pull request #12 is open and waits for its merge. WaitsOn:[{Name:Ada Lovelace Email:ada@example.com}] Command:}, [{Step:pull-request State:open Round:0 Verdict: Number:12}]
          work_test.go:358: a passing review: [{Step:pull-request State:open Round:0 Verdict: Number:12}]
      --- FAIL: TestWorkListsTheOpenPlansAndTheRecentlyDone (85.51s)
          work_test.go:149: plans = map[bfc-1e6t:in-progress bfc-2rjf:done bfc-3rvz:draft bfc-e5jr:in-review bfc-jd1d:approved bfc-swv3:done], want map[bfc-1e6t:in-progress bfc-3rvz:draft bfc-e5jr:in-review bfc-jd1d:approved bfc-swv3:done]
          work_test.go:160: the claimed plan: &{Name:stopped Message:The run was interrupted before it finished the plan. WaitsOn:[{Name:Ada Lovelace Email:ada@example.com}] Command:bfc run bfc-1e6t --background}
      --- FAIL: TestWorkFollowsTheRunnerThroughItsSteps (96.14s)
          work_test.go:409: timed out waiting for the Change review to be a working step
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	120.251s
      FAIL
  - command: go test -count=1 ./internal/core
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/core\t0.652s"
  - command: go test -count=1 -run '^Test(Run|Implement|Review|BlockingFindings|PullRequestWaits|AnUnreadable|Inbox|Reply)' ./cmd/bfc
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t213.656s"
---

Added bfc work with phases, Tasks and steps, and the runner's step.

## Changed
- cmd/bfc/work.go: `bfc work [--json] [--local]`. It reads the files of all plans with one ls-tree and one cat-file, because the Desktop app asks every few seconds (about 1 s in this repository).
- internal/core/phase.go: `StepsOf`; internal/core/task.go: `Task.Unfinished`.
- cmd/bfc/runstate.go, implementwork.go: optional `step` in state.json, written when the Change review and the pull request step begin.
- docs/design.md: the command, its JSON and the table of phases.

## Acceptance criteria
- AC-1: TestWorkListsTheOpenPlansAndTheRecentlyDone. AC-2: TestWorkShowsEachTask (`since` is null for an open Task: no Event gave it that state).
- AC-3: TestWorkAsksBeforeItSaysTheRunnerWorks. AC-4: TestWorkAfterTheLastTask.
- AC-5: TestWorkSaysWhyARunStopped, TestWorkTellsTheRunnersClaimFromOthers. AC-6: TestWorkShowsTheStepsAfterTheLastTask.
- AC-7: TestWorkAfterTheLastTask, TestWorkStartsNoGhWhileTasksAreLeft; every test without a runner reads a clone without its files.
- AC-13 partly (queued): TestWorkShowsAQueuedPlan. AC-14 and AC-15, the CLI part: TestWorkFollowsTheRunnerThroughItsSteps.

## Tests
The new tests twice, the older runner, review and Inbox tests once: passed. All ten new tests fail on broken code.

## Left
none; the pane is T-3.

## Questions
none
