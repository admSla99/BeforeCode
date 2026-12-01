---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-01T20:21:06Z
agent: claude-code
task: T-3
done: true
---

ADR 0021 records that the non-interactive run opens the pull request; design.md, CONTEXT.md and ADR 0020's status match.

## Changed
- docs/adr/0021-run-opens-the-pull-request.md (new): confirmation is the yes, two prompts with one body, gh pr create/view in implementTools, the skill agrees, no GitHub API in bfc; considered options and consequences.
- docs/adr/0020-implement-from-the-tui.md: status names ADR 0021 as superseding the pull request part of decision 2 and extending decision 3.
- docs/design.md: plan detail (command line with gh tools, confirmation line), bfc prime implement (skill opens a PR already asked for), workflow step 5.
- CONTEXT.md: Implementation prompt entry.

## Acceptance criteria
- AC-8: covered by the documents above (reviewed by reading).

## Tests
go build ./..., go test ./... (826 passed), golangci-lint run (no issues).

## Left
none

## Questions
none
