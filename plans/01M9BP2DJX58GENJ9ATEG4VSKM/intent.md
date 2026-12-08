---
title: Decide the desktop review app for phase 6 (ADR and design update)
labels: [desktop-app, docs]
---

## Problem

`docs/design.md` promises a web view for clients in phase 6, but the team wants a desktop app for reviewing plans (GitHub #83, #164). Nothing records what that app is, what it may do and how it reaches the plans ref, so every later slice would have to decide again: is it a copy of the TUI, may it take Gates, may it write the ref itself.

## Who it is for

Whoever implements the desktop app slices (#165, #167, #171, #174, #175, #176, #178), and reviewers who need to know why the app does only part of what the TUI does.

## How we know it worked

- An ADR records the decisions: a desktop app for **review** (read the Intent and Plan document, discuss with other developers, ask Claude Code about a part of the plan, approve), built with Wails, reaching plans only through `bfc … --json` (ADR 0008), as a separate binary so `bfc` stays one static binary; approve is the only Gate in the app.
- `docs/design.md` names the desktop app for phase 6, with its exit criterion, and links the ADR.
- `CLAUDE.md` and `CONTEXT.md` use the same name for the app.

## Out of scope

- Any code of the app or the CLI.
- The sync server, stricter identity, GitLab and multi-repository plans of phase 6 (#24).
