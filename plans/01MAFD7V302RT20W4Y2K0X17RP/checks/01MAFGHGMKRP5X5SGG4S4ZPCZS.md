---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-22T18:34:41Z
agent: claude-code
plan: 01MAFD7V302RT20W4Y2K0X17RP
pr: 298
head_sha: e119805df30d59916b19648aa467f29e21b6038c
base_sha: 2d332899d4445ed5b1bd530a144a5bcfd75b5a06
plan_blob: 44f69f3eea090a2aa8bfabd067714734fcff8c78
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: met
  AC-6: met
  AC-7: met
  AC-8: met
  AC-9: met
  AC-10: met
  AC-11: met
  AC-12: met
  AC-13: met
  AC-14: met
  AC-15: met
out_of_scope: []
---

15 met, 0 not met, 0 cannot verify; no out-of-scope changes.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | `gatherPlanWork` drops closed and invalid plans and those done over 7 days ago; `PhaseOf` gives a phase only to approved and in-progress ones. `TestWorkListsTheOpenPlansAndTheRecentlyDone` checks JSON and text. |
| AC-2 | met | `TaskSince` and `Task.Unfinished` fill `since` and `waits_for`; `since` is `null` for an open Task, which no Event put in that state. `TestWorkShowsEachTask`. |
| AC-3 | met | `asking` is the first case of `PhaseOf`; `TestWorkAsksBeforeItSaysTheRunnerWorks` has a live runner on the plan. |
| AC-4 | met | `TestWorkAfterTheLastTask` checks the phase, the command, and the message when `gh` is logged out. |
| AC-5 | met | `TestWorkSaysWhyARunStopped` and `TestWorkTellsTheRunnersClaimFromOthers`. One documented exception: a leftover `running` older than the Event that completed the last Task is not called interrupted. |
| AC-6 | met | `TestWorkShowsTheStepsAfterTheLastTask` covers open, merged and a Finding on a merged one; `TestPhaseOf` has findings before merge and before merged. |
| AC-7 | met | A missing runner directory gives a zero `RunnerView`; the `gh` call log does not grow with `--local`. |
| AC-8 | met | `App.svelte` places the pane beside every view; `groupOf` has 25 cases, and opening and Copy are tested. The clipboard call is mocked in the tests. |
| AC-9 | met | `App.test.ts` covers Hide, the rail, 1399 and 1400 pixels and Escape; `TestTheTasksPaneChoiceIsKept` covers the restart. |
| AC-10 | met | The loop asks every 5 s; `TestTheLoopSeesAnotherProcessWrite` sees a write of the real `bfc` (a submit) within 10 s, and the `work` event updates the pane. |
| AC-11 | met | `checkWork` returns without the focus or the repository, and runs the full form only on a change or after `MergeInterval`; three loop tests count the calls. |
| AC-12 | met | The pane has only Hide, the rail, folding, open and Copy; a test lists its buttons. |
| AC-13 | met | `groupOf`, the folded Backlog with its count and `TestWorkShowsAQueuedPlan`. The plan is Working from the moment the runner takes it up, slightly before the first Claim. |
| AC-14 | met | The runner writes `step`; `TestWorkFollowsTheRunnerThroughItsSteps` follows a real run through both steps, and `TasksPane.test.ts` shows the rows and that they do not count. A round with the verdict `failed` reads Failed. |
| AC-15 | met | `StepsOf` lists no review that has not begun, and a `state.json` without `step` gives `reviewing` without a step; both are tested. |

The Evidence of T-1 to T-4 has only passing readings. For this check, at the head commit, the tests of `internal/core`, `TestWork*` of `cmd/bfc`, the work, pane and loop tests of the desktop service, and all 121 vitest tests passed. The app was not started in its Windows window.

CI: the **Lint job failed** on this head commit; its log was not read, so the cause is not known. Seven test jobs were still running.

No out-of-scope changes.
