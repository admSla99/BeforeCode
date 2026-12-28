## Context

Implements #345, a rest of plan bfc-8dfc (#323, #344, ADR 0061). There was no Grill: the issue decides what must happen.

`limit.json` holds what waits at the limit (`Waiting`) and which one of it tries again (`Trying`). A try exists only with `crewmate.auto_resume on`. `endTry` in `cmd/bfc/crewlimit.go` removes the work from `Waiting`, and `Trying` goes with it. It runs at every end that had neither an answer nor a refusal, so also after an interrupt.

Tried on main (1ad85a4) with throwaway tests: after an interrupt the work was gone from the mark

- for a Task that tries and waits for room;
- for a Task whose session runs, but has no answer yet;
- for a question whose session runs, but has no answer yet.

For the Change review and the pull request step the same follows from reading the code (`changeReview` calls `endTry` before it looks at the interrupt, and `run` calls `endTryOf` on every return). It was not tried.

A try that already got an answer is not touched by this: its first tool call or answer ends the limit for all.

Assumed:

- An interrupt is every end of the context whose cause is neither `bfc run stop` (`errStopped`) nor `bfc crew stop` (`errHalted`). So a runner that lost its lock (`errLockLost`) counts as interrupted too, as a killed process does.
- After the interrupt another process may try at once; there is no new wait of 30 minutes, as nothing was refused.

## Approach

Give the end of a try two forms. Interrupted: only `Trying` is cleared, and the work stays in `Waiting` with its time. Any other end: as today, the work leaves the mark. One function decides from the context, and every place that ends a try uses it: the end of a Task's session and the deferred end in `implementWork.run`, `changeReview`, and the deferred end in `workQuestion`.

Mind the order in the goroutine of a Task: it calls `cancelTask(nil)` before `endTry`, after which the context is always cancelled. Read the cause before that call.

Clearing `Trying` goes through `changeLimit` and only when the mark still names this work, so that a try of another process is never ended.

The line that a question prints when it is interrupted says "words start it again". When it still waits at the limit, that line names `bfc crew resume` instead. So does the line of an interrupted Task.

Rejected: leaving the mark untouched and relying on the lock of the dead process, as after a kill. A process that goes on for a moment would keep the try, and AC-2 would depend on how fast it ends.

## Affected areas

- `cmd/bfc/crewlimit.go`, `cmd/bfc/implementwork.go`, `cmd/bfc/crewwork.go`
- `cmd/bfc/crewauto_test.go`
- `docs/adr/0061-room-and-the-limit-of-the-subscription.md` (decision 17: an interrupted try waits as one whose process died)

## Out of scope

- Auto resume after a restart of the computer, and any other start without the developer.
- When a try starts, its interval, and `crewmate.auto_resume` itself.
- The format of `limit.json`, and the Desktop app.

## Tasks

- T-1: Keep work that is interrupted during its try in the mark of the limit, at every place that ends a try, name `bfc crew resume` in the line of the interrupt, and note it in ADR 0061. Tests first.

## Acceptance criteria

- AC-1: After the runner is interrupted while a Task tries and waits for room, `bfc crew status` and `bfc inbox` show the Task at the limit, and `bfc crew resume` takes it out of the mark and starts its plan.
- AC-2: The same holds when the interrupt comes while the session of the Task runs and has no answer yet. Its Claim, session and worktree stay, and the next run goes on in that session.
- AC-3: The same holds for a question, for the Change review and for the pull request step: each still waits at the limit after an interrupt during its try. An interrupted Change review stores no round.
- AC-4: After the interrupt no try is noted in the mark, also while the interrupted process still lives, and other work that waits may try at once.
- AC-5: Closing the plan, a failed push, `bfc run stop` and `bfc crew stop` during a try still take the work out of the mark, and what else waits stays in it.
- AC-6: An interrupt after the first answer of the try leaves nothing at the limit: the limit is over, as today.
- AC-7: The line printed for a Task or a question that is interrupted during its try names `bfc crew resume`. Without a wait at the limit both lines are as today.
