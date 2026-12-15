---
title: "Desktop app: the Tasks and Handoffs of a plan"
labels: [desktop-app]
---

## Problem

Once a plan is approved, agents claim its Tasks, work on them and leave Handoffs. The Desktop app shows none of this: a plan in progress looks the same as an approved one, and a reviewer cannot see which Task is done, which one an agent holds and what the last Handoff said. `bfc show --json` already prints `tasks` and `handoffs`; the app ignores them.

## Who it is for

Developers who follow the agents implementing their plans, and reviewers who want to see how far an approved plan got before they look at its pull request.

## How we know it worked

- A plan with Tasks shows them in the Desktop app in `plan.md` order, each with its state (open, claimed, Paused, completed) and its holder, marked as an agent with its harness when an agent holds it.
- Each Task shows its Handoffs, oldest first, with author, time, done or released, and the note.
- The plan header shows progress, such as "3 of 5 Tasks done".
- The view follows the plan: after a reload it shows the new state.

## Out of scope

- Claiming, releasing or handing off a Task from the Desktop app (ADR 0027).
- Starting an implementation run.
- Changes to `bfc` or the TUI.
