---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-15T13:51:20Z
agent: claude-code
task: T-2
done: true
---

bfc prime implement asks for bfc check run under check.run: auto once every Task is completed; runPrompt leaves the check to bfc.

## Changed
- cmd/bfc/primeimplement.go: implementView.AutoCheck, read from the config in runPrimeImplement; under it the "Every Task … is completed" note gets autoCheckNote: once the pull request is open, run `bfc check run <id> --json` with a Bash timeout of at least 10 minutes (`timeout: 600000`), report the result, do not check the pull request yourself.
- cmd/bfc/implement.go: runPrompt adds "Do not run `bfc check run`: under `check.run: auto` bfc starts the plan check itself after this run." implementPrompt unchanged.
- .beforecode/skills/implement-task/SKILL.md: "After the last Task" gets a paragraph that points to the note.
- Commit bc260d3.

## Acceptance criteria
- AC-9: TestPrimeImplementAsksForThePlanCheckUnderAuto, TestPrimeImplementReadsCheckRunFromTheConfig (auto).
- AC-10: the same two tests (manual, no check section; the note is unchanged).
- AC-11: TestPrimeImplementAsksForThePlanCheckUnderAuto (paused, open).
- AC-12: TestOnlyTheRunPromptLeavesThePlanCheckToBfc.

## Tests
go build ./...; gofmt; go test -count=1 ./cmd/bfc -run 'PrimeImplement|Prompt|Implement|Skill|Prime' (71 passed).

## Left
none. T-3 (ADR 0031, docs/design.md, README.md) remains.

## Questions
none
