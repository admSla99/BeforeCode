---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-11T17:55:42Z
agent: claude-code
task: T-3
done: true
---

ADR 0028 and docs/design.md describe the automatic write of plan.md when the Grill finishes.

## Changed
docs/adr/0028-finishing-the-grill-writes-plan-md.md (new; 0026 is taken twice and 0027 is the Desktop app ADR renumbered on another branch); docs/design.md: Grill "Finishing" and "States". Commit "docs: finishing the Grill writes or adapts plan.md (ADR 0028)". Separately, at the maintainer's request, CLAUDE.md: run only the changed packages' tests locally; CI runs the full go test and golangci-lint.

## Acceptance criteria
AC-8: covered. docs/design.md and ADR 0028 describe the automatic write; go test ./... (1029 passed) and golangci-lint run (no issues) passed on the final Go code after T-2; T-3 changed only docs, and the CI of the pull request runs both again.

## Tests
none run for this docs-only Task, by the maintainer's request; see AC-8.

## Left
none

## Questions
none
