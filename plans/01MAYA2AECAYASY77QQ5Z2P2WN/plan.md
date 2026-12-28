## Context

The runner (ADR 0037) works one plan at a time. `runRunner` in `cmd/bfc/run.go` calls `runPlan` for one plan after another, so an approved plan that is handed over waits until the whole plan before it is done, also through its Change review and pull request, although the computer has room for more Crewmates. The developer asks for plans to be worked in parallel. One runner per clone stays.

This reopens a decision: ADR 0061 rejected several plans at once ("it stays with one plan at a time"). The Grill of plan bfc-8dfc left it for a change of its own, which is this plan.

Decided in the Grill of this plan:

- When the computer has no room for everything, plans take turns: room goes to the Task of the plan that has the fewest Crewmates working. A Crewmate for a question still goes first.
- The Change review, its fix session and the session for the pull request count into room and wait for it like a Crewmate.
- Two plans may change the same files. Both run, and the conflict is solved on the second pull request. Nothing is added for this.
- When the runner ends unexpectedly (the computer sleeps, the process dies) and `bfc run` is then used for one plan, every plan that was running or waiting in the queue goes on. A plan stopped with `bfc run stop` stays stopped.

Assumed:

- Ctrl-C or SIGINT of a runner is not `bfc run stop`: the plans it interrupted go on with the next runner too, as a Task keeps its Claim then (ADR 0037).
- The automatic plan check after the pull request (`check.run: auto`) is not one of the three sessions named in the Grill, so it takes no room.
- A runner of an older `bfc` that is still alive after an update works one plan at a time until it ends.

How the code is today:

- `queue/<Short ID>` holds the plans handed to the live runner. A plan leaves it when its run starts, so after a crash the plan that was running is in no queue. Its `state.json` still says `running`.
- A run that was interrupted writes the state `stopped` with a message that starts with `interrupted:`.
- `implementWork.run` makes its own `stateMu`, which serializes Claims, worktrees and merges within one plan. `finish` (Change review, push, pull request) runs outside it.
- `stayInLine(token, ids)` in `cmd/bfc/crewroom.go` removes every entry of the runner that is not in `ids`. With several plans under one token it would remove the other plans' entries.
- The line of `room.json` is first come, first served, questions first (`roomLedger.first`).
- `waitForRoom` waits for room for a Crewmate for a question, and `waitAtLimit` waits at the limit of the subscription for a step.
- `bfc run stop <id>`, the stop context and the outcome of a run are already per plan.
- A new plan branch starts at the HEAD of the developer's checkout (`addWorktree`). This does not change.

Read first: `docs/design.md` §3, ADR 0037, 0040, 0055, 0061, and `CONTEXT.md` (Runner, Crewmate, Plan phase).

## Approach

**One runner, one goroutine per plan.** `runRunner` becomes a dispatcher. It starts `runPlan` for every plan it was given, looks at `queue/` every `stopPoll` and starts a plan that is not running yet. A hand-over of a plan that is running stays for its run loop, as today. When the run of a plan ends, the rules of `answeredWhileEnding` apply to that plan. The runner releases its lock when no plan runs and the queue is empty, and looks once more, as today. A failed or stopped plan does not end the others. A lost lock and an interrupt end all. No new limit and no setting: room alone decides how many sessions run.

**Shared state in one process.** All plans share one mutex for what `stateMu` guards today: Claims, worktrees, merges, writes to the plans ref and pushes. The git work of `finish` and of the Change review takes it too. It is never held during an agent turn, a wait for room or a wait at the limit, or the other plans would stand still. Writes to the shared output are synchronized, and each line of `runner.log` names its plan, because `T-1` alone no longer says which plan it is.

**Turns.** `roomLedger.first` keeps questions first. Among the Tasks and steps in the line it picks the one whose plan has the fewest entries in `working`; among equals the one that waits longest. The plan is the part of the ID before `/`. A plan removes only its own entries from the line and from the limit mark.

**Steps take room.** The reviewer session, each fix session and the pull request session ask for room as `<Short ID>/change-review` or `<Short ID>/pull-request` before they start and give it back when they end. Each session asks anew. While one runs it counts as a Crewmate of its plan, in the reading and in the turns. While one waits, `bfc` shows it as Queued for room, as it shows a step that waits at the limit. They remain what ADR 0055 says they are, not Crewmates. The rule that one always starts when none works covers them.

**Going on after a crash.** A runner that takes the lock adds to its plans every plan whose state is `running`, and every plan that an interrupt stopped, which `state.json` now marks in a field of its own. A runner that lost its lock writes no state over that of the new one. A plan that is no longer approved or in progress is skipped, and its state no longer says `running`. `bfc run stop` writes a state without the mark. The Claims go on by the resume of ADR 0037. Plans in `asking` or `limit` wait as today, for `bfc reply` and `bfc crew resume`.

