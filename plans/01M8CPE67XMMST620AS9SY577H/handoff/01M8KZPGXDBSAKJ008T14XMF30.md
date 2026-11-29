---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-11-29T15:45:08Z
agent: claude-code
task: T-1
done: true
---

core.Headings (GitHub-style anchors of plan.md) and core.StaleRef, with table tests

## Changed
internal/core/anchor.go: Heading, Headings(plan) (ATX headings of every level outside code blocks and HTML comments; lower case, spaces to -, other punctuation dropped; duplicates -1, -2), StaleRef(ref, plan). internal/core/anchor_test.go. Commit "core: heading anchors of plan.md and StaleRef (bfc-mmst T-1)".

## Acceptance criteria
AC-1: covered by TestStaleRef and TestStaleRefWithoutTheHeading (removed heading, removed AC, existing heading/AC, duplicates, plan.md, intent.md, checks/<ULID>).

## Tests
go build ./..., go test ./... (741 passed), golangci-lint run: no issues.

## Left
none

## Questions
none
