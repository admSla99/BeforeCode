---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-24T14:01:12Z
agent: claude-code
model: opus
round: 1
verdict: blocking
head_sha: 14d9cbe40493eb0924013870a78d10333b76b92a
base_sha: 40ef0bab06bcbb1dcb9103f2d17568519bbe5cca
plan_blob: 02e4bbddec4047b2fb1f56d7ef464a5ee3c10174
findings:
  - severity: blocking
    file: cmd/bfc/implementwork.go
    line: 191
    text: takeWake removes the wake file and deletes attempted[T] without checking that the Task still has a running child; attempted is the only guard against starting it twice. (1) `bfc crew stop` writes T-n.halt. Before the turn has ended, `bfc crew steer` sees the halt (crewsteer.go:221), writes T-n.wake and answers `starting`. The session has released stateMu, so with a free slot (run.parallel is 2) the poll at line 321 runs the scheduler within 200 ms. It takes the wake, finds the Task claimed, ours and not yet marked stopped, and starts a second child that resumes the same session in the same worktree while the first is still ending. settleHalt of the first child then finds the halt but no wake, so it writes the stopped mark, and the watcher of the second child cancels on the halt or the mark. The crewmate ends up stopped although steer said it goes on, against AC-5 and the rule of settleHalt that later words win. (2) A session that ran `bfc handoff` without --done is Paused while it still pushes and writes its last answer. Words then also write a wake, and the scheduler claims the Task again and starts a new session beside the old one. When the old child ends it reads the Task as claimed and merges or releases the work under the new Claim. Leave the wake in place while a child of that Task is active, and take it only after that child has ended.
  - severity: blocking
    file: cmd/bfc/crewsteer_test.go
    line: 462
    text: 'No test steers while a stop is still pending or while a session that paused its own Task is still running. This test waits for `crew stop` to return, TestWordsClaimAPausedTaskAgain steers a Task whose session has already ended, and TestWordsAtTheEndOfAPausedSessionStartTheNext writes the words file directly without a wake. The branch `isFile(d.halt(...))` in steer and the wake check in settleHalt are therefore untested, and the double start above passes the suite. The window is easy to hit in the app: Stop moves the focus to the text box while the stop is still running (CrewSheet.tsx:216). Add a test for each window that checks for one session at a time and that the words are followed.'
  - severity: advice
    file: cmd/bfc/implementwork.go
    line: 258
    text: The watcher cancels on any T-n.stopped.json, also one of an earlier Claim, while runDir.stopped compares the Claim. A stale mark stays when a person gives the Task of a stopped crewmate back with `bfc handoff`, because only dropRecord and steer remove it. runTask removes it only after it gets stateMu. When two Tasks start together and the other one holds the lock for its claim and worktree, the watcher fires after 200 ms and cancels the new run of the Task. claimTask then fails on the cancelled context and the run reports `context canceled`. Compare the Claim here too, or remove the stale mark before the watcher starts.
  - severity: advice
    file: cmd/bfc/implementwork.go
    line: 283
    text: When one Task is Blocked and another crewmate is stopped, the run ends with blockedSummary only, so its message does not name the stopped crewmate or `bfc crew steer`. Add the staysStopped lines to that message as well.
  - severity: advice
    text: 'AC-13 has no recorded reading. The Handoff of T-4 only says that the run with the real Claude Code was done twice and that the pull request has the log, but no pull request exists yet. Put the log lines in the pull request when it is opened: words during a command, the stop that ends the command, the resume, and the refused wider wish named in the Handoff.'
---

Most of the slice does what the criteria say, but the scheduler acts on the wake file of a Task whose session is still ending. Words sent during a stop, or just after a session paused its own Task, can therefore start a second session in the same worktree and leave the crewmate stopped although steer said `starting`. No test covers either window.
