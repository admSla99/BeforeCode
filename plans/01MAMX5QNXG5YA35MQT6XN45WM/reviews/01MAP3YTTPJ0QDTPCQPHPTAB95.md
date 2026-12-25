---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-25T08:09:27Z
agent: claude-code
model: opus
round: 2
verdict: blocking
head_sha: a38e581d74f9857a602d3d99a635d2c5310e4fd8
base_sha: d09e8dd738a63c44926f72362579ccacb9cd8530
plan_blob: e2f0f283af5f8394317a2d7b22bd47c8a63faf93
findings:
  - severity: blocking
    file: desktop/src/main/crew.ts
    line: 104
    text: 'A stuck crewmate can still wait with nobody woken when the app opens, or switches to this repository, between its report and the end of its session (AC-5, AC-7, AC-13). `news()` drops every report whose ID is older than `opened`, on the assumption that the wake of the opening told of it. Since this fix that assumption is false: the opening wake (service.ts:132) runs `gatherReports`, which holds back a report whose Task is still claimed and not marked stuck (cmd/bfc/crewwake.go:65), so it can print `{"woke":false}`. When the session ends and the state goes from `working` to `stuck`, the report ID is the same and its time is before `opened`, so `fresh` is empty and no wake is queued. The crewmate stays stuck and out of the Inbox until an unrelated wake or a reopening, which is the failure of round 1. Remember a `stuck` or `decision` report that was seen while its crewmate was `working`, and count it as new when the crewmate leaves that state, whatever its time. A session that ends between the opening wake and the first look needs care too: for example, compare with when the crewmate became stuck, not with when it reported.'
  - severity: blocking
    file: desktop/src/main/crew.test.ts
    line: 212
    text: 'The new test covers only a report made after the opening: it opens with a crewmate without a report and then uses `idAt(0)`. No test opens the repository with a crewmate that is `working` and already has a `stuck` report older than the opening, and then turns it to `stuck` with the same ID. That test would fail on this code. Add it, and expect a second wake.'
  - severity: advice
    text: 'The Evidence shown by `bfc show` has no reading at a38e581: the last ones are at 1f6da2f. So nothing recorded shows that the four new tests (TestAReportOfASessionThatStillRunsIsToldLater, TestAStuckReportThatIsOverWakesNobody, TestAConflictOfALostSession and the desktop one) pass, or that they fail against the code before the fix, which AGENTS.md asks for in the Verified section of the pull request. Run both and record them there.'
  - severity: advice
    text: AC-16, the manual run with the real Claude Code and the Desktop app, is still recorded as not done in the Handoff of T-4. It is due before the merge. Do it after the fix above.
---

The Go side of the round 1 finding is fixed, and the desktop side is fixed for reports made after the repository opened. When the app opens between a crewmate's report and the end of its session, the opening wake now holds the report back and the app then filters it out as older than the opening. The crewmate is left stuck with nobody woken.
