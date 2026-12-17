# ADR 0039: A completing Handoff carries Evidence of its Task

Date: the day it merges. Status: accepted. Decided by the maintainer after a Grill of the questions in #227. Adds fields to the Handoff of [ADR 0013](0013-data-format-v2.md); the data format stays v2.

## Context

A Handoff note says in prose which checks ran, by convention (`docs/design.md`); `bfc handoff` does not read it. Nobody can tell from `bfc` whether a Task was verified, and a check the agent only claims to have run looks the same as one it ran. The Change review ([ADR 0040](0040-a-change-review-before-the-pull-request.md)) and the person who reads the plan before merging (#234) need Evidence they can trust without the agent's disk.

## Decision

- `bfc evidence run -- <command>` runs a check in the Task's worktree and records a reading: the command, its result (`passed` or `failed`, from the exit status) and the end of what it printed. `bfc evidence run --rejects -- <command>` records the run of a new test against code it should reject; that reading passes when the command fails.
- `bfc handoff --done` copies the readings made since the Task's Claim into the Handoff's front matter as a list `checks`, each with `command`, `result`, `rejects` (true for a run against code the test should reject) and `output`. The agent never types a result.
- `bfc handoff --unchecked "<claim>"` records a claim the agent did not check, with the result `unchecked`. An unchecked claim never counts as passing.
- `bfc handoff --not-done "<item>"` records, in a list `not_done`, what the Task leaves undone.
- `output` holds the end of the output, at most 40 lines and 4 KB per check. Larger files, such as screenshots and full logs, stay in the clone under `.git/beforecode/evidence/<Short ID>/T-<n>/`; the Handoff lists each one in `files` with its name and `sha256`, never its content. The plans ref never carries them.
- `bfc handoff --done` refuses a completing Handoff without a reading. `--no-checks "<reason>"` records it with the reason, and an empty reason is refused, as with `bfc done --skip-check` ([ADR 0035, required and automatic plan check](0035-required-and-automatic-plan-check.md)).
- This is not data format v3 and needs no `bfc migrate`. The fields are additive: an older `bfc` ignores front-matter fields it does not know and shows the note as before. A Handoff written before this ADR is read as one with no Evidence recorded, and `bfc show` says so.
- `bfc show`, `bfc show --json` and the tasks tab show the Evidence of each Handoff (#228).

## Considered options

- **Prose only, as today.** Nothing reads it, and a claim looks like a reading.
- **Results the agent types into `bfc handoff`.** Typed, but still a claim.
- **Whole logs and screenshots in the plans ref.** Every clone downloads them forever; #227 keeps large files out of the plans ref.
- **Only file names and their hashes.** Another clone sees that a check failed, not why.
- **Readings that `bfc` records, with the end of each output in the Handoff (chosen).** A reviewer in another clone sees what ran and why it failed, and the plans ref grows by a few KB per check.

## Consequences

- `CONTEXT.md` gains **Evidence**: what a completing Handoff records about its Task, namely the readings `bfc evidence run` made, unchecked claims, files kept in the clone, and what is not done. The `Handoff` entry points to it.
- `bfc prime implement` and the `implement-task` skill (#229) tell the agent to run its checks through `bfc evidence run`, and to run each new test once with `--rejects` against the code it should reject.
- The Change review and the summary before merge (#234) read the Evidence instead of the prose.
