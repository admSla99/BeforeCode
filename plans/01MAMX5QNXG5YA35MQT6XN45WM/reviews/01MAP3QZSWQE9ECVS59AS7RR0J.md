---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-25T08:05:42Z
agent: claude-code
model: opus
round: 1
verdict: blocking
head_sha: 1f6da2f64abf63dd03c2917e8920c8fcc9cfc15a
base_sha: d09e8dd738a63c44926f72362579ccacb9cd8530
plan_blob: e2f0f283af5f8394317a2d7b22bd47c8a63faf93
findings:
  - severity: blocking
    file: desktop/src/main/crew.ts
    line: 100
    text: 'A stuck crewmate can be left waiting with nobody woken (AC-7, AC-13, and AC-4''s one turn). `news()` counts any newest report `stuck` or `decision` whatever the crewmate''s state, and `bfc crew status` already gives that report while the crewmate is `working` (cmd/bfc/crew.go:343; TestOnlyACrewmateReports pins this). `T-<n>.stuck.json` is written only after the session has ended (cmd/bfc/implementwork.go:849), and the Task prompt asks the session for a closing summary, so the gap can last seconds while the app looks every 5 seconds. A wake in that gap runs `gatherReports` without the mark: the report wakes the First mate, but with `waits` false and the text "Nothing to do: it went on." (cmd/bfc/crewwake.go:63-72). A steer in that turn is refused as "not stuck", `blockUnhelped` skips the report (crewwake.go:115), and the snapshot saves it as told. When the mark appears, the report ID is the same and already in the app''s `told` set, so no wake is queued. The crewmate stays stuck and out of the Inbox until an unrelated wake or a reopening. Fix it on both sides: do not tell or record a `stuck` or `decision` report in `gatherReports` while its Task is still claimed under that Claim and the turn has not ended, and have the app count a report only once the crewmate is no longer `working`.'
  - severity: blocking
    file: cmd/bfc/crewwake_test.go
    line: 96
    text: 'No test covers a wake between the crewmate''s report and the end of its session, which is the normal order with the real Claude Code. The Go wake tests wait for the runner to end or for the state `stuck` (`ran()`, `isStuck`), or write the mark by hand. The desktop tests write `state: "stuck"` together with the report (desktop/src/main/crew.test.ts:75). Add a Go test whose session reports `stuck` and then keeps running while `bfc firstmate wake` runs, and a desktop test where the same report ID goes from `working` to `stuck`. Both must end with a turn that is told the crewmate waits.'
  - severity: advice
    text: AC-16, the manual run with the real Claude Code and the Desktop app, is recorded as not done in the Handoff of T-4. It is due before the merge. Do it after the fix above, with the app open while the crewmate reports, because that run would exercise the faulty window.
  - severity: advice
    file: cmd/bfc/implementwork.go
    line: 584
    text: When the session cannot be resumed after a merge conflict, `fresh()` already appends `conflictPrompt` because the record has the conflict, and `more` then appends the same prompt again. The new session reads the whole instruction twice.
---

The runner side (reports, one send-back, conflicts, Blocked, steering limits) matches the criteria and is tested. But the Desktop app wakes the First mate as soon as a crewmate writes `stuck` or `decision`, while its session still runs and before the runner sets the stuck mark. That turn is told there is nothing to do, the report counts as told on both sides, and the crewmate then waits with no wake and no Inbox item.
