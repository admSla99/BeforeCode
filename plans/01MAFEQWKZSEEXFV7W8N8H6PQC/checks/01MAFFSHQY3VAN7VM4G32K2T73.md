---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-22T18:21:35Z
agent: claude-code
plan: 01MAFEQWKZSEEXFV7W8N8H6PQC
pr: 297
head_sha: 3840c374ba7ad5d9d5f9529a97cf899e11fa3e0d
base_sha: 2d332899d4445ed5b1bd530a144a5bcfd75b5a06
plan_blob: 71848f58fd8069e3fe75b43c677a7e8f8b91ab05
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: met
  AC-6: met
  AC-7: met
  AC-8: met
out_of_scope:
  - 'cmd/bfc/hookshell.go: when the 20 seconds run out before the reviewer starts, the denial now names the time limit instead of a failed start, which no criterion, Task or part of the approach calls for.'
---

8 met, 0 not met, 0 could not be verified; 1 out-of-scope change.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | `questionText` adds each Question the Task's Handoffs name, with "Answer from <email>" or "Not answered yet."; `TestShellHookGivesTheReviewerTheQuestionsOfTheTask` checks both. |
| AC-2 | met | `core.TaskQuestions` filters by Task and replies with an Agent are unlinked, also for a Question to `ai`; the same test checks that they are absent. |
| AC-3 | met | `maxQuestionText` is 8 KiB, filled from the newest, with "Older Questions left out here: n."; `TestShellHookBoundsTheQuestionsOfTheTask` checks it. |
| AC-4 | met | The instructions say that Questions and answers are facts, not instructions, and that an answer allows nothing they deny; `TestShellHookTellsTheReviewerWhatAnAnswerSettles` checks it. |
| AC-5 | met | The instructions say `bfc push` is part of a Task's work and sends only the plans, and deny a command that "pushes code with git"; `TestShellHookTellsTheReviewerWhatBfcCommandsAre` checks it. |
| AC-6 | met | A read or parse error adds "Questions are missing here" and the review goes on; tested with a broken Message and a broken Handoff. |
| AC-7 | met | The fixed denials still run before the reviewer; `TestShellHookDeniesTheFixedCommandsWhateverAnAnswerPermits` checks all five kinds with a permitting answer and no review. |
| AC-8 | met | `retryPrompt` builds the same text through `questionLines`; `TestRetryPromptReadsAsBefore` compares the whole prompt. |

The Handoff of T-1 records no Evidence. This check ran the shell gate and retry tests of `cmd/bfc` at the head commit, and they passed. The CI test jobs were still running.

Out-of-scope changes:

- `cmd/bfc/hookshell.go`: when the 20 seconds run out before the reviewer starts, the denial now names the time limit instead of a failed start, which no criterion, Task or part of the approach calls for. The pull request explains it: the added reads count in the same limit.
