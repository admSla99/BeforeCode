---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-11-29T20:41:06Z
agent: claude-code
task: T-1
done: true
---

Core rules for skipped Grill Questions: Message.Skipped, answer precedence, CheckSkip, skips in rounds

## Changed
internal/core/message.go: Message.Skipped, encoded as `skipped: true` (omitempty); firstAnswer returns the first real answer, else the first skip (so AnswerOf/OpenQuestions/Discussion follow it).
internal/core/grill.go: GrillQuestion.Skipped; GrillRounds takes the real answer over a skip but keeps the round boundary at the first reply; SkipText constant; CheckSkip(msgs, question, author, by) (Grill Question only, addressee only, still open). Commit f215c96 (local; push was not allowed in this session).

## Acceptance criteria
AC-2: core part (encoding) by TestEncodeMessageWritesSkipped.
AC-7: core part by TestGrillRoundsCountSkips.
AC-9: core part by TestCheckSkip (agent check is the CLI's, T-2).
AC-10: core part by TestRealAnswerWinsOverSkip.
AC-1: core part by TestSkipAnswersAQuestion.

## Tests
go build ./..., go test ./... (771 passed), golangci-lint on internal/core: pass.

## Left
none

## Questions
none
