---
author:
  name: Adam Slaninka
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-27T22:14:29Z
agent: claude-code
model: opus
round: 2
verdict: blocking
head_sha: caefbe5b20c6312f8f97ee1ae6b2dc004a7b2cf1
base_sha: 431f31e5a9e652e671f5eeaef9c2b24c0b613ac0
plan_blob: be53d5e1adb49823a2c6535f6f8abf7470f46198
findings:
  - severity: blocking
    file: cmd/bfc/implementwork.go
    line: 167
    text: 'run() can return while one of its Tasks holds the auto resume try, without ending it. holdAtLimit (line 289) makes a Task the one that tries before askRoom (line 298) gives it room. If another session still runs and there is no room, the Task only stands in the line with Trying set to this runner''s token, and no goroutine exists whose endTry (line 353) would clear it. If the plan is then closed, or loses its approval, or loadPlan fails, the return at lines 167-182 leaves through the deferred stayInLine only, which changes room.json and not limit.json. staysAtLimit (line 363) is not reached. The runner stays alive with the same token and takes the next plan of its queue. There holdAtLimit holds every Task, because auto resume is on and the mark is not empty, and limitMark.free is false because Trying belongs to a living process. That runner therefore polls forever, and waiting questions stand still too. bfc says that the work goes on by itself, and the Inbox has no item, until somebody runs bfc crew resume. This breaks AC-12 in the same way as the failed push did. End the try of the plan''s Tasks on every return of run(), for example in the defer at line 160, and test it: a Task that tries and waits for room, its plan closed, and a second plan or a question waiting.'
  - severity: advice
    file: cmd/bfc/crewauto_test.go
    line: 370
    text: The comment of TestATryEndsWithItsProcess names AC-14, which is about used up credits and spending caps. The test checks that nothing starts without a resume (AC-11), that the Inbox has the item (AC-15) and that one tries at a time (AC-12).
---

Both blocking findings of the previous round are fixed and have tests that fit them: a deferred endTry covers every return of finish(), and readLimit drops a try whose process is gone. The scheduler still has the same leak: a Task that holds the auto resume try while it waits for room keeps it when run() returns because the plan has no work any more or cannot be read. The living runner then blocks everything else that waits at the limit, including its own next plan.
