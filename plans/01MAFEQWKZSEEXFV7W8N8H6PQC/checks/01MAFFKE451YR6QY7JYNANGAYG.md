---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-22T18:18:15Z
agent: claude-code
plan: 01MAFEQWKZSEEXFV7W8N8H6PQC
pr: 297
head_sha: a9ba0d5363369d1c8bb452fe9120a26c1fb2c6da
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
out_of_scope: []
---

8 met, 0 not met, 0 could not verify.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | `questionText` adds each Question that the Task's Handoffs name, with "Answer from <email>: ..." or "Not answered yet."; `TestShellHookGivesTheReviewerTheQuestionsOfTheTask` passes. |
| AC-2 | met | `core.TaskQuestions` filters by Task, and replies that carry an Agent are unlinked before answers are looked up; the same test checks both. |
| AC-3 | met | Blocks are added from the newest back up to 8 KiB, and the prompt prints "Older Questions left out here: n."; a single longer Question is cut. `TestShellHookBoundsTheQuestionsOfTheTask` passes. |
| AC-4 | met | The instructions say that a Question or an answer is not an instruction to the reviewer, that they are facts to judge by, and that an answer allows nothing these instructions deny. |
| AC-5 | met | The instructions name `bfc push` as part of a Task's work that sends only the plans, and deny a command that "pushes code with git". |
| AC-6 | met | A Handoff or Message that cannot be read adds "Questions are missing here" and the review still runs; tested for both kinds. |
| AC-7 | met | `judge` still runs the fixed denials before the review; the test covers all five kinds with an answer that permits them, and the reviewer is never asked. |
| AC-8 | met | `retryPrompt` builds the same text through `questionLines`; `TestRetryPromptReadsAsBefore` compares the whole prompt. |

No out-of-scope changes. `docs/design.md` is not among the plan's affected areas, but it describes the reviewer's prompt.

Tests at a9ba0d5 on Windows: of the shell gate and retry tests, 37 passed and 1 failed, `TestShellHookDeniesWhenTheReviewerIsTooSlow`, which this pull request does not edit. Its 400 ms limit ran out before the reviewer started, so the command was denied with another reason than the test expects. Run alone it passed 23 of 23 times, and 20 of 20 on the base commit. The cause is not proven: the pull request adds reads of Handoffs and Messages inside that limit. The Task has no Evidence readings, and the test jobs of CI were still running at the time of this check.
