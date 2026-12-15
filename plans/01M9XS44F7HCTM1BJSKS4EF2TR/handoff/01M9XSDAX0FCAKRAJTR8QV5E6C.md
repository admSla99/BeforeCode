---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T21:23:21Z
agent: claude-code
task: T-1
done: true
---

ADR 0033 amends ADR 0027 decision 3: the Desktop app also offers submit; docs updated

## Changed
- docs/adr/0033-desktop-app-submits-plans.md: new ADR "The Desktop app submits plans".
- docs/adr/0027-desktop-review-app.md: status line names ADR 0033 (bfc-x7dq is still a draft, so it is not named).
- docs/design.md (phase 6 row), CLAUDE.md (settled decision), desktop/README.md: submit and approve are the Gates of the Desktop app; withdraw, close, done stay in TUI/CLI.
- Commit 49ee238.

## Acceptance criteria
- AC-5: covered (docs only, checked by reading the diff).
- AC-6: stated in the ADR and docs; the code side follows in T-3.

## Tests
none: documentation only.

## Left
none. T-2 adds `bfc submit --json`, T-3 the Desktop part, as ADR 0033 describes.

## Questions
none
