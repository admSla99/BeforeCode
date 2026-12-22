---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-22T17:28:42Z
agent: claude-code
plan: 01MAEWYYA59SRVA0S0YPJHJHXN
pr: 293
head_sha: bd987488edfb95939a5ec403596eb54227bf6c1f
base_sha: 6f0dc262a35d27bc2ef9a94c3daf186dcbaef471
plan_blob: 6cd9b8c3bcda02013391a15c88a26f26976f35eb
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
out_of_scope:
  - '`finish` in cmd/bfc/implementwork.go now ends every run as failed when the branch of a completed Task is not merged, which neither the approach nor a criterion asks for.'
---

3 met, 0 not met, 0 could not be verified.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | `run` keeps one outcome per Task and drops it when the Task is taken up again or its completed branch is recovered, so `finish()` is reached. This now includes a Paused Task without a Question that a person completes by hand, the case the check of f22e16c found not met. `TestRunFinishesAfterAStoppedTaskIsCompletedInTheSameRun` and `TestRunFinishesAfterAPersonCompletesAStoppedTask` pass: state `finished`, one Change review. |
| AC-2 | met | An answered Question clears `attempted`, and taking the Task up again clears its Blocked outcome. `TestReplyWakesALiveRunnerThatStillWorksOtherTasks` now asserts `finished` and passes. |
| AC-3 | met | Another Task's completion removes only that Task's own outcome. `TestRunKeepsTheStopOfATaskWhenAnotherCompletesLater` passes: state `stopped`, naming T-1, no Change review. |

The Handoff of T-1 records no Evidence readings, so the four tests above were run for this check at bd98748 on Windows; all pass, with every subtest. They run with sync off, so they reach the pull request step but open no pull request. The full test suite, the linter and CI were not checked here.

Out-of-scope changes:

- `cmd/bfc/implementwork.go`: `finish` now ends the run as `failed` when the branch of a completed Task is not merged. No criterion and no part of the approach asks for this check, and it applies to every run. The pull request description says that it goes beyond the approach; it guards against a pull request that lacks a Task.
