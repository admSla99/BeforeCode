---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-24T09:59:51Z
agent: claude-code
model: opus
round: 1
verdict: pass
head_sha: 818cfb858d583547140f8f5ae61a2af09d60aa95
base_sha: f0a444334e8010b594d3d4ab1491417ad1eed871
plan_blob: 10a814a9b1a54159062630968da82b4b13f55db9
findings:
  - severity: advice
    file: cmd/bfc/firstmatesnapshot.go
    line: 168
    text: 'A runner that bfc reply has just started does not count as alive until it takes its lock. startRunner (cmd/bfc/run.go:81) returns right after spawning the detached process, and that process runs newImplementSetup, with several git calls, before runRunner acquires the lock. The Desktop app wakes the First mate after the reply and one sync. If that sync ends quickly, for example in local mode, the wake can see a Paused Task, no lock and ranHere true, and start the turn issue #304 wants to avoid. The tests do not cover this window: holdRunner takes the lock before the wake, and the answer helper starts no runner. Waiting briefly for the lock in startRunner, or leaving a marker that a runner is starting, would close it.'
  - severity: advice
    file: internal/core/blocked.go
    line: 125
    text: The draft rule uses GrillRound.Open(), which counts only replies of the author without an agent, while the answer itself comes from AnswerOf, which also accepts an agent's reply to a Question addressed to ai. For an agent's Question addressed to both ai and the author that ai answered, OpenQuestions says it is answered but its round stays open. No answer of that round then wakes the First mate, and the finished-round trigger does not fire either, until the author also replies to a Question that no longer shows as open. Testing the round's Questions against OpenQuestions(msgs) would match the plan's wording, 'a Grill round with an open Question'.
  - severity: advice
    file: docs/adr/0055-the-first-mate-wakes-when-nobody-else-goes-on.md
    line: 34
    text: The consequence says an answer left to a live runner that ends without taking the Task up wakes the First mate at the next wake. That holds only when no turn ran in between. A message of the developer, or a wake for another reason, saves the snapshot with that answer in it (cmd/bfc/firstmate.go:328), so it is no longer new and never wakes, although the Task is still Paused with nobody going on. That turn is told of the answer, but while the runner was still alive. State this limit in the ADR.
---

The wake rule in core.AnswerTakenUp and the refusal in checkBeside follow the plan's decision table, and tests cover each acceptance criterion, with recorded failures against the old behaviour. Nothing blocking was found by reading the code; no tests were run in this review. Three edge cases remain: the start-up window of a runner, a Grill Question addressed to both ai and the author, and an ADR consequence that does not hold after a turn in between.
