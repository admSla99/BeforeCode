---
author:
  name: Adam Slaninka
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-28T11:23:36Z
agent: claude-code
model: opus
round: 1
verdict: pass
head_sha: 423221c6bb1de8a4221c9d00ed97b357d80351b5
base_sha: 1ad85a4d7810b7ea735eeded1c85a739a9c2aa27
plan_blob: 338516934d274c4e13c2899e5cea6b4ee33c629d
findings:
  - severity: advice
    file: cmd/bfc/crewauto_test.go
    line: 845
    text: The Evidence of T-1 was recorded before commit 423221c, which changed the end of implementWork.run and added TestAnInterruptedTryIsOverBeforeTheSessionsEnd and TestAnInterruptWhileTheRunnerLooksAtItsTasks. No reading shows these two tests passing, or failing against code they should reject (without the endTry loop over line, and without the w.ctx.Err() guard around staysAtLimit). AGENTS.md asks for that failure in the Verified section of the pull request, so run both ways before opening it.
  - severity: advice
    file: cmd/bfc/implementwork.go
    line: 359
    text: When the session of the try itself runs, Trying is cleared only after runTask returned, so after the session has ended. A session that does not react to the interrupt is killed only after about 5 seconds, and until then the mark notes a try and other work may not try. The same holds for the Change review (line 1624), the pull request step and a question. AC-4 and ADR 0061 ("the try is over at once") read stricter than that. The delay is short and arguably right while the session may still answer, but the ADR should say that the try ends with its session.
---

An interrupt during a try now clears only the try and keeps the work waiting at the limit for Tasks, questions, the Change review and the pull request step, while stops, a closed plan and failures still take it out. The acceptance criteria are met in the code, and each has a test. Two pieces of advice remain: the last commit has no recorded reading, and a try whose session runs is over only when that session has ended.
