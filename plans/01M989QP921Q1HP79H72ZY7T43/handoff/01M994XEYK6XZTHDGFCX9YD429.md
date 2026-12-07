---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-07T21:00:21Z
agent: claude-code
task: T-3
done: true
---

README walk-throughs introduce inbox, search, wait, Tasks, done, export, check, acknowledge and p/i in the TUI

## Changed
README.md: join walk-through adds bfc inbox, bfc search, bfc wait / ask --wait; "Work on an approved plan" adds a Tasks block (bfc ready, claim, handoff, push, done, export); new "Implement from the TUI" paragraph for p and i (ADR 0020, 0021, 0024, 0025); plan check section adds v in the TUI, bfc check find --branch, bfc show, bfc acknowledge and K. Commit b8a1d93.

## Acceptance criteria
AC-2: covered. AC-1 for the new lines: each command and flag checked against bfc <command> --help (done/acknowledge against their cobra source) and keys against internal/tui/keys.go (tab inbox, p, i, v, K).

## Tests
Docs-only change; no code touched.

## Left
none; T-5 verifies the whole README end to end.

## Questions
none
