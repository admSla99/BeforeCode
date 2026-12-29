# ADR 0062: The runner works several plans at once

Date: 2026-12-28. Status: accepted. Decided by the maintainer in the Grill of plan bfc-ayas. Amends [ADR 0037](0037-the-runner.md) (one runner still, but all its plans at once), [ADR 0055](0055-crewmates.md) (the sessions after the last Task stay no Crewmates, but wait and count like them) and [ADR 0061](0061-room-and-the-limit-of-the-subscription.md), which rejected several plans at once, and whose line for room and decision 12 it extends.

## Context

The runner worked one plan and took the next from its queue when that one was done, through its Change review and pull request. A small approved plan waited for a large one, although the computer had room for more Crewmates. ADR 0061 left several plans at once out; the maintainer reopened it.

## Decision

1. **One runner per clone works all its plans at once**, each in a run of its own. A plan handed to a live runner starts at once. A failed or stopped plan does not end the others; a lost lock and an interrupt end all. There is no limit and no setting for how many: room alone decides.
2. **What the plans share is serialized** by one lock in the process: Claims, worktrees, merges, writes to the Plans ref, pushes and the git work after the last Task. It is never held during an agent session, a wait for room or a wait at the limit, else one plan would stop all.
3. **Plans take turns for room.** Crewmates for a question stay first. Then the next is the Task or step of the plan with the fewest at work, and among equals the one that waits longest. A plan takes only its own entries out of the line.
4. **The steps after the last Task take room.** The reviewer session, each fix session and the session for the pull request ask for room before they start, count in it as one Crewmate of their plan while they run, and give it back when they end. While one waits it is shown as Queued, and when nothing of the clone works it starts whatever the reading says. The plan check takes none, nor does `bfc review` run by hand.
5. **A new runner goes on with what the last one left**: every plan that was running when it died, every plan that Ctrl-C or SIGINT interrupted, and the queued ones. A plan stopped with `bfc run stop` stays stopped. One that is no longer approved or in progress is skipped. A runner that lost its lock writes no state over that of the new one. Plans that wait for an answer or at the limit wait as before.
6. **Two plans may change the same files.** Both run, each with its own Change review and pull request, and the conflict is solved on the second pull request.
7. **Each line the runner prints about a plan names its Short ID**, as `T-1` alone no longer says which plan it is.

## Considered options

- **One plan at a time, as before** (ADR 0061). Reversed: the computer stands idle while an approved plan waits.
- **A runner per plan.** Not chosen: the lock of the clone, the queue and the line for room stay as they are with one, and more processes were not the goal.
- **Room in the order the Tasks began to wait**, or **to the plan started first.** Rejected in the Grill: a new small plan would stand behind all of a large one.
- **Steps that start at once and count for nothing**, or **one step at a time.** Rejected in the Grill: with several plans several of them can run beside the Crewmates.
- **Hold a plan back for the files it changes, or let one say that it waits for another.** Rejected in the Grill: nothing is added for conflicts.

## Consequences

- Git work of all plans goes one after another, so a slow push holds back the Claims and merges of the others.
- A plan branch starts at the HEAD of the developer's checkout, so a plan does not see the unmerged work of another.
- `bfc run`, or anything else that starts a runner, also takes up the plans an earlier one left, which nobody asked for at that moment. `bfc run stop` keeps one from that.
- A runner of an older `bfc` that is still alive after an update works one plan at a time until it ends.
