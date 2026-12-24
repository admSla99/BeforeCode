---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-24T14:14:49Z
agent: claude-code
plan: 01MAM1BM8TNKP3F2VQQPPH7JDG
pr: 335
head_sha: de771ba0dee19bb392fbed0a879e45dfecaf147c
base_sha: 40ef0bab06bcbb1dcb9103f2d17568519bbe5cca
plan_blob: 02e4bbddec4047b2fb1f56d7ef464a5ee3c10174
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
  AC-13: cannot-verify
out_of_scope: []
---

**12 met, 0 not met, 1 cannot verify** (13 criteria). Judged from the diff at `de771ba` and the recorded Task readings; no tests were run for this check, and the CI test jobs were still running (Lint and Release config passed).

| Criterion | Status | Reason |
|---|---|---|
| AC-1 | met | `hearing` passes the words in order into the running session, `steer` answers `read` or `waiting`, and `TestSteerReachesAWorkingCrewmate` checks one process. |
| AC-2 | met | Unread words give one more turn before `beginMerge`, which shares the lock of the Task with `steer`; words left by a session that gave its Task back stay for the next one. |
| AC-3 | met | `halted` keeps Claim, session and worktree with no Handoff, and the adapter interrupts before it kills after 5 s. That the command ends rests on Claude Code obeying the interrupt (testdata README, log in the pull request): the fallback kill alone would leave it running, as the plan found. |
| AC-4 | met | The stopped mark is skipped by the scheduler and the run ends before the Change review and the pull request; `TestStopKeepsTheCrewmateUntilWordsStartItAgain` covers the restart and `bfc run`. |
| AC-5 | met | `steer` removes the mark, wakes the Task and starts or hands to the runner; tests cover resume, a session that cannot be resumed, a paused Task and both windows of the Change review. |
| AC-6 | met | `refuseWords`, `openCrew` and the empty-text check refuse with what to do instead; `TestSteerRefuses` checks that nothing is written. |
| AC-7 | met | Both commands are in the First mate's preset and gate, `crewSender` refuses every other agent, and the prompt hook records nothing in sessions `bfc` starts. |
| AC-8 | met | `wordsRule` is in the Task prompt and in each of the words, and the First mate skill sends a scope change to an edit of the plan. |
| AC-9 | met | A `words` log line has text, sender and time, `bfc crew log` prints it, and `--json` has `unread`. |
| AC-10 | met | A second result takes `model_usage_since_last_result`, `usageLine.add` sums both, and the test of a stop finds the stopped session in the usage log. |
| AC-11 | met | `unreadWords` shows each of the words once, a failure puts the text back, and the renderer and e2e tests cover the keyboard and the First mate's box. |
| AC-12 | met | The panel stays while one is stopped and names who stopped it, `PhaseStopped` waits on the author, and without `stopped_by` there is neither box nor Stop. |
| AC-13 | cannot-verify | It needs a run with the real Claude Code. The pull request has a shortened log that shows all four points, but the diff cannot show it, no Task reading records it, and the run was not repeated after the fix of the Change review. |

No out-of-scope changes.
