---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-08T20:57:06Z
agent: claude-code
task: T-1
done: true
---

ADR 0026 records the Desktop app for review; design.md, CLAUDE.md and CONTEXT.md use the term

## Changed
- docs/adr/0026-desktop-review-app.md (new): review purpose, approve as the only Gate, Wails v3 + Svelte/TS, only through bfc --json, separate desktop/ module, #24 items out of scope, each with its reason.
- docs/design.md: Users row, paragraph after the architecture diagram, phase 6 roadmap row "6. Desktop app" with the exit criterion and ADR 0026.
- CLAUDE.md: settled decision and desktop/ in the package layout.
- CONTEXT.md: **Desktop app**.

## Acceptance criteria
- AC-1: covered by the ADR's decisions 1-6.
- AC-2: covered; no "web view" left in design.md except the ADR mention.
- AC-3: covered.
- AC-4: covered; the term "Desktop app" is used in all four documents.

## Tests
go build ./... passes; documentation only.

## Left
none

## Questions
none
