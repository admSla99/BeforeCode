---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-08T21:38:45Z
agent: claude-code
task: T-2
done: true
---

viewer and actions in bfc show --json
## Changed
cmd/bfc/show.go: viewer, actions (actionJSON); docs/design.md shape and paragraph.
## Acceptance criteria
- AC-1: TestShowJSONActionsOfAuthorAndReviewer, TestShowJSONActionsUnderSelfApproval
- AC-2: TestShowJSONApproveBlockedByAnOpenQuestion
- AC-3: TestShowJSONActionsMatchTheTUI (draft, in-review, approved, in-progress, closed; author and other person)
- AC-4: TestShowJSONListsNoGateInsideAnAgent
- AC-5: TestShowJSONActionsOfAuthorAndReviewer
## Tests
go test ./... (988 passed), golangci-lint run: clean
## Left
none
## Questions
none
