# ADR 0058: A Crewmate reports, and stuck work goes to the First mate before the developer

Date: 2026-12-24. Status: accepted. Decided by the maintainer in #312 and in plan bfc-g5ya (#325), the fourth slice of #312. Amends [ADR 0036](0036-a-worktree-per-task.md) (a conflict goes back to its session), [ADR 0037](0037-the-runner.md) and [ADR 0047](0047-a-blocked-task-waits-for-its-answer.md) for the sessions of Tasks, [ADR 0044](0044-the-first-mate.md), decisions 3 and 6, [ADR 0055](0055-crewmates.md), decision 2, [ADR 0056](0056-the-first-mate-wakes-when-nobody-else-goes-on.md), decision 1, and [ADR 0057](0057-steer-and-stop-a-crewmate.md), decision 5. Amended by [ADR 0060](0060-a-question-without-a-plan-and-a-cost-limit.md) on 2026-12-25: `bfc` writes a report `limit`, which wakes nobody (decision 7). Amended by [ADR 0061](0061-room-and-the-limit-of-the-subscription.md) on 2026-12-27: a refusal at the limit of the subscription is no report and wakes nobody, and one for used up credits is the report `spend`, which wakes nobody either (decision 7).

## Context

Every failure and every missing decision of a Crewmate made its Task Blocked at once, an item in the developer's Inbox, also when the plan or the Crewmate itself had the answer. The First mate, who knows the plan, was not told. A session that forgot its commit cost the developer a look at the log.

## Decision

1. **A Crewmate ends each turn with a report**: `bfc crew report done`, `stuck` or `decision`, the last with a Question and its options as in `bfc ask`. It works only in the session of a Task, which it knows from the mark of the session (`BFC_RUN`). The last report of a turn counts; reports are never changed or deleted by age. `bfc handoff` is refused there and names the report: the runner writes every Handoff of a Crewmate. An agent that a developer runs with the pasted prompt still uses `bfc handoff` and `bfc ask`.
2. **What is missing is asked once.** A turn without a report, or `done` with uncommitted changes or no commit, gets one more turn of the same session that says what is missing, once for each Claim. Then, and at once for a session that ends with an error, `bfc` writes the report `stuck` itself.
3. **A stuck Crewmate waits for the First mate with everything it has.** Its Claim, session, worktree and changes stay, there is no Handoff, and nothing is in the Inbox. Other Tasks go on. Words start it again, as a stopped one; `bfc run <id>` does not.
4. **Without a First mate it is Blocked at once.** A clone has one once the Desktop app or `bfc firstmate` ran in it, which leaves a snapshot in `.git/beforecode/firstmate`. With one and the app closed, a stuck Crewmate waits until the app opens; `bfc work`, `bfc crew status` and the tasks tab of the TUI say so and name `bfc crew steer`.
5. **Blocked is what it was** (ADR 0047): `bfc` releases the Task with the report as the Handoff of an agent. For `decision` the same commit has the Question to the plan author, which the Handoff names, so that it is never asked twice. The Inbox, the answer and the stronger model of [ADR 0041](0041-a-stronger-model-for-a-blocked-task.md) need no change, and nothing is retried on another model without a person's press.
6. **A merge conflict goes back to the Crewmate whose Task conflicts**, once for each Claim: its session gets the files and the plan branch, merges that branch into its own, resolves the files, checks again and reports. The merge is tried again only with a reading of `bfc evidence run` made after the conflict, or with `bfc crew report done --no-checks "<reason>"`, because the resolved work is not what was checked before. A second conflict, or `done` without either, makes it stuck with the files in the report. The First mate is not told of the first conflict. A Task that a person completed has no session, so its conflict ends the work on it as before.
7. **A report `stuck` or `decision` wakes the First mate, `done` does not.** The runner goes on by itself after `done`, so the First mate wakes once when it finished the whole plan: every Task merged, after the Change review and the pull request. This is narrower than #325 asked, by the maintainer's decision. The crewmates are of this clone, so it does not matter who authors the plan. A turn, woken or not, is told of every report since the last one that succeeded; of `done` once the work is merged, and of the others once the turn that they end is over, because the session goes on for a moment after its report. A report whose Crewmate went on since, by words of the developer, is told but starts no turn.
8. **The First mate helps once, and `bfc` counts.** When it says something to a stuck Crewmate, `bfc` notes the Claim; stuck again under that Claim, the Task is Blocked at once. A new Claim and words of the developer give a new attempt. When the turn that was told ends without words to the Crewmate, `bfc` itself makes the Task Blocked, so "this is the developer's decision" needs no command and nothing is lost when the model forgets it. A turn that failed changes nothing.
9. **In a wake the First mate says something only to a stuck Crewmate** whose attempt is not used; `bfc crew steer` refuses the rest. In a turn that answers its developer it steers as before.
10. **The Desktop app looks for reports also without the focus**, every 15 seconds while a crewmate works or is stuck or the runner is at the last steps of a plan, and queues one wake for what is new. It does not try the same report or finished plan twice, so a turn that fails does not repeat without end; the next opening does. While nobody is at work it looks once a minute, because a runner may be started from a terminal.

## Considered options

- **Read the end of a session as before and wake the First mate for what it left.** Not chosen: `bfc` cannot tell a Crewmate that needs a decision from one that forgot its commit, and the First mate would have to read the log each time.
- **Keep `bfc handoff` and `bfc ask` for a Crewmate that is stuck.** Not chosen: a Handoff gives the Claim up and a Question is at once in the Inbox, before the First mate could help.
- **Block a stuck Crewmate after some time while the app is closed.** Not chosen: nobody would be there to read it, and the TUI and the CLI show it already.
- **Send a session back until it reports.** Not chosen: a session that does not follow would cost turns without end.
- **Let `bfc` or the First mate resolve a conflict.** Not chosen: the Crewmate knows what its change is for, and the First mate edits no files.
- **Wake for each `done`.** Not chosen by the maintainer: the First mate has nothing to do until the plan is finished, and each turn costs money.
- **A command with which the First mate gives a decision to the developer.** Not chosen: a turn that forgets it would leave the Crewmate waiting.
- **As many attempts as the First mate wants.** Not chosen: two models could go on without end, and the developer would hear late.

## Consequences

- A stuck Crewmate in a clone with a First mate is not in the Inbox and wakes nobody else, so it depends on the app being opened.
- A session that ends because the limit of the subscription is used up is stuck too, until #323.
- The Change review, the session that opens the pull request, the Grill and the plan check are not Crewmates and do not report.
- The note of a completing Handoff is still the last answer of the session, not the text of the report.
