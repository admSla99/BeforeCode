---
title: CLI support for the review discussion (plain comments, AI turn outside the TUI)
labels: [desktop-app, cli]
---

## Problem

The desktop review app reaches plans only through the CLI, and two things it needs exist only partly (GitHub #174). `bfc ask` requires `--to`, so a developer cannot simply comment on a plan or a section: every new Thread becomes a Question. And a Question to `ai` is answered only when the TUI starts the thread turn (ADR 0022); no command lets another client start it.

## Who it is for

Developers reviewing a plan in the desktop app who want to comment without asking anyone, and to get Claude Code's answer to a Question about the plan; also scripts and other clients.

## How we know it worked

- A developer can post a comment on a plan, or on one part of it, that addresses nobody; it shows in `bfc show` and the TUI, is never open and never blocks approval.
- One `bfc` command answers an open Question to `ai` with a reply written by the agent, using the same code path as the TUI, and prints the reply with `--json`.
- Both fail with a clear message on wrong input, and the AI command when `claude` is missing.

## Out of scope

- The desktop app itself.
- Changing how the agent answers (`bfc prime thread`) or which tools it may use.
