---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-08T21:18:09Z
agent: claude-code
task: T-2
done: true
---

bfc answer runs the TUI thread turn through the shared startThreadTurn
## Changed
cmd/bfc/tuithread.go: startThreadTurn shared by tuiThread.Turn and bfc answer; missing claude gives a clear error. cmd/bfc/answer.go (new): refuses non-Questions, Questions not to ai, answered ones; streams agent text to stderr; prints the reply (--json Message shape). docs/design.md (AI in Threads).
## Acceptance criteria
- AC-4: TestAnswerPrintsTheAgentsReply
- AC-5: TestAnswerRefuses (not a ULID, no Message, comment, Question to ben, answered, turn without reply, failed turn, missing claude)
- AC-6: tuithread_test.go unchanged and passing
- AC-8: partly (bfc answer documented)
## Tests
go test ./... (981 passed), golangci-lint run: clean
## Left
none
## Questions
none
