---
title: Finishing the Grill writes or adapts plan.md without asking
labels: [tui, grill]
---

## Problem

After the last Question of a Grill, the author has to steer the end by hand and is asked to confirm more than once. `f` only runs the summary turn; `w` then starts writing `plan.md`; when `plan.md` already exists, the screen asks "Replace it with the agent's version? (y/n)", and `bfc prime plan` together with the `write-plan` skill tell the agent to ask the author before it changes a written `plan.md`. When the author grills an existing plan, the answers are meant to change that plan, so these questions only slow them down.

## Who it is for

Plan authors who grill a new or an existing plan in the TUI.

## How we know it worked

- In a Grill of a plan without `plan.md`, `f` (or `ctrl+f`) leads to a stored `plan.md` with no further key and no question to the author.
- In a Grill of a plan with a written `plan.md`, `f` leads to a `plan.md` adapted to the Grill's answers: the agent builds on the existing text, keeps its `AC-n` and `T-n` IDs, and stores it with no further key, no y/n question and no question in its turn.
- Afterwards the app returns to the plan detail on `plan.md`, as it does now after the save.

## Out of scope

- How the Grill asks its rounds, skipping Questions and the rule that `f` with open Questions lists them first (ADR 0019).
- Writing or revising `plan.md` outside the Grill (`bfc edit`, `bfc prime plan` used on its own by a developer in the chat).
- Gates: an approved plan whose `plan.md` changes returns to review as it does today.
