---
title: Approve a plan with a note from the desktop app
labels: [desktop-app]
---

## Problem

A review ends with an Approval, but a reviewer using the desktop app would have to switch to the TUI to give it (GitHub #178). The reference screen in #83 has a box at the bottom of the plan to approve it with an optional note.

## Who it is for

Reviewers who read and discuss plans in the desktop app, and plan authors waiting for their Approval.

## How we know it worked

- A reviewer who may approve sees the box, approves with or without a note, and the plan's new state shows at once; the Approval and the note reach the other clones after sync.
- The author does not see the box unless self-approval applies, and an open Question hides it with the reason.

## Out of scope

- The other Gates (submit, request changes, withdraw, close, done); they stay in the TUI and CLI.
