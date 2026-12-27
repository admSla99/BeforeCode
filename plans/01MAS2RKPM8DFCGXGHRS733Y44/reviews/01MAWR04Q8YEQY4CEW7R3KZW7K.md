---
author:
  name: Adam Slaninka
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-27T21:55:08Z
agent: claude-code
model: opus
round: 1
verdict: blocking
head_sha: 0c4be37dfd6ea3224775aab9cb0587e446c0d7e0
base_sha: 431f31e5a9e652e671f5eeaef9c2b24c0b613ac0
plan_blob: be53d5e1adb49823a2c6535f6f8abf7470f46198
findings:
  - severity: blocking
    file: cmd/bfc/implementwork.go
    line: 1520
    text: 'finish() can return while the pull request step holds the auto resume try, without calling endTry. stepAtLimit (line 1516) may make <Short ID>/pull-request the one that tries. If PushBranch then fails (line 1520, for example offline), it returns with Trying still set; so does an interrupt after the session (line 1531). Only line 1541 clears it. changeReview does it right: it calls endTry before its switch on every end after run.run(). After a failed push the runner stays alive with the same token and goes on with the next plan in its queue. limitMark.free then sees a living trier, so nothing else ever tries: the Tasks of the next plan and all waiting questions stand still for as long as that runner lives, and that runner itself waits for them. Meanwhile bfc says that they go on by themselves, and the Inbox has no item. This breaks AC-12. End the try on every return of finish, for example with a defer, and test a failed push during a try with a second plan or a question waiting.'
  - severity: blocking
    file: cmd/bfc/crewlimit.go
    line: 104
    text: 'limitMark.tries compares only the ID, not whether the process in Trying is alive, so a try outlives a runner or question process that was killed, or a computer that restarted, during it. Only free() and runDir.waiting() check that. (1) limitOf (line 329) and limitLine (line 278) leave the dead trier out. If it is the only one that waits, `limit` is null: no item in bfc inbox, and no card, Resume button or switch in the app, although the crewmate still shows as Queued at the limit. ADR 0061 decision 17 says such work ''stands in the Inbox again'' (AC-15). (2) holds() (line 110) lets the same ID start in a new process without taking over the try. With auto resume another one then sees the dead token in free() and tries too, so two sessions try at once (AC-12). With auto resume off, bfc run starts the Task without a resume (AC-11). (3) For a question, waiting() still says Queued, so when auto resume is switched on again its new process gets through holdAtLimit, runQuestion returns at once because the state is not working (crewwork.go:138), and the deferred endTry takes it out of the mark: the question is dropped without a session. Treat a Trying whose process is gone as none wherever the mark is read, and test a mark with a dead token. TestOneTriesAtATime checks only free() for it.'
  - severity: advice
    file: cmd/bfc/crewauto_test.go
    line: 315
    text: 'The plan has no recorded reading for the last commit 0c4be37: neither a passing run of TestAFixIsInterruptedBeforeItBegins nor its failure against the code before the fix. AGENTS.md asks for that failure in the Verified section of the pull request.'
---

Room, the limit mark, manual resume, credits and the app follow the plan, and the fixes of rounds 1 and 2 hold. But the auto resume try (`Trying` in limit.json) is not ended on two exits of the pull request step, and most of the code still honours it after its process died. In those cases work that is said to go on by itself can wait forever, waiting work disappears from the Inbox and the app, or two sessions try at once (AC-11, AC-12, AC-15, ADR 0061 decision 17).
