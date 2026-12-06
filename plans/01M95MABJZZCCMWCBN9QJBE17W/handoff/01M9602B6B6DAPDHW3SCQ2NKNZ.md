---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T15:37:55Z
agent: claude-code
task: T-4
done: true
---

docs/design.md describes Inbox v2 (summary box, four sections, stages tree, keys); CONTEXT.md's Inbox entry matches it.

## Changed
- docs/design.md, TUI screens item 1: layout from #113 variant B, core.WorkOf, cursor rules, enter/c/x/Tab, the shared claimTask, the Working alone hint, bfc inbox output unchanged.
- CONTEXT.md: Inbox definition now names Your work (Done, Now, Next), Ready for an agent and Paused. No new term added.
- Commit 736001d.

## Acceptance criteria
Docs only; the criteria are covered by T-1 to T-3.

## Tests
Docs only; go build/test/lint passed on T-3's commit, nothing in code changed since.

## Left
none. Every Task of bfc-zccm is done; the person opens the pull request.

## Questions
none
