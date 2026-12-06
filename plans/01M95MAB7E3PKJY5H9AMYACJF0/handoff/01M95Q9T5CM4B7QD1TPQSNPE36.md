---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T13:04:42Z
agent: claude-code
task: T-4
done: true
---

ADR 0023 records the later-ULID and loud-failure decision; ADR 0002 section 4 and design.md link to it

## Changed
docs/adr/0023-event-ids-after-the-newest-event.md (new): context (#130), decision (core.EventIDs, core.CheckCounted, lost Claim keeps its message, no format change), considered options, consequences. docs/adr/0002-data-format-v1.md: note after state derivation step 5 linking ADR 0023. docs/design.md: "A new Event sorts last" under "Why this shape". Commit afdb461.

## Acceptance criteria
AC-7: covered by the ADR and the link in ADR 0002 section 4.

## Tests
go build ./..., go test ./... (906 passed), golangci-lint run: all pass.

## Left
none. Every Task of bfc-3pkj is completed.

## Questions
none
