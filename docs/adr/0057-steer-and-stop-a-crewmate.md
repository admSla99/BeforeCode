# ADR 0057: The developer and the First mate steer a Crewmate and stop it

Date: 2026-12-24. Status: accepted. Decided by the maintainer in #312 and in plan bfc-nkp3 (#324), the third slice of #312. Amends [ADR 0055](0055-crewmates.md), decisions 2, 4 and 5; [ADR 0037](0037-the-runner.md), for the sessions of Tasks; and [ADR 0044](0044-the-first-mate.md), decision 3. Amended by [ADR 0058](0058-crewmates-report.md) on 2026-12-24: words also start a stuck Crewmate again (decision 3), and without a message of its developer the First mate says something only to a stuck one, once (decision 5). Amended by [ADR 0060](0060-a-question-without-a-plan-and-a-cost-limit.md) on 2026-12-25: a Crewmate at its cost limit is stopped too, and words do not start it (decision 3).

## Context

The developer sees what a Crewmate does (ADR 0055) but could not say anything to it. When it went the wrong way, the only way out was `bfc run stop` or `x` in the TUI: that gives the Task back, ends the session and, because the process was killed, leaves the command it ran behind. The First mate could not even do that.

Claude Code 2.1.356 takes messages during a turn when its input is `stream-json`. It reads them when the running command ends and confirms each one. A message that comes as the turn ends gets a turn of its own. An interrupt request ends the turn together with its command (`internal/agent/claude/testdata/README.md`).

## Decision

1. **`bfc crew steer <Short ID>/T-<n>` says something to a Crewmate.** The words reach the session that runs, in its turn. No words are accepted and then lost: they wait in a file of the runner until the session read them, those that are left when the turn ends get one more turn before the Task is merged, and once the merge began `steer` refuses.
2. **`bfc crew stop <Short ID>/T-<n>` ends the turn and keeps everything.** The Claim, the session and the worktree stay, there is no Handoff, and the other Tasks go on. The turn ends with an interrupt; only a session that does not end within 5 seconds, or that would start another turn for unread words, is killed, the latter a second after its result so that its command ends first. `bfc run stop` and `x` still give the Task back.
3. **Only words start a stopped Crewmate again.** `bfc run <id>` leaves it stopped and says so. Whoever stopped it did so for a reason, and the next words say what to do instead. A plan that has nothing left but stopped Crewmates waits on its author.
4. **Words never change what was approved.** They say how to do the Task. The prompt of a Task and each of the words say so, and what to do when asked for more: refuse it in one sentence, name it in the Handoff, go on. `bfc` does not judge the words; the Crewmate and the First mate do. A completed Crewmate takes none, because its change is merged: a different wish is an edit of the plan. A blocked one takes none either: its answer belongs in the plan ([ADR 0047](0047-a-blocked-task-waits-for-its-answer.md)).
5. **The developer and the First mate may, no other agent.** No Crewmate steers another. The words are not messages of the developer for a Gate ([ADR 0049](0049-gates-in-the-developers-words.md)).

## Considered options

- **Words only between turns.** Rejected in #312: a Task is one long turn, so they would come when the work is done.
- **Stop the session and resume it with the words.** Not chosen for a working Crewmate: it ends the running command and starts it again.
- **Kill the process on a stop, as before.** Not chosen: on Windows the command that it ran went on writing to the worktree.
- **`bfc run <id>` also starts stopped Crewmates.** Not chosen: the runner is started for many reasons, also by the First mate, and a stop would not last.
- **Words as Messages of the plan.** Not chosen: they are about one session in one clone. What matters of them later is in the Handoff.

## Consequences

- The sessions of Tasks get their prompt through the input, not as an argument; every other session starts as before.
- A session can have more than one result. Each counts as a turn of its own in the usage log, and the Handoff has the answers of all of them.
- Whether words widen a Task is judged by a model, so it can be wrong; the plan check and the Change review still compare the change with what was approved.
- Steering in the TUI, pictures with the words, and words to the Change review or the Grill are not there.
