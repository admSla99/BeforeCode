---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-07T20:59:18Z
agent: claude-code
task: T-2
done: true
---

README approval and Gates wording follow ADR 0016 and the Gates in the binary

## Changed
README.md: the join walk-through notes the author may approve when approval.required_approvals is 0 (ADR 0016); the Gates paragraph lists submit, approve, request-changes, withdraw, close, done, names acknowledge as refusing inside an agent too, and states the approval rule with self-approval. Commit 953030f.

## Acceptance criteria
AC-4: covered; checked against ADR 0016, cmd/bfc/prime.go Gate list, and the done/acknowledge agent-refusal tests (done_test.go, acknowledge_test.go).

## Tests
Docs-only change; no code touched.

## Left
none

## Questions
none