Tests come first and run against temporary repositories with the fake agent, as in `cmd/bfc/runparallel_test.go` and `cmd/bfc/crewroom_test.go`. An existing test that asserts one plan at a time may be changed only with the maintainer's approval.

## Affected areas

- `cmd/bfc/run.go`: the dispatcher of plans, going on after a crash, the help text of `bfc run`.
- `cmd/bfc/runstate.go`: the mark of an interrupted plan in `state.json`.
- `cmd/bfc/implementwork.go`: the shared mutex, the line of one plan, names of plans in the output, room for the steps.
- `cmd/bfc/changereview.go`: room before each session of a Change review that the runner makes.
- `cmd/bfc/crewroom.go`: turns between plans, steps in the line.
- `cmd/bfc/crewlimit.go`: a step that waits at the limit and for room.
- `docs/adr/` (a new ADR that amends 0037, 0055 and 0061), `docs/design.md`, `docs/guide.md`, `CONTEXT.md` (Runner, Crewmate), `AGENTS.md` (settled decisions on the runner).

## Out of scope

- More than one runner per clone, and anything between clones.
- Conflicts between plans: no order between plans, no holding a plan back for the files it changes, no merging of one plan branch into another.
- Where a plan branch starts.
- A limit or a setting for how many plans or Crewmates run.
- Room for `bfc review` run by hand or by the agent of the Implementation prompt, for the plan check, the Grill, write-plan, a Thread or the First mate.
- New screens or controls in the TUI or the Desktop app.

## Tasks

- T-1: Plans take turns for room. Change `roomLedger.first` so that, after the questions, the entry of the plan with the fewest working entries comes first, and among equals the one that waits longest. Tests first.
- T-2: The runner works several plans at once: the dispatcher, one shared mutex that also covers the git work after the last Task and is free during agent turns and waits, each plan removing only its own entries from the line, and runner output that names the plan. Tests first for two plans side by side, `bfc run stop` of one, a failure of one and a pull request for each.
- T-3: The Change review, its fix sessions and the pull request session of the runner wait for room and count in it, are shown as Queued while they wait, and give their place back when they end, are refused at the limit or are stopped. Tests first.
- T-4: A new runner goes on with every plan that was running or interrupted when the last one ended, and with the queued ones, but with none that `bfc run stop` stopped. Tests first.
  after: T-2
- T-5: Write the ADR and update `docs/design.md`, `docs/guide.md`, `CONTEXT.md`, `AGENTS.md` and the help of `bfc run`. Say in the pull request that this departs from ADR 0061.
  after: T-3, T-4

## Acceptance criteria

- AC-1: While a Crewmate of plan A works and the computer has room, `bfc run B` makes the runner claim the first Task of B and start its session before any session of A ends.
- AC-2: While A is in its Change review or its pull request session and the computer has room, the first Task of B starts.
- AC-3: With room for one more, A with one Crewmate working and a Task that waited first, and B with none working and a Task that waited later, the Task of B starts.
- AC-4: With room for one more and A and B with the same number working, the Task that waited longest starts.
- AC-5: A Crewmate for a question that waits still starts before every waiting Task and step.
- AC-6: Without room for one more while something works, neither a reviewer session, a fix session nor a pull request session starts; `bfc work` shows the step as waiting for room, and it starts by itself when there is room.
- AC-7: A running reviewer, fix or pull request session counts in the room: with room for one Crewmate only, no Task starts beside it.
- AC-8: When nothing of the clone works, a waiting step starts whatever the reading of the computer says.
- AC-9: `bfc run stop A` while A and B work releases the running Tasks of A with a Handoff that says they were stopped, and the sessions of B go on until B is finished.
- AC-10: When the run of A fails, B still reaches its pull request, and the runner reports the failure of A when it ends.
- AC-11: Two plans that change the same file each get their own Change review and pull request; the runner holds neither back and merges neither into the other.
- AC-12: After a runner that worked A and B was killed, `bfc run A` makes A and B go on, each claimed Task in its session and worktree, with no Task claimed twice; plans that waited in the queue run too.
- AC-13: After a runner was interrupted with Ctrl-C or SIGINT, the next runner goes on with every plan it interrupted.
- AC-14: A plan stopped with `bfc run stop`, whether the runner was alive or had died, does not go on when a later runner starts for another plan.
- AC-15: Each line of `runner.log` that is about a plan names its Short ID.
- AC-16: A new ADR, `docs/design.md`, `CONTEXT.md` and `AGENTS.md` say that one runner works several plans at once and that the steps after the last Task take room.
