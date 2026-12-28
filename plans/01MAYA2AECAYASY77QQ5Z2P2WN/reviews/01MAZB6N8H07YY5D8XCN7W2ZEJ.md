---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-28T22:09:13Z
agent: claude-code
model: opus
round: 1
verdict: blocking
head_sha: 05472235107dff5513907c97522dd3d7c913f10e
base_sha: a4ca3aabc733a1bade63d32f193e97c23c6d0342
plan_blob: 647750981a0370a247d3a510089974f63b35ee4f
findings:
  - severity: blocking
    file: cmd/bfc/implementwork.go
    line: 1549
    text: 'The room of the pull request step leaks when the plan is stopped while it gets room. waitForStep does not look at the context after askRoom, so when bfc run stop cancels the plan during holdAtLimit or askRoom it returns a non-nil leave with starts=true. This switch then takes the case w.ctx.Err() != nil and returns w.interrupted("") without calling leave. <Short ID>/pull-request stays in Working of room.json under the token of the live runner; the deferred stayInLine only cleans the line, and prune keeps the entry while the runner lives. With several plans the runner goes on, so the entry counts against the others, and the rule that one always starts when none works no longer holds: on a full computer the other plans can wait forever. T-3 asks that a stopped step gives its place back. Call leave when it is not nil before returning, or have waitForStep check the context after askRoom. The Change review path is not affected, because reviewOnce and fix always call done. TestAStoppedStepGivesItsRoomBack only covers the Change review, so add a case for the pull request step.'
  - severity: blocking
    file: cmd/bfc/crewlimit.go
    line: 473
    text: waitForStep calls lookAround while it holds stateMu; only the 200 ms sleep below it is inside idle(). In production lookAround runs room.Read, which watches the processors for a full second (internal/room/room.go, window) and on macOS may take up to its 20 s timeout. While a step waits for room, the Claims, merges and pushes of all other plans are therefore blocked for at least 1 s of about every 4 s. The Approach of plan.md, T-2, ADR 0062 decision 2 and the comment on stateMu all say that the mutex is never held during a wait for room. The tests replace the reading with an instant fake, so they do not show it. Release the mutex with w.idle() around lookAround, and add a test with a reading that blocks while another plan claims a Task.
  - severity: advice
    file: cmd/bfc/run.go
    line: 220
    text: start takes the plan off the queue at once, but runPlan writes the state running only after it got the shared mutex and finished newImplementSetup. With several plans that mutex may be held by a push or fetch of another plan, so for some seconds the plan is in no queue and has no running state. A runner killed in that window forgets a plan that was handed over, which AC-12 wants to go on. Write a running state in start before unqueue, or unqueue only after the state is written.
  - severity: advice
    file: cmd/bfc/implementwork.go
    line: 110
    text: atStep writes state.json directly and not through the lost() check that runPlan uses for its other writes. A runner that lost its lock, for example after sleep, and has not reached its next heartbeat can still write running over the state of the new runner, which plan.md and ADR 0062 decision 5 exclude. Since unfinished() now resumes every plan in the state running, such a write could also bring a stopped plan back.
  - severity: advice
    file: cmd/bfc/runstate.go
    line: 200
    text: The comment of handOver still says that the live runner reads the queue when it has done a plan and before it ends. It now looks at the queue every stopPoll and starts a plan that does not run yet.
---

One runner now works several plans at once with turns, room for the last steps and resume after a crash, and I found the acceptance criteria implemented when reading the code. Two defects in the new shared-state code need a fix: a stop that lands as the pull request step gets room leaks that room for the life of the runner, and a step that waits for room holds the shared mutex during the one-second reading of the computer. The rest is advice on narrow crash windows and one outdated comment.
