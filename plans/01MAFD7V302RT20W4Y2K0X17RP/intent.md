---
title: "Desktop app: a Tasks pane that shows what is worked on and what waits"
labels: [desktop-app, autonomy]
---

## Problem

> T1 az T3 sa dokoncili plan ale je stale in progress a ja nikde nevidim co sa stalo aky je status na co sa caka alebo nieco co je potrebne odomna

> pas musi byt viditelny samostane. tak ako to riesi napr infinitary ... ta cast na pravo kde je vidno ake ulohy sa vykonavaju. moze to byt ako click to open cize mal by sa dat pane aj skryt.

The Desktop app shows no work that goes on (#294). A plan says only `in-progress`, whether an agent works, a Task waits for an answer, the runner stopped, or only the merge is left. The developer cannot see which Tasks are worked on, why nothing goes on, or what to do next.

## Who it is for

Developers who let the runner implement their plans and follow them in the Desktop app.

## How we know it worked

- A pane on the right shows the work of all plans, whatever else the app shows: what waits for the developer, what is worked on, what is queued, what nobody has started and what is done.
- A Change review and the opening of the pull request show as rows of their plan, so a plan never looks idle while the runner works on it.
- Each plan says in one line what goes on or what it waits for, and which command takes it on.
- The pane follows the runner without a click, and the developer can hide it and open it again.

## Out of scope

- Buttons that start or stop the runner, or claim a Task.
- The Handoffs of a Task (plan `bfc-h8x2`).
- Reloading the Inbox and the open plan on every local write (plan `bfc-n5et`).
- Sessions outside the runner, such as a Grill or a plan check (#296).
- A pane in the TUI.
