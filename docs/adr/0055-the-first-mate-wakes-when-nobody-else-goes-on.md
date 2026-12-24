# ADR 0055: The First mate wakes only when nobody else goes on

Date: 2026-12-24. Status: accepted. Decided by the maintainer in plan bfc-sq6g (issue #304, part of #299). Amends [ADR 0044](0044-the-first-mate.md), decision 6. Builds on [ADR 0047](0047-a-blocked-task-waits-for-its-answer.md).

## Context

Every answer on a plan of the developer woke the First mate, also when the runner took the Blocked Task up by itself, or when a Grill round still had open Questions. In a manual run it woke 4 times in about 3 minutes. Each wake is a turn that costs money and has nothing to do. Leaving out the answer alone would not help: a Question of a Task is asked by an agent to the author, so its answer also finished a "Grill round".

## Decision

1. **An answer wakes only when nobody else goes on with it.** For each answer that is new since the last turn, on a plan the developer authors, the first line that fits counts (`core.AnswerTakenUp`):
   - The plan is a draft and the Question is in a Grill round with an open Question: no wake, whoever asked it. The next step on a draft needs the whole round.
   - The latest Handoff of a Paused Task names the Question: no wake while another open Question blocks the Task, while a runner is alive in this clone, or when this clone did not run the plan. Otherwise it wakes: the runner did not start, or the answer came by sync from another clone.
   - A Handoff of a completed Task names it, such as a departure from the plan: it wakes only when the answer is newer than the Handoff that completed the Task. Nobody else reads that answer.
   - A Handoff of a claimed Task, or only an older Handoff of a Paused one, names it: no wake. The session of the Task is briefed with it.
   - Anything else wakes.

   When several Tasks name the Question, one that needs the First mate is enough.
2. **A finished Grill round wakes only on a draft.** An Approval wakes as before: the First mate starts the runner.
3. **Nothing is lost.** A wake that starts no turn does not save the snapshot, so the next turn is told of everything that is new, once, and the next wake looks at the same answers again.

## Considered options

- **Leave out every answer that a Handoff names.** Not chosen: when no runner is alive, or the Task is completed, nobody would go on with it.
- **Let code start the runner at an Approval**, without a turn. Not chosen: [ADR 0037](0037-the-runner.md) gives that step to the First mate, a wake runs at low effort, and a developer may want to build a plan another way.

## Consequences

- In a clone that did not run the plan, an answer to a Blocked Task starts nothing; the clone that ran the plan wakes when the answer arrives.
- A wake reads the Handoffs of a plan only when the plan has a new answer.
- An answer to a runner that is alive but ends without taking the Task up wakes the First mate at the next wake, not at once.
