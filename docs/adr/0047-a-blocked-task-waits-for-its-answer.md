# ADR 0047: A Blocked Task waits for its answer, and the answer starts the runner

Date: 2026-12-21. Status: accepted. Decided in the plan for #224 (part of #219). Builds on [ADR 0037](0037-the-runner.md), which says a Task its agent cannot finish is Blocked, and on [ADR 0041](0041-a-stronger-model-for-a-blocked-task.md). Amended by [ADR 0058](0058-crewmates-report.md) on 2026-12-24: `bfc` asks the Question and writes the Handoff of a Crewmate that needs a decision, once the First mate did not help; what a Blocked Task is does not change.

## Context

ADR 0037 names the Blocked Task but not how `bfc` tells one from any other Paused Task, what the runner does with it, or what wakes the runner after the author answers. The runner ends itself when it has nothing to run, so after a Blocked Task nothing would run again until a person pressed run.

## Decision

- A **Blocked Task** is a Paused Task whose latest Handoff names, by its ULID, a Question that is open and addressed to the plan author. It is derived from the Handoff and the Messages (`core.BlockedTasks`), never stored, so it needs no new file or Event and the data format stays v2.
- The `implement-task` skill and the Task prompt of the runner tell the agent: ask once with `bfc ask`, release the Task without `--done` with the Question's ULID under `## Questions`, push and stop.
- The runner never claims a Blocked Task and goes on with the other Tasks that are ready. When nothing else can run, the plan's state is `asking`; the runner then ends as usual.
- A Blocked Task is free again as soon as the Question is answered: nothing is cleared, the Question is simply no longer open. The new session is briefed with the Task's Handoffs and the Questions they name with their answers.
- `bfc reply`, run by a person in the clone, restarts the work: when the reply answers a Question that blocked a Task, and no other open Question still blocks it, it hands the plan to the runner that is alive or starts `bfc run <id> --background`. Inside an agent it does neither, because `bfc run` refuses there; nor does it in a clone that did not run the plan (no run state of the plan, no worktree of the Task), where a runner would build the Task on a branch without the unpushed commits and merges of the clone that ran it. The reply there says that `bfc run <id>` in the other clone takes the Task up. The TUI's reply does the same.
- A live runner that still works other Tasks looks for the hand-over while a Task is Blocked and claims the answered Task at once. A hand-over that arrives as a run ends makes the runner work the plan once more; any other hand-over of a plan the runner has just worked is dropped, as before.
- The Inbox shows the Question under Ready for you with the Task it blocks.
- Every place that picks the next Task for a person or a pasted agent leaves a Blocked Task out: `bfc claim` without a Task, `bfc worktree add` without a Task, `bfc prime implement` and `bfc ready` (`core.NextTask`). Naming the Task, as in `bfc claim <id> T-n`, still takes it, so a person can work it by hand.

## Considered options

- **A person presses `i` or runs `bfc run` after answering.** One more step for the person, and the answer alone does not move the work; the roadmap's rule is that only what agents cannot do reaches the person.
- **A runner that stays alive and polls for answers.** A daemon, which ADR 0008 and ADR 0037 reject.
- **A marker in the Task's Event, `blocked`.** A format change and a second place that could disagree with the Question.
- **Derive it from the Handoff and the Question, and let the reply start the runner (chosen).**

## Consequences

- A Task released with a Question that its Handoff does not name by ULID is a plain Paused Task, and the runner takes it up again at the next run, as before.
- `bfc inbox --json` has `blocks` on each Question, always an array.
- Blocked items in the Inbox beyond the Question itself are #235: a Task whose agent stopped on a failure it could not repair shows under Ready for you as `Blocked` with the first line of its Handoff, as a Task that waits for a Question does, and a running Task never does. A Handoff with an `agent` that names no Question marks the failure (`core.BlockedItems`); `bfc run stop` and the stop key write their Handoff without an agent, so a person's own stop leaves the Task Paused. The Task is not marked in the data: no Event or Handoff field was added.
