---
title: "Desktop app: submit a plan"
labels: [desktop-app, cli, adr]
---

## Problem

A plan author who reads their draft in the Desktop app cannot send it to review there: ADR 0027 keeps submit in the TUI and the CLI. They must leave the app, open the TUI or a terminal and run `bfc submit`, and only then come back to approve it (under self-approval) or wait for reviewers. The Desktop app shows the draft but cannot move it forward, which makes it useless as the author's own place to finish a plan.

The maintainer decided that the Desktop app offers submit. ADR 0027 must say so.

## Who it is for

Plan authors who use the Desktop app, and teams with `approval.required_approvals: 0`, where the author submits and then approves their own plan.

## How we know it worked

- The author of a draft with a valid `plan.md` submits it from the Desktop app; the plan is in review and the approve box follows.
- Someone who may not submit (not the author, no `plan.md`, problems in `plan.md`, not a draft) sees `bfc`'s reason and no button.
- A new ADR records the decision, and ADR 0027, `docs/design.md`, `CLAUDE.md` and `desktop/README.md` list submit among the Gates of the Desktop app.

## Out of scope

- Withdraw, close and done in the Desktop app.
- Writing or editing `plan.md` in the Desktop app.
- Changes to the rules of submit (`core.CheckSubmit`) or to the TUI.
