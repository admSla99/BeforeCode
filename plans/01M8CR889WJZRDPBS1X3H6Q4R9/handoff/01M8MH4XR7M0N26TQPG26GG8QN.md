---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-11-29T20:50:05Z
agent: claude-code
task: T-2
done: true
---

bfc reply --skip, skipped Questions in bfc show/--json and bfc prime grill

## Changed
cmd/bfc/ask.go: `bfc reply --skip <id> [-m <reason>]` (refused inside an agent via checkPerson, refuses --verbatim); shared `writeSkip(cmd, s, id, reason)` for the TUI (core.CheckSkip, reply with Skipped, no agent, body core.SkipText or the reason); messageJSON `skipped`.
cmd/bfc/show.go: Discussion prints "Question, skipped by <name>"; --json messages carry `skipped_by` on a skipped Question.
cmd/bfc/grill.go: prime grill status "skipped by the author; do not ask it again", the reply line reads "Skip <id> by".
internal/core/message.go: DiscussionMessage.Answer and Skipped().
Commit on branch bfc-jzrd-grill-finishing-never-leaves-an-unanswered (local only, push not allowed in this session).

## Acceptance criteria
AC-1/AC-2: TestReplySkipUnblocksThePlan. AC-9: TestReplySkipRefuses. AC-3 (CLI part), AC-10: TestShowMarksSkippedQuestions. AC-7 (prompt part): TestPrimeGrillMarksSkippedQuestions (golden).
Discussion tab of AC-3 is left for T-4.

## Tests
go build, go test ./... (775 passed), golangci-lint: pass.

## Left
none (docs of the new JSON fields in T-6)

## Questions
none
