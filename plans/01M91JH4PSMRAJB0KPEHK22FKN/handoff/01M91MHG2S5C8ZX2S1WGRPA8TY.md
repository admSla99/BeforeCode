---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-04T22:59:31Z
agent: claude-code
task: T-3
done: true
---

bfc prime lists the plan's open Questions to ai, each with bfc prime thread <ULID>

## Changed
- cmd/bfc/prime.go: writeQuestionsToAI adds "### Questions to the AI" under the plan header (after Open Questions, before Tasks): "- <ULID>: <first line>" and "Answer it: run `bfc prime thread <ULID>` and follow it.", at most primeListLimit. Shown for the plan bfc prime shows (the Current plan, or the one given by ID).
- cmd/bfc/prime_test.go: TestPrimeListsTheQuestionsToAI.
- Commit 08e4fa6.

## Acceptance criteria
- AC-4: covered by TestPrimeListsTheQuestionsToAI (listed with ULID, first line and the command; a Question to ben is not; once the agent answers, not listed).

## Tests
go build ./..., go test ./... (870 passed), golangci-lint run (no issues).

## Left
none

## Questions
none
