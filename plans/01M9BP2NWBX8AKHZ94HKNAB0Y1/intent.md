---
title: Ask Claude about a part of the plan from the desktop app
labels: [desktop-app, ai]
---

## Problem

While reviewing, a developer often wants an explanation or a second opinion on one part of a plan (GitHub #175). Today that means opening a terminal or the TUI and asking there. The desktop app should send the question about the selected part to Claude Code and show the answer in the discussion, where the other developers see it too.

## Who it is for

Developers reviewing a plan in the desktop app, and their teammates, who read the AI's answers in the same Thread.

## How we know it worked

- A developer selects a section, an acceptance criterion or a piece of text, chooses "Ask Claude", and gets Claude Code's reply in a Thread that refers to that part, without leaving the app.
- Follow-up questions in the same Thread work; a running turn and a failed one are visible, and a failed one can be retried.
- Without `claude` installed, the app says so instead of hanging.

## Out of scope

- Claude changing the plan or the code; it only replies (ADR 0022).
- Choosing other agents or models.
