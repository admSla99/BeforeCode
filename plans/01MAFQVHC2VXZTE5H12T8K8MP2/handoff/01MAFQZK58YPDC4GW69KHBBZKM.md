---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-22T20:44:42Z
agent: claude-code
task: T-1
done: true
---

ADR 0049 and the words field of an Event: an approved or done Event with agent counts only with words.

## Changed
internal/core/event.go, state.go; ADR 0049 with notes in 0002, 0011, 0016, 0044; AGENTS.md, CONTEXT.md, docs/README.md.
## Acceptance criteria
AC-8 in part (TestDeriveFollowsTheDataFormat, TestDeriveDone, TestEventsParseBack).
## Tests
go test ./internal/core ./internal/docscheck pass.
## Left
none
## Questions
none
