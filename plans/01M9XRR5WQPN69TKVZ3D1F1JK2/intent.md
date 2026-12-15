---
title: "Desktop app: the Inbox as the start screen"
labels: [desktop-app, cli]
---

## Problem

The Desktop app opens on a bare table of plans (ID, title, state, author). A developer who lets agents write the code wants to know first what waits on them: reviews they may approve, Questions addressed to them, Findings on their plans, and what their agents are doing. The TUI answers that on its start screen, the Inbox; the Desktop app does not, so the developer opens the TUI or reads every plan.

`bfc inbox --json` prints only Ready for you (Findings, reviews, Questions). The work part of the Inbox (Your work, Ready for an agent, Paused) is computed by `core.WorkOf` inside the TUI adapter and is not printed by any `--json` command.

## Who it is for

Developers and reviewers who use the Desktop app, especially those who run several agents and need one place that says what needs them now.

## How we know it worked

- The Desktop app opens a repository on an Inbox with the same sections and the same items as the TUI's Inbox for the same clone and git author.
- Clicking an item opens its plan; the plan list is one click away.
- The Inbox reloads after every sync that brings changes.
- `bfc inbox --json` also prints the work part, computed by `core.WorkOf`, so no client repeats the rule.

## Out of scope

- Claiming a Task and acknowledging a plan check from the Desktop app (ADR 0027: Tasks, Claims and the plan check stay in the TUI and the CLI).
- Changing what the TUI's Inbox shows or the text output of `bfc inbox`.
- System notifications (plan "Desktop app: system notifications").
