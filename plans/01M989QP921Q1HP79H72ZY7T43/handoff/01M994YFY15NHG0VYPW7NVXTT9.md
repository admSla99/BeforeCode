---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-07T21:00:55Z
agent: claude-code
task: T-4
done: true
---

CLAUDE.md lists internal/install and points to ADR 0016, 0017, 0019, 0020-0022, 0024, 0025; plan check cited by file

## Changed
CLAUDE.md: package layout adds internal/install/; four settled-decision bullets (self-approval 0016; Grill rounds 0017 and skipped Questions 0019; implementing from the TUI 0020, 0021, 0024, 0025; AI answers in Threads 0022); the required plan check cites docs/adr/0023-required-and-automatic-plan-check.md. docs/design.md section 6: one line for internal/install/. Commit 81a1213.

## Acceptance criteria
AC-5: covered (layout now matches ls internal/ cmd/ e2e/). AC-6: covered (no bare "ADR 0023" in CLAUDE.md). AC-7: covered, each line checked against the ADR's Decision section. AC-8: CLAUDE.md is 108 lines, one bullet per decision. AC-9: design.md has one added line.

## Tests
Docs-only change; no code touched.

## Left
none

## Questions
none
