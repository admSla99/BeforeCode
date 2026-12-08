---
title: Read a plan in the desktop app (Intent, Plan document, outline)
labels: [desktop-app]
---

## Problem

A reviewer who does not use the TUI has no comfortable way to read a plan (GitHub #167). `bfc show` prints raw Markdown in a terminal; the reference screen in #83 shows what review needs: a header, the rendered document and an outline to jump between sections.

## Who it is for

Developers reviewing a plan in the desktop app.

## How we know it worked

- Opening a plan shows its created date, title, state and author, and both its Intent and its Plan document rendered from Markdown, with acceptance criteria easy to spot.
- An outline lists the document's sections; clicking one scrolls there and the section in view is highlighted.
- HTML or scripts inside a plan document do not run in the app.

## Out of scope

- Editing the Intent or the Plan document.
- The discussion panel and approve (later slices).
