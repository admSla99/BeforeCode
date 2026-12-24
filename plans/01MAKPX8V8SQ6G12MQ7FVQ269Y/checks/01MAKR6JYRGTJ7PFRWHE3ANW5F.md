---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-24T10:05:29Z
agent: claude-code
plan: 01MAKPX8V8SQ6G12MQ7FVQ269Y
pr: 333
head_sha: 8e65108c0d3f7c30ee4dd834ba766c0a9f4f5c93
base_sha: f0a444334e8010b594d3d4ab1491417ad1eed871
plan_blob: 10a814a9b1a54159062630968da82b4b13f55db9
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
out_of_scope: []
---

**9 met, 0 not met, 0 cannot verify.** Judged on the diff, its tests and the Task Evidence; the tests were not run again, and the CI test jobs were still pending.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | A live runner or a claimed Task stops the wake in `core.AnswerTakenUp`; `TestWakeLeavesTheAnswerOfABlockedTaskToTheRunner` checks before and after the Claim. |
| AC-2 | met | `TestWakeGoesOnWithABlockedTaskWithoutARunner` covers the one turn, the clone that did not run the plan and the other open Question. |
| AC-3 | met | A completed Task wakes only when the answer is newer than the completing Handoff; `TestWakeReadsTheLateAnswerToADeparture` checks both orders. |
| AC-4 | met | The draft rule waits for the whole round and finished rounds wake only on a draft; two Grill round wake tests check it, a skip included. |
| AC-5 | met | An answer no Handoff names still wakes (`TestWakeGoesOnWithAnAnswerNobodyWaitsFor`) and the Approval trigger is unchanged. |
| AC-6 | met | A wake without a turn saves no snapshot; the Grill round tests see the changes once and then none. |
| AC-7 | met | `checkBeside` refuses before writing, with ULID, part, first line and the `--beside` form; `TestAskRefusesTheFirstMateAnOpenQuestion` covers it. |
| AC-8 | met | `TestAskRefusesNothingElse` and `TestGrillOfTheFirstMateAsksAWholeRound` cover every case the criterion names. |
| AC-9 | met | The skill says not to repeat an open Question, the test checks the 8 kB cap, and `bfc prime firstmate` printed 7675 bytes in the pull request's worktree. |

No out-of-scope changes.
