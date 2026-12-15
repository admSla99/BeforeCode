---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T19:43:20Z
agent: claude-code
task: T-4
done: true
---

CLAUDE.md, docs/design.md and the styles.go comment describe the theme; ADR 0032 records the palette decision.

## Changed
- CLAUDE.md (TUI conventions): the Theme in theme.go replaces "16 basic ANSI colors" and "theming is a later issue"; names the only-theme.go-names-colors test, the adapter's dark/light and profile choice, NO_COLOR, and the Glamour style.
- docs/design.md: a paragraph opening "TUI screens", and the TUI and Glamour rows of the technology stack.
- docs/adr/0032-tui-theme-from-the-logo.md (new): palette table with dark/light shades and 256/16 fallbacks, Theme value through AppOptions, background asked before the start, explicit fallbacks per profile, NO_COLOR and reverse video, Glamour style, no setting, contrast tests; considered options.
- internal/tui/styles.go comment was updated in T-1 (points to the Theme in theme.go).
- Commit: "docs: describe the TUI theme and record the palette as ADR 0032".

## Acceptance criteria
- AC-10: covered (CLAUDE.md and ADR 0032), checked by reading.

## Tests
Docs only; no code changed.

## Left
none

## Questions
none
