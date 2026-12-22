## Context

Issue #292. `implementWork.run` in `cmd/bfc/implementwork.go` keeps the outcome of the last session that stopped in `last`, and never forgets it. When no Task is active, a non-empty `last.end` ends the run before `finish()`, which runs the Change review and opens the pull request. A Task that stopped (Paused, Blocked or failed) can be claimed again and completed in the same run, after an answer or a retry (ADR 0041, ADR 0047); `last` then still holds its earlier stop.

## Approach

Keep the outcomes that ended a Task per Task, in the order they came. A new outcome of a Task replaces its earlier one; a completed Task has none. The run ends with the newest outcome that is left, and calls `finish()` when none is. The outcomes of merges recovered at the start of a round go through the same place.

## Affected areas

- `cmd/bfc/implementwork.go`: `run`.
- `cmd/bfc/blocked_test.go`.

## Out of scope

- The Desktop app, `bfc run status` and the shell gate.
- The error a run returns for a failed session that a later retry repaired.

## Tasks

- T-1: Forget the earlier outcome of a Task when the same run works it again, with tests written first. Open the pull request with `Closes #292`.

## Acceptance criteria

- AC-1: A run in which a Task stopped and was then completed goes on to the Change review and the pull request step, and its state is `finished`.
- AC-2: The same holds when the Question of a Blocked Task is answered while the runner still works another Task.
- AC-3: A Task that stopped and was not completed afterwards still ends the run in its own state, also when another Task completed later.
