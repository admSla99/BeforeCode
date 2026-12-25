# ADR 0045: For `i`, bfc completes the Task after it merged the commits

Date: 2026-12-18. Status: accepted. Refines [ADR 0036](0036-a-worktree-per-task.md) for #217.

## Context

ADR 0036 says a merge conflict releases the Task with a Handoff that names the files. A Task that its agent already handed off with `--done` is completed, and only a claimed Task can be released ([ADR 0013](0013-data-format-v2.md)). So the conflict could not be reported as a Handoff if the agent completed the Task first.

## Decision

- The session of `i` commits on the Task's branch and does not run `bfc handoff --done`. After the session `bfc` merges the commits into the plan branch, and only then writes the completing Handoff, with the session's last answer as its note. On a conflict it writes a released Handoff that names the files instead, since [ADR 0058](0058-crewmates-report.md) only when its session did not resolve them.
- A session that wants to Pause its Task still runs `bfc handoff` without `--done`; `bfc` then keeps the worktree and ends the run.
- The Handoffs written for a session carry `agent: claude-code`.
- While a checkout holds the plan branch, `bfc` writes the completing Handoff without merging; the next run merges the Task first.

## Consequences

- The pasted Implementation prompt (`p`) is unchanged: there the agent hands off itself.
- Evidence in a Handoff (ADR 0039) must be recorded by `bfc` for the Tasks of `i` as well, when that lands.
