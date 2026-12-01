---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-01T21:58:39Z
agent: claude-code
task: T-3
done: true
---

ADR 0020 and design.md say the confirmation names the repository's .claude/settings.json and whether it exists

## Changed
docs/adr/0020-implement-from-the-tui.md: new Consequence about the warning, and that user/local settings and rewriting hooks still apply. docs/design.md: the plan detail paragraph describes the warning.

## Acceptance criteria
none directly (documentation Task); AC-1 to AC-5 were covered by T-1 and T-2.

## Tests
Docs only; go test ./... and golangci-lint passed on T-2's code, unchanged since.

## Left
none

## Questions
none
