# ADR 0050: The usage of the sessions bfc starts stays in the clone

Date: 2026-12-23. Status: accepted. Decided by the maintainer with plan bfc-h5m2 (#301). Amended by [ADR 0060](0060-a-question-without-a-plan-and-a-cost-limit.md) on 2026-12-25: a line names the Crewmate for a question that it is of.

## Context

`bfc` starts Claude Code sessions for Tasks, reviews, checks, the Grill, Threads and the First mate, on the developer's own account. Claude Code reports what each turn used, and `bfc` dropped it, so nobody could say what a plan cost or which role to make cheaper.

What Claude Code 2.1.356 reports is easy to read wrong. In a resumed session `total_cost_usd` and `modelUsage` are sums of the whole conversation; `model_usage_since_last_result` is the turn alone. The First mate, the Grill and a resumed Task all resume. A turn may also use a small helper model beside the one `bfc` names.

## Decision

- **One line per session in the clone.** Every session `bfc` starts appends one JSON line to `.git/beforecode/usage.jsonl` in the common git directory, which the worktrees of the clone share: an ID, the time, the role, the Short ID, the Task, the duration, and per model the tokens (input, cache read, cache write, output) and the cost. It holds no prompt, command or answer, and names no person.
- **The usage is that of the turn.** The Claude adapter reads `model_usage_since_last_result`. An older Claude Code does not print it: then `modelUsage` counts for a new session, and a resumed one has no usage, because a sum of earlier turns would count them again.
- **A session that reported nothing has a line too**, with `reported: false`: one that was stopped, or that ended without a report. `bfc` itself may end before a session does, as after Ctrl-C, so each session has a file in `.git/beforecode/usage-open/` from its start until its line is written; a file that stays counts as a session that reported nothing, and so does one of a session that still runs. `bfc usage` counts these, so that a sum does not look complete when it is not.
- **The caller names the role, not the adapter** ([ADR 0044](0044-the-first-mate.md), decision 7). Every session starts through one function in `cmd/bfc`, which writes the line before the caller learns that the session ended, because a caller may end the process with it.
- **The log never stops a session.** A line that cannot be written is lost without a word.
- The cost is what Claude Code reports, at API list prices, also for an account with a subscription.

## Considered options

- **In the Plans ref**, as an Event or in the Handoff. The team would see it, but it says how one developer's account is used, it grows with every turn of a conversation that belongs to no plan, and it is no part of the contract the plan is.
- **Read Claude Code's own session files.** Their format is not documented, and they do not say which plan or role a session was for.
- **A table in the index.** The index is a disposable cache of the Plans ref ([ADR 0005](0005-index-cache.md)): deleting it would lose the numbers.
- **A local log (chosen).**

## Consequences

- The numbers of a plan that two developers worked on are in two clones. Nobody can add them up without asking the other.
- Sessions that a developer opens are not counted, also when they work on a plan with the pasted Implementation prompt.
- The log grows by about 300 bytes for each session, and nothing removes old lines.
- There is no cost limit; one could read this log.
