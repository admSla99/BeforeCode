---
title: Start implementing a plan in Claude Code from bfc
labels: [tui, agent]
---

## Problem

When a plan has an Intent, a `plan.md` and Tasks, the person still has to work out by hand how to get an agent to implement it: open Claude Code, remember to say which plan, and hope the agent runs `bfc prime implement`, claims a Task and hands it off. Nothing in `bfc` turns "this plan is ready" into "an agent is working on it".

Two ways should start the work from the Tasks part of the plan in `bfc`:

1. **A ready-to-paste prompt.** A prompt the person copies with one key and pastes into Claude Code. It names the plan by its Short ID and carries the instructions the agent needs to do it right: run `bfc prime implement <id>` and follow it, one Task at a time, Claim before work, Handoff and `bfc push` after, record deviations with `bfc ask`, and leave the Gates to people.
2. **Implement non-interactively.** An action that, after the person confirms, runs the same prompt through `claude -p` in this repository, so the implementation runs without an interactive Claude Code session.

## Who it is for

The developer who wrote or approved a plan and wants an agent to implement it now, without writing the prompt themselves. Reviewers benefit because the work starts the same way every time and follows `bfc prime implement`, so Claims and Handoffs are recorded.

## How we know it worked

- On a plan that has Tasks and may be implemented, the Tasks part of the plan detail offers "copy implementation prompt". Pasting the copied text into a fresh Claude Code session in this repository makes the agent claim a Task of that plan and work on it as `bfc prime implement` says, without any other words from the person.
- The same place offers "implement non-interactively". After a confirmation that shows what will run, `claude -p` starts with that prompt; when it ends, the plan shows the Claims and Handoffs it made.
- Both are offered only when the plan may be implemented now (approved or in-progress, with open or Paused Tasks), and only to people, not inside an agent.

## Out of scope

- Harnesses other than Claude Code.
- Running several agents in parallel, scheduling, or watching a run live from the TUI beyond its start and end.
- Switching the branch for the person; `bfc start` stays the explicit step it is today.
- Changing how `bfc prime implement`, Claims or Handoffs work.
