---
author:
  name: Adam Slaninka
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-27T21:40:17Z
agent: claude-code
model: opus
round: 1
verdict: blocking
head_sha: 2d0cbe4eaff7359554a16e517bb2cdde2875a0d0
base_sha: 431f31e5a9e652e671f5eeaef9c2b24c0b613ac0
plan_blob: be53d5e1adb49823a2c6535f6f8abf7470f46198
findings:
  - severity: blocking
    file: cmd/bfc/crewwork.go
    line: 111
    text: 'workQuestion checks the limit (waitAtLimit) only before waitForRoom, and neither waitForRoom, runQuestion nor session checks it again. If a question is Queued for room and another crewmate is then refused, the refused one leaves its room, so the question gets that room and starts a session before the reset. This breaks AC-9 (no crewmate starts before the reset) and, with auto resume, AC-12 (only one tries). It is the usual case on a small computer. The runner does it right: it calls holdAtLimit directly before askRoom in every pass. The question needs the same check in the loop of waitForRoom or after it, leaving the line when held. No test covers a limit that is reached while a question waits for room.'
  - severity: blocking
    file: cmd/bfc/changereview.go
    line: 508
    text: 'fix() removes review-fix.json for every end except a refusal or errHeld, also when r.allowed() returned because the context was cancelled. With auto resume the runner waits exactly there (goOn -> fix -> allowed -> waitAtLimit), for hours or days. Ctrl-C, bfc run stop or a lost lock in that time deletes the record of the refused fix session. The next run then finds no waiting fix, and freshWorktree stops with ''the review worktree has uncommitted changes: commit or discard them''. If the session had changed nothing, a new review round is spent on the unfixed branch instead. The session is lost and the plan does not end in a pull request after a resume, against AC-10. Keep the file when the context ended before the fix session finished, and test an interrupt during the wait.'
  - severity: blocking
    file: desktop/src/renderer/src/views/CrewPanel.tsx
    line: 149
    text: 'The switch says ''Goes on by itself after the limit, in every repository'', and desktop/README.md and desktop/src/shared/api.ts:50 say the same. That is false: SetAutoResume runs bfc config set, which writes .git/beforecode/config.yaml of this one clone (personalConfig in cmd/bfc/roles.go, runDir.autoResume in crewlimit.go; CONTEXT.md: ''of one clone''). A developer who trusts it leaves work in other repositories waiting for a resume that never comes. Say that it is for this clone.'
  - severity: blocking
    file: cmd/bfc/primefirstmate.go
    line: 299
    text: crewmatesAt puts every Task with t.Queued into one list and always adds waitsForRoom, whatever the reason is. While a plan is running with a Task at the limit (another Task still works, or auto resume keeps the runner alive), the First mate's context says 'T-1 waits for room on this computer', so it tells the developer the wrong reason. Use t.Queued.text() per reason. No test covers this line for the reason limit.
  - severity: advice
    file: cmd/bfc/crewsteer.go
    line: 175
    text: A Queued Task that has not begun has neither a log nor a record, so openCrew refuses it with 'this clone has no crewmate <id>', although bfc crew status lists it. The help of bfc crew steer says a queued one reads the words when it starts, and AC-9 says words are accepted at the limit. In the app noWords (desktop/src/renderer/src/lib/crew.ts:193) does not cover this case, so the session sheet offers a text box whose every message fails. Accept the words, or say that it has not begun and hide the box.
  - severity: advice
    file: cmd/bfc/crewauto_test.go
    line: 186
    text: The auto resume tests of the steps cover only the straight path from refusal to answer. None interrupts or stops the run while the Change review, its fix session or the pull request session waits, although that wait can last until a weekly reset.
  - severity: advice
    text: 'The runs of AC-16 stand only as prose in the Handoff of T-5: no reading in its Evidence and no lines of the logs. AC-16 asks for those lines in the pull request, so they must be added there. The readings of internal/room on Windows and macOS (AC-1) are also unchecked so far, and macos.yml does not run on pull requests: it has to be started by hand for this branch.'
---

The room ledger, the limit mark, resume and the app follow the plan in most paths and are widely tested. But a question already in the line for room starts a session after the limit was reached (AC-9, AC-12), and interrupting a fix session that waits with auto resume deletes the record it needs to go on (AC-10). The app and the First mate's context also state two things about the limit that are false.
