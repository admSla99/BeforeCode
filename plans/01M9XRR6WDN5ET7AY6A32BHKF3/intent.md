---
title: "Desktop app: notice writes to the local Plans ref"
labels: [desktop-app, cli]
---

## Problem

The Desktop app reloads its plans only after `bfc sync` pulls something new from the remote, or after its own writes. An agent in a terminal of the same clone writes to the local Plans ref (`bfc claim`, `bfc handoff`, `bfc ask`, `bfc check record`), and a pull brings nothing then, so the app keeps showing the old state until the developer reopens the plan or the agent pushes and another sync runs. For a developer who watches their agents work this is the moment the app is most wrong.

The TUI solves it with a Watcher that reads the tip of the local Plans ref every 2 seconds and reloads when it moved. The Desktop app may read plans only through `bfc … --json` (ADR 0027), and no command prints the tip.

## Who it is for

Developers who keep the Desktop app open while agents work in the same clone.

## How we know it worked

- A write to the local Plans ref by another process shows in the open Desktop app within a few seconds, without a sync and without a click.
- The app reads the tip through `bfc`, never through `git` or `internal/store` directly.
- Nothing is reloaded while the tip does not move.

## Out of scope

- Watching while the window is not focused (plan "Desktop app: system notifications").
- Changes to the TUI's Watcher.
