## Context

Issue #304, part of #299. Amends ADR 0044 decision 6. Read in the code of `main` at f0a4443:

- `firstmateChanges` (`cmd/bfc/firstmatesnapshot.go`) wakes at every new answer, finished round and Approval on a plan the developer authors.
- `core.GrillRounds` counts every Question an agent asked the author, in any plan state. So the answer to a Question of a Task is also a "finished Grill round", and leaving out the answer alone would not stop the wake.
- A person's `bfc reply` that frees a Blocked Task starts the runner or hands it the plan, but only in the clone that ran the plan (ADR 0047). An answer that arrives by sync from another clone starts nothing: there the First mate is the one who goes on.
- `implement-task` also tells an agent to record a departure from the plan with `bfc ask` and to go on. Its Handoff names that Question, and the Task may be completed before the answer comes. Then nobody else reads the answer.
- A wake that starts no turn does not save the snapshot, so what it saw stays in the changes of the next turn and is looked at again at the next wake.
- A Grill that the First mate starts inherits `BFC_RUN=firstmate`. `sessionKind` (`cmd/bfc/words.go`) tells the two apart.

Decided here, not grilled:

- The open question of the issue: an Approval keeps waking the First mate, as AC-3 of the issue says, and no code starts the runner. ADR 0037 and 0044 give it that step, it runs at low effort, and a developer may want to build a plan another way.
- AC-1 of the issue is narrowed: an answer to a Question a Handoff names still wakes when nobody goes on with it (the second and fourth point above).
- AC-5 of the issue is widened to every open Question an agent asked, also one of the First mate itself. A Task asks before it writes its Handoff, so in between nothing tells its Question from another.

## Approach

**When an answer wakes.** One function decides for each new answer on a plan its developer authors. The first line that fits counts:

1. The plan is a draft and the Question is in a Grill round with an open Question: no wake. The next step on a draft needs the whole round, also when the First mate asked one of its Questions.
2. The latest Handoff of a Paused Task names the Question. No wake while another open Question still blocks the Task, while a runner is alive in this clone, or when this clone did not run the plan (`ranHere`). Otherwise wake: the runner did not start, or the answer came from another clone.
3. A Handoff of a completed Task names the Question: wake only when the answer is newer than the Handoff that completed the Task.
4. A Handoff of a Task that is claimed, or an older Handoff of a Paused one, names the Question: no wake, the session is briefed with it.
5. Anything else: wake.

When several Tasks name the Question, one that needs the First mate is enough. A finished Grill round wakes only on a draft. An Approval wakes as before.

The rule on Tasks and Handoffs lives in `internal/core` beside `PausedOn`; whether a runner is alive comes from `cmd/bfc`. Handoffs are read only for a plan with an answer that is new since the last turn, because each wake reads the snapshot. The changes that open a turn list everything as today.

**What the First mate may ask.** In its own session (`sessionKind`, not `BFC_RUN` alone, or the second Question of a Grill round would be refused) `bfc ask` looks for open Questions on the plan that an agent asked the same person about the same part. The part is the same when the refs are equal, when one of them is empty, or when one is `plan.md` and the other a part of it. `ai` is no person. When it finds any, it writes nothing and prints for each its ULID, its part and its first line, and how to go on: leave it, name another part with `--ref`, or, for a different question, add `--beside <ULID>` for each one listed. The flag does nothing in other sessions.

**Documents.** The `firstmate` skill (built-in and the repository's copy) says not to ask what is already open and names `--beside`. A new ADR amends ADR 0044 decision 6; `CONTEXT.md` (**Wake**), `docs/design.md` and `docs/guide.md` follow. `bfc-hpc6` edits the skill, `CONTEXT.md` and `docs/design.md` at the same time and adds an ADR too: keep the edits small and take the next free number.

## Affected areas

- `cmd/bfc/firstmatesnapshot.go`, `cmd/bfc/firstmate.go`, `cmd/bfc/ask.go`, `internal/core/blocked.go` and their tests.
- The `firstmate` skill in both places, a new ADR, a line in ADR 0044, `CONTEXT.md`, `docs/design.md`, `docs/guide.md`.

## Out of scope

- The Desktop app: it runs `bfc firstmate wake` as often as before.
- When the runner starts, and what `bfc reply` does.
- How Grill rounds are derived from the Messages.
- Questions that a Task, the Grill or a person asks: they are never refused.
- Reports and failures of crewmates (#325).

## Tasks

- T-1: Decide for each new answer whether someone else goes on, let a finished round wake only on a draft, and write the ADR, `CONTEXT.md`, `docs/design.md` and `docs/guide.md`. Tests first.
  after: none
- T-2: Refuse a Question of the First mate that is already open to the same person about the same part, with `--beside`, and update the skill and the documents. Tests first. Open the pull request with `Closes #304`.
  after: T-1

## Acceptance criteria

- AC-1: With a runner alive, the answer to the Question of a Blocked Task prints `{"woke":false}` and starts no Claude Code, before and after the runner claims the Task.
- AC-2: The same answer starts one turn when no runner is alive, the Task is still Paused and this clone ran the plan. In a clone that did not run it, and while another open Question still blocks the Task, it starts none.
- AC-3: An answer to a departure from the plan wakes when it comes after the Handoff that completed the Task, and does not when it came before it.
- AC-4: On a draft with a Grill round of three Questions, the first two answers start no turn and the third starts exactly one; a skip counts as an answer. On a plan that is not a draft no finished round is a reason to wake.
- AC-5: An answer to a Question of the First mate outside an open Grill round, an answer to a Question a person asked, and an Approval start a turn as before.
- AC-6: What started no turn is in the changes at the start of the next turn, once.
- AC-7: In the First mate's session `bfc ask` to a person who has an open Question of an agent about the same part writes nothing and exits non-zero; the message has the ULID, the part and the first line of that Question and the form with `--beside`. With `--beside` and every ULID listed it is written; with one missing it is refused again.
- AC-8: The First mate may ask about another part, another person, `ai`, or after the Question is answered. A Grill it started with `bfc grill` records a round of several Questions, and a Task's or a person's `bfc ask` is never refused.
- AC-9: `bfc prime firstmate` tells the First mate not to repeat an open Question, and stays within 8 kB.
