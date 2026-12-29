# ADR 0061: Crewmates start when the computer has room, and wait when the subscription's limit is used up

Date: 2026-12-27. Status: accepted. Decided by the maintainer in #312 and in the Grill of plan bfc-8dfc (#323). Amends [ADR 0037](0037-the-runner.md) (`run.parallel` limits nothing any more), [ADR 0055](0055-crewmates.md) (the state Queued) and [ADR 0060](0060-a-question-without-a-plan-and-a-cost-limit.md), decision 9 (questions are counted). Adds the key `auto_resume` to the personal file of [ADR 0051](0051-what-a-session-starts-with.md) and a command to those of [ADR 0044](0044-the-first-mate.md). Amended by [ADR 0062](0062-the-runner-works-several-plans-at-once.md) on 2026-12-28: the runner works several plans at once, which take turns for room, and the steps after the last Task take room too (decisions 4, 5 and 12).

## Context

The runner started at most `run.parallel` Crewmates at once, 2 by default, whatever the computer could carry: a strong one stood idle and a weak one was overloaded. Crewmates for a question were processes of their own that nothing counted.

When the limit of the Claude subscription was used up, a Crewmate counted as stuck, or its Task as Blocked, and a Change review as a failed round. That woke the First mate, whose turn needs the same subscription, and the work stood until a person started it again, although it only had to wait.

## Decision

1. **A Crewmate starts when the computer has room for it, and there is no other limit.** It needs 0.5 of a logical processor and 2 GiB of memory. `bfc` watches the whole computer for one second. 80 % of the idle logical processors may be taken, and of the available memory what is left after 512 MiB or a tenth of the installed memory, whichever is more. The numbers are those of Infinitary (#312).
2. **`internal/room` reads it without cgo**: `/proc` on Linux, `kernel32.dll` on Windows, and `top`, `sysctl` and `vm_stat` on macOS. A reading that fails says so; it never counts as room or as none.
3. **All starts of a clone go through one file**, `.git/beforecode/run/room.json`, changed under a lock, because the runner and the questions are separate processes. A Crewmate that just started is not in a reading yet, so it counts with all that it needs until a reading that began at least 10 seconds after its start. So a reading with room for three starts three, not ten.
4. **One Crewmate always starts.** When none of the clone works, the first in the line starts whatever the reading says, also when it failed: else a busy or a small computer would never do anything.
5. **Questions stand before Tasks that have not started**, each group in the order it came: a developer waits for the answer. No running Crewmate is stopped for lack of room.
6. **One that waits is Queued**, with the reason and since when. A Task is claimed only once it has room, so another clone can still take it. A Crewmate that goes on after words or a stop asks for room as a new one does; a further turn of a running one, such as for a merge conflict, does not.
7. **An entry means nothing once its process is gone**, which `bfc` knows by the lock of that process. So a runner that died holds no room.
8. **`run.parallel` is read and checked, but does nothing.** `bfc doctor` says to remove it. A config with it stays valid, so that nobody has to change it at once.
9. **Queued Crewmates stand in a field of their own in `bfc crew status --json`**, so that an older Desktop app, which does not know the state, shows no wrong one.
10. **The adapter names the cause of a refusal**, from the last top-level `rate_limit_event`: `rejected` for `five_hour` or a `seven_day…` window is the limit of the subscription, with the reset when it is named; `rejected` for anything else is used up credits or a spending cap. A window that is `rejected` under a top-level `allowed` means nothing: Claude Code goes on with other means then.
11. **At the limit of the subscription a Crewmate waits and loses nothing.** Its Claim, session, worktree, changes and unread words stay; there is no Handoff and nothing is Blocked, and the First mate is not woken. Until the reset nothing else of the clone starts, as it would be refused too. Sessions that run go on. The mark is `.git/beforecode/run/limit.json`, shared by the runner and the questions.
12. **The Change review, its fix session and the session for the pull request wait in the same way.** A refused review is no round. A refused fix session goes on in its session with its changes.
13. **The developer resumes, all at once**, with `bfc crew resume`: nothing that waited starts by itself at the reset. It is one item that waits for them, however many Crewmates wait. When the limit is still used up, the first refusal makes everything wait again.
14. **Used up credits and spending caps stop a Crewmate** (`stopped_by: spend`) with the message of Claude Code: no reset helps there, so nothing but words starts it again.
15. **Auto resume is the developer's own, and off.** `bfc config set crewmate.auto_resume on` makes work go on by itself, also what waits already. It spends the subscription that the developer uses too, so a team file with the key is refused, and no agent can set it.
16. **With it one session tries for all**, at the known reset or 30 minutes after the last refusal. Its first tool call or answer ends the limit and starts the rest; a refusal makes it wait again. So a limit that is still used up costs one refused turn, not one for each Crewmate.
17. **Auto resume lives in the processes that wait**: the runner and the questions stay alive instead of ending. There is no timer of the system and no daemon (ADR 0008). Work whose process died waits for the developer and stands in the Inbox again. So does work whose try is interrupted, by Ctrl-C or a lost lock, before it got an answer (#345): the try ends with its session, also while the process lives on, so that other work may try, and the work keeps its place. Only `bfc run stop`, `bfc crew stop` and any other end of the try take it out.
18. **The First mate resumes only in the developer's words** (`--words`, checked as in [ADR 0049](0049-gates-in-the-developers-words.md) against the message its turn answers), so never in a wake. Every other agent is refused.

## Considered options

- **A new upper limit in place of `run.parallel`.** Rejected (#312, decision 7): any number is wrong for some computer.
- **Several plans at once in the runner.** Not here: it stays with one plan at a time.
- **Go on by itself after the reset, always**, as #323 (AC-6, AC-7) and #312 (decision 8) had it. Changed by the maintainer in the Grill: a person resumes.
- **Take the limit from the text of the answer.** Rejected: the event has fields for it.
- **Stop or slow a running Crewmate when room runs out.** Rejected: its work would wait half done.

## Consequences

- What was just started is counted for one clone. The Crewmates of another clone count once a reading includes them, so two clones that start at the same moment can start more than fits.
- What Claude Code prints on a refusal is an assumption: only an event that allows was recorded (`internal/agent/claude/testdata/README.md`). When it is wrong, a refused session fails as before, with a Handoff.
- The runner ends when all its work waits at the limit, so `bfc crew resume` starts a new one.
- A computer with one logical processor usually runs one Crewmate, at most two.
