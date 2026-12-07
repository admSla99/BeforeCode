---
author:
  name: sla2mlv
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-07T14:37:23Z
agent: claude-code
task: T-4
done: true
---

Docs: ADR 0024, pointers in ADR 0020 and 0009, design.md and CONTEXT.md

## Changed
- docs/adr/0024-agent-starts-the-plan.md (new): p and i on any plan that may be implemented, the prompt's bfc start step, the branch on the screen without a fetch, bfc start refusing uncommitted changes inside an agent, a new branch pushed at once; supersedes ADR 0020 decision 4.
- docs/adr/0020-implement-from-the-tui.md: status line and decision 4 heading point to ADR 0024.
- docs/adr/0009-current-plan.md: pressing p or i on a plan is the user's request; the agent then runs bfc start (ADR 0024).
- docs/design.md: plan detail tasks tab (p/i on any such plan, the notice, the confirmation line, the several-branches error), the bfc start paragraph (refusal inside an agent), the implementation flow step 5.
- CONTEXT.md: Implementation prompt.
- Commit 150e09d.

## Acceptance criteria
- AC-11: covered by these documents.
- AC-12: go build ./..., CGO_ENABLED=0 go build ./..., go test ./... (974 passed), go test -race ./internal/tui (ok), golangci-lint run (no issues).
- AC-5 and AC-6 are checked by hand on a test repository, which this agent did not do: left for the person.

## Tests
As under AC-12.

## Left
none in T-4. AC-5 and AC-6 (paste the prompt into a fresh session on another branch; run i on such a plan) need the hand check on a test repository before done.

## Questions
none
