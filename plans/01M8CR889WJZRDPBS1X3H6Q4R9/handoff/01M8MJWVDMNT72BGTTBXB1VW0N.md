---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-11-29T21:20:38Z
agent: claude-code
task: T-6
done: true
---

Docs for skipped Grill Questions: ADR 0019, ADR 0002 section 7 and ADR 0012 notes, docs/design.md, CONTEXT.md

## Changed
docs/adr/0019-skipped-grill-questions.md (new): storage, precedence, rounds, who may skip, TUI, prompts, plan detail, considered options.
docs/adr/0002-data-format-v1.md: `skipped` field row and the Grill note.
docs/adr/0012-grill-turns-in-the-tui.md: status line and an Amendment (ADR 0019) section.
docs/design.md: plan detail hints and "n Grill Questions skipped", Discussion "skipped by", Grill layout (count, skip item, ctrl+x), Finishing, next-round prompt, bfc show text and --json (`skipped`, `skipped_by`), prime grill / prime plan, bfc reply --skip.
CONTEXT.md: the term "Skipped Question".

## Acceptance criteria
Docs task; no AC of its own. AC-14 checks were run on the code tasks.

## Tests
none needed for docs; go test ./... and golangci-lint passed at T-5.

## Left
none

## Questions
none
