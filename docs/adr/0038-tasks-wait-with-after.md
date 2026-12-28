# ADR 0038: A Task names the Tasks it waits for with an `after:` line

Date: the day it merges. Status: accepted. Decided by the maintainer after a Grill of the questions in #221. Amends [ADR 0013](0013-data-format-v2.md), which left Task dependencies out for now.

## Context

Tasks have no dependencies (ADR 0013): they run in the order of `plan.md`, one after another. With a worktree per Task ([ADR 0036](0036-a-worktree-per-task.md)) and a runner ([ADR 0037](0037-the-runner.md)), Tasks that touch separate files could run at the same time, but `bfc` cannot tell which ones.

## Decision

- A Task in `## Tasks` may carry a continuation line, indented under its list item like any continuation line: `after: T-1, T-3`. It may name only Tasks above it. `after: none` marks a Task that waits for nothing.
- A Task without an `after:` line waits for the Task directly above it. A plan written before this ADR therefore runs as it did: one Task after another.
- The runner starts a Task when every Task it names is completed and merged into the plan branch, as far as the computer has room ([ADR 0061](0061-room-and-the-limit-of-the-subscription.md); until 2026-12-27 up to `run.parallel` at once). `bfc claim` without a Task takes the first Task whose `after:` Tasks are completed.
- `bfc submit` and `bfc edit` refuse an `after:` line that names an unknown Task, the Task itself or a Task below it, and say which. Since a Task may wait only for Tasks above it, a plan has no cycles.
- The data format stays v2 and needs no `bfc migrate`: the line is text inside the Task, so an older `bfc` reads it as part of the Task's text and runs the plan in order.
- The `write-plan` skill tells the agent to give Tasks that touch separate files only the `after:` Tasks they need, and to let Tasks that touch the same file wait for each other.

## Considered options

- **No dependencies, as today (ADR 0013).** Nothing can run at the same time.
- **A mark per Task that it may run in parallel.** It cannot say that T-3 needs T-1 but not T-2.
- **Free dependencies in any direction.** Needs cycle detection and an order that `plan.md` no longer shows.
- **An `after:` line that names Tasks above it, with the Task above as the default (chosen).** Old plans keep their order, and the order of `plan.md` is still the order a person reads.

## Consequences

- The `Task` entry in `CONTEXT.md` no longer says that Tasks have no dependencies; it names the `after:` line.
- The tasks tab and `bfc show` show what each Task waits for.
- Two Tasks that touch the same file without waiting for each other may conflict when the second merges; the runner then releases it with a Handoff that names the files (ADR 0036).
- Parallel Tasks are #223.
