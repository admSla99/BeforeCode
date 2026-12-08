---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-08T21:38:46Z
agent: claude-code
task: T-3
done: true
---

bfc approve -m <note> and --json
## Changed
cmd/bfc/review.go: approve -m/--json, writeEvent stores a note Message for approved; docs/design.md, ADR 0002 table, ADR 0013 section 4 note.
## Acceptance criteria
- AC-6: TestApproveWithANote
- AC-7: TestApproveWithoutANoteAndJSON
- AC-8: docs updated
## Tests
go test ./... (988 passed), golangci-lint run: clean
## Left
none
## Questions
none
