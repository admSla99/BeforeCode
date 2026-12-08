---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-08T21:18:08Z
agent: claude-code
task: T-1
done: true
---

bfc comment writes a Message without addressees
## Changed
cmd/bfc/comment.go (new), registered in root.go; docs/design.md next to bfc ask. Commit: see bfc-xvv2 branch head.
## Acceptance criteria
- AC-1: TestCommentWritesAMessageToNobody, TestCommentReadsStdin
- AC-2: TestCommentIsNoQuestion
- AC-3: TestCommentRefusesBadRefAndClosedPlan (closed plan; done uses the same core.CheckWritable)
- AC-8: partly (bfc comment documented)
## Tests
go test ./... (981 passed), golangci-lint run: clean
## Left
none
## Questions
none
