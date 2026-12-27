# ADR 0061: Crewmates start when the computer has room, and wait when the subscription's limit is used up

Date: 2026-12-27. Status: accepted. Decided by the maintainer in #312 and in the Grill of plan bfc-8dfc (#323). Amends [ADR 0037](0037-the-runner.md) (`run.parallel` limits nothing any more), [ADR 0055](0055-crewmates.md) (the state Queued) and [ADR 0060](0060-a-question-without-a-plan-and-a-cost-limit.md), decision 9 (questions are counted).

## Context

The runner started at most `run.parallel` Crewmates at once, 2 by default, whatever the computer could carry: a strong one stood idle and a weak one was overloaded. Crewmates for a question were processes of their own that nothing counted.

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

## Considered options

- **A new upper limit in place of `run.parallel`.** Rejected (#312, decision 7): any number is wrong for some computer.
- **Several plans at once in the runner.** Not here: it stays with one plan at a time.
- **Stop or slow a running Crewmate when room runs out.** Rejected: its work would wait half done.

## Consequences

- What was just started is counted for one clone. The Crewmates of another clone count once a reading includes them, so two clones that start at the same moment can start more than fits.
- A computer with one logical processor usually runs one Crewmate, at most two.
