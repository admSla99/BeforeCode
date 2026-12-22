---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-22T21:03:30Z
agent: claude-code
task: T-5
done: true
---

bfc show and the plan view show an Approval in words; the Desktop app approves one's own draft in one step.

## Changed
internal/core/review.go, cmd/bfc/show.go, desktop service, bindings, SubmitItem, ApproveBox, Inbox.
## Acceptance criteria
AC-9 (Desktop) and AC-13: ApproveBox.test.ts, Inbox.test.ts, words_test.go
## Tests
vitest 124 passed, svelte-check clean, desktop Go tests pass.
## Left
none
## Questions
none
