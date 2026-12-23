---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T08:57:45Z
agent: claude-code
plan: 01MAGZ6AHSH5M260P8FXG4Y6K3
pr: 311
head_sha: c11ffb6e7091ede94fc83600e95a506dd2df811c
base_sha: 9ce78bec07d079b0bc663fe5e0e7aa9d064d4fce
plan_blob: 48231c11bbeb6617cc27e66b019768038c2da52e
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: met
  AC-6: met
  AC-7: met
  AC-8: met
  AC-9: cannot-verify
out_of_scope: []
---

8 met, 0 not met, 1 could not be verified.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | The adapter fills tokens and cost per model and the turn's duration on the Result; `TestAResultHasTheUsageOfEachModel` checks them on a recorded line, with a passing reading of the adapter tests (T-1). |
| AC-2 | met | A resumed turn reads `model_usage_since_last_result` and has no usage without it; `TestAResumedTurnHasTheUsageOfThatTurnAlone` checks both, and that the turn costs less than `total_cost_usd`. |
| AC-3 | met | The Error of a failed result line gets the usage; `TestAFailedTurnHasTheUsageOfItsResultLine`. |
| AC-4 | met | The changed call sites and the doctor probes start through `usageLog.start` with their role; `TestEverySessionAppendsItsUsage` covers all ten roles and a worktree. |
| AC-5 | met | A stopped session and one without a result line get one line with `reported: false`. When bfc itself ends first, no line reaches `usage.jsonl`: the file left in `usage-open/` counts as not reported instead (ADR 0050). |
| AC-6 | met | The line has only ID, time, role, plan, Task, duration and usage; the test looks for prompt text and `@`, and for the Grill that the Plans ref does not move. |
| AC-7 | met | Write errors are ignored and the Events pass unchanged; only `bfc usage` returns a read error. The last Result or Error now reaches the caller after the session's stream has closed and the line is written. |
| AC-8 | met | `usage.go` prints per plan (with a no plan row) and per role, the unreported and unreadable counts and the list-price note; `--json` has the same sums and each session of one plan; the three `TestUsage*` tests cover it. |
| AC-9 | cannot-verify | The pull request gives the numbers of a real run (both say $0.563705), but the diff cannot show the run, the Task's claim has no Evidence reading, and the run was made before the last fixes. |

No out-of-scope changes.

The Evidence readings were recorded before the last two commits (the fixes after Change review round 1). The CI tests of the head commit were still pending when this check was made, and no tests were run for it.
