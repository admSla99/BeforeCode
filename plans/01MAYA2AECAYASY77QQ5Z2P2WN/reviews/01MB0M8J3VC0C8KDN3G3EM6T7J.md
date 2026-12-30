---
author:
  name: Adam Slaninka
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-29T10:06:47Z
agent: claude-code
model: opus
round: 1
verdict: blocking
head_sha: 1dfedfe6310f1f8372845690b482194f89a4986c
base_sha: 5c3335ba9cb76e506024d32470acbbe676ace17d
plan_blob: 647750981a0370a247d3a510089974f63b35ee4f
findings:
  - severity: blocking
    file: cmd/bfc/run.go
    line: 578
    text: AC-14 does not hold when the push of the Handoff fails. With no runner alive, runStop has already cleared the stop request (line 565) and taken the plan off the queue. It then calls handoffAndShare for each claimed Task. That writes the Handoff in the clone, then returns an error when the push fails, for example when the computer woke from sleep without network, which is a crash case the plan names. runStop returns that error at once, so writeState with runStopped (line 587) is never reached. state.json keeps running or interrupted, and further claimed Tasks are not released. Before this change a stale running state had no effect. Now unfinished() takes it up, so the next bfc run for another plan, once online, claims the Paused Task again and works a plan the person stopped. The error only says that the Handoff is not shared and to run bfc push. When no runner is alive, write the stopped state before the Handoffs, or collect the errors and write it anyway. Add a dead-runner case with a failing remote to TestNewRunnerLeavesTheStoppedPlans.
  - severity: advice
    file: cmd/bfc/run.go
    line: 478
    text: When useLog fails, runPlan returns after the state running was written and writes no final state. The runner lives on for its other plans, so bfc work and bfc run status keep saying that this failed plan runs. bfc run stop on it waits its full 30 seconds for a request that nobody clears, and the next runner takes the plan up as unfinished. Write runFailed with the error before returning, as the setup failure above does.
  - severity: advice
    file: cmd/bfc/runplans_test.go
    line: 289
    text: 'The tests added after the last Handoff have no recorded reading, neither a pass nor a failure against code they should reject: TestAReadingOfAStepHoldsNoOtherPlanUp, TestAPlanOffTheQueueSaysRunning, TestAPullRequestStepStoppedWhileItGetsRoomGivesItBack and TestAStepOfARunnerThatLostItsLockWritesNoState. AGENTS.md asks for that failure in the Verified section of the pull request, so run each once against the reverted fix and put the output there.'
---

The dispatcher, the shared mutex, the turns for room, the steps that take room and the resume after a crash do what the criteria say as far as reading shows, and the findings of the earlier rounds are fixed. One path breaks AC-14: when the runner has died and the Handoff cannot be pushed, bfc run stop returns before it writes the state stopped, so the next runner for any plan goes on with the stopped plan. No test was run in this review.
