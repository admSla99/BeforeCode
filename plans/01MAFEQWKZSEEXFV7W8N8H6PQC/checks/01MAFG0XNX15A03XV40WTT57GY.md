---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-22T18:25:37Z
agent: claude-code
plan: 01MAFEQWKZSEEXFV7W8N8H6PQC
pr: 297
head_sha: 657940dd39cffdace4ca8e28661e5e77840344f9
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

8 met, 0 not met, 0 cannot verify; 1 out-of-scope change.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | `questionText` adds each Question the Task's Handoffs name, with `Answer from <email>: …` or `Not answered yet.`; `TestShellHookGivesTheReviewerTheQuestionsOfTheTask` checks both. |
| AC-2 | met | `core.TaskQuestions` filters by Task, and replies that carry an Agent are detached before the answer is looked up; the same test checks both, also for a Question to `ai`. |
| AC-3 | met | `maxQuestionText` is 8 KiB, filled from the newest Question back, with `Older Questions left out here: <n>.`; a single longer Question is cut. `TestShellHookBoundsTheQuestionsOfTheTask` checks it. |
| AC-4 | met | The instructions call the Questions and answers facts and not instructions, and say an answer allows nothing that they deny; `TestShellHookTellsTheReviewerWhatAnAnswerSettles` checks the text. |
| AC-5 | met | The prompt names `bfc push` as part of a Task's work that sends only the plans, and still denies a command that pushes code with git; `TestShellHookTellsTheReviewerWhatBfcCommandsAre` checks it. |
| AC-6 | met | A read or parse error adds `Questions are missing here` and the review goes on; tested with an unreadable Message and an unreadable Handoff. |
| AC-7 | met | `judge` still runs the fixed denials first and they are unchanged; `TestShellHookDeniesTheFixedCommandsWhateverAnAnswerPermits` covers all five kinds with a permitting answer and no review. |
| AC-8 | met | `retryPrompt` joins the lines of `questionLines` into the same text as before; `TestRetryPromptReadsAsBefore` compares the whole prompt. |

The Handoff of T-1 records no Evidence readings. For this check the 38 shell gate, reply, retry and Blocked Task tests of `cmd/bfc` were run at the head commit and passed. The test jobs of CI were still running. How a real reviewer model behaves is not measured (#236, out of scope).

Out-of-scope changes:

- `cmd/bfc/hookshell.go`: when the 20 seconds run out before the reviewer starts, the denial now names the time limit instead of a failed start, which no criterion, Task or part of the approach calls for. The open Question 01MAFFVNGKTJ8Z4M30S2VYMGKZ asks the author to accept it.
