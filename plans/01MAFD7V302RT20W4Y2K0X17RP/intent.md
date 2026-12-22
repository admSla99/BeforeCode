---
title: "Desktop app: show what a plan in progress does or waits for"
labels: [desktop-app, autonomy]
---

## Problem

> T1 az T3 sa dokoncili plan ale je stale in progress a ja nikde nevidim co sa stalo aky je status na co sa caka alebo nieco co je potrebne odomna

A plan in the Desktop app says only `in-progress` (#294). It looks the same while an agent works, while a Task waits for an answer, after the runner stopped, and when only the merge is left. The developer cannot see what goes on, why nothing goes on, or what to do next.

## Who it is for

Developers who let the runner implement their plans and follow them in the Desktop app.

## How we know it worked

- An open plan that is approved or in progress says in one line what goes on or what it waits for, whether it waits for the viewer, and which command takes it on.
- The line follows the runner while the app is open, without a click.
- `bfc show` says the same in a terminal, so agents and the First mate can read it too.

## Out of scope

- Buttons that start or stop the runner.
- The list of Tasks and Handoffs in the app (plan `bfc-h8x2`).
- Noticing every local write in the Inbox (plan `bfc-n5et`).
- The phase in the list of plans, the Inbox and the TUI.
