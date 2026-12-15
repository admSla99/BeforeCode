---
title: "Desktop app: request changes"
labels: [desktop-app, cli, adr]
---

## Problem

A review in the Desktop app can end only in an Approval: ADR 0027 made approve the only Gate it offers. A reviewer who disagrees with a plan can write comments, but cannot send the plan back to its author; they must open the TUI or run `bfc request-changes` in a terminal. A review that can only say yes is half a review, and it is the reason people without the TUI cannot review on their own.

The maintainer decided that the Desktop app offers request changes too. ADR 0027 must say so.

## Who it is for

Reviewers who use the Desktop app, and plan authors who then get the reason in the Discussion.

## How we know it worked

- A reviewer who may request changes now (the `request-changes` action of `bfc show --json` is allowed) sends the plan back to draft from the Desktop app with a required reason; the reason shows in the Discussion.
- Someone who may not sees why, from `bfc`'s reason, as with approve.
- A new ADR records the decision and ADR 0027, `docs/design.md`, `CLAUDE.md` and `desktop/README.md` say that the Desktop app offers approve and request changes.

## Out of scope

- The other Gates (submit, withdraw, close, done) in the Desktop app.
- Changes to who may request changes (`core.CheckRequestChanges`) or to the TUI.
