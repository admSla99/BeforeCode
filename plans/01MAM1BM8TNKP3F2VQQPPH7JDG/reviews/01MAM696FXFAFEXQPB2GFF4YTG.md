---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-24T14:11:35Z
agent: claude-code
model: opus
round: 2
verdict: pass
head_sha: b0c1e3af7f00670e0e1459cd2b3a35d99a33cf47
base_sha: 40ef0bab06bcbb1dcb9103f2d17568519bbe5cca
plan_blob: 02e4bbddec4047b2fb1f56d7ef464a5ee3c10174
findings:
  - severity: advice
    file: cmd/bfc/crewsteer.go
    line: 293
    text: 'A stop that comes after words does not win while an earlier stop is still pending. In the order stop, steer, stop, all before the turn has ended (up to 5 seconds for a session that ignores the interrupt), the second stop only rewrites T-n.halt. The T-n.wake of the earlier words stays, so settleHalt writes no mark and the crewmate is started again, although the stop is the latest request. The command does report this as ''the stop came too late: ... got new words'', so nothing is hidden and a further stop works. Remove the wake here before writing the halt, as the crewInterrupted case at line 296 does; the words stay unread for the next start.'
  - severity: advice
    file: cmd/bfc/crewsteer.go
    line: 226
    text: steer writes the wake before it removes the stopped mark at line 231, and the scheduler takes the wake without the lock of the Task. If a scheduler pass that is already running for another reason takes the wake (implementwork.go:198) and reads the mark (implementwork.go:227) between these two steps, it says that the Task stays stopped and the wake is used up. While another Task runs, nothing then takes this Task up until that one ends, although steer said `starting`. The window is very small. Removing the mark before writing the wake closes it.
  - severity: advice
    file: cmd/bfc/crewsteer_test.go
    line: 549
    text: 'No reading is recorded for TestWordsDuringAPendingStop and TestWordsWhileAPausedSessionStillRuns: the Evidence of the plan ends before b0c1e3a, and the commit message names no run. AGENTS.md asks that each new test is seen to fail against code it should reject and that this failure is in the Verified section of the pull request. Add the failure of both tests against 14d9cbe and their pass on b0c1e3a there.'
---

Both blocking findings of round 1 are fixed: the scheduler skips a Task whose session has not ended and leaves its wake in place, settleHalt then lets the words win, and one test covers each window. The change does what the acceptance criteria say. What remains are two narrow orderings of stop and steer and a missing recorded reading of the new tests.
