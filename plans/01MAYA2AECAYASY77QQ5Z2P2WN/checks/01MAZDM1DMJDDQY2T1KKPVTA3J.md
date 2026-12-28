---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-28T22:51:29Z
agent: claude-code
plan: 01MAYA2AECAYASY77QQ5Z2P2WN
pr: 354
head_sha: afaf0cb9f7a87216ade15408abef80d078e2f74f
base_sha: 5c3335ba9cb76e506024d32470acbbe676ace17d
plan_blob: 647750981a0370a247d3a510089974f63b35ee4f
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
  AC-16: met
out_of_scope: []
---

**16 met, 0 not met, 0 cannot verify**, judged from the diff and code; no test was run and GitHub reports no CI checks for this head.

| AC | Status | Reason |
| --- | --- | --- |
| AC-1 | met | A handed-over plan starts in its own goroutine and the mutex is free during sessions; `TestRunnerWorksPlansSideBySide` holds T-1 of A. |
| AC-2 | met | The same test holds A in its Change review and in its pull request session while B finishes. |
| AC-3 | met | `first()` picks the plan with the fewest at work; case `fewest at work`. |
| AC-4 | met | Among equals the earliest in the line wins; case `equals: who waits longest`. |
| AC-5 | met | Questions are still taken first; case `a question first`. |
| AC-6 | met | Reviewer, fix and pull request sessions go through `waitForStep`, `PhaseOf` shows Queued, and they start by themselves; `TestTheStepsOfTheRunnerWaitForRoom`. |
| AC-7 | met | A step is held at work in the room ledger; the same test refuses a Task beside it with room for one. |
| AC-8 | met | A waiting step starts when nothing works although the reading finds no room; same test. |
| AC-9 | met | Each plan has its own stop context; `TestRunStopOfOnePlanLeavesTheOther`. |
| AC-10 | met | Failures are collected per plan; `TestRunFailureOfOnePlanLeavesTheOther`. |
| AC-11 | met | Each plan has its own branch, review and pull request and nothing holds one back; the test does not check merge history. |
| AC-12 | met | A new runner takes plans that are running, interrupted or queued and resumes Claims; `TestNewRunnerGoesOnWithThePlansOfTheLast` (kill simulated). See the note on a narrow window. |
| AC-13 | met | `state.json` marks interrupted plans and they are taken up again; tested at a Task, and the step paths return the context error in code. |
| AC-14 | met | A stop writes a state without `interrupted` and removes the plan from the queue; `TestNewRunnerLeavesTheStoppedPlans`. |
| AC-15 | met | `planLines` and `planError` put the Short ID on each line of a plan. |
| AC-16 | met | ADR 0062, `docs/design.md`, `CONTEXT.md` and `AGENTS.md` are updated. |

No out-of-scope changes found, with a limit: the plan's `## Out of scope`, approach and Task list, and most Evidence, were cut from `bfc prime check` and `bfc show` was not permitted, so changes were compared with the acceptance criteria only.

Note on AC-12 (also named in the pull request): a plan is taken off the queue before its state says `running`, and it can wait on the shared mutex in between; a runner killed then forgets a queued or handed-over plan.
