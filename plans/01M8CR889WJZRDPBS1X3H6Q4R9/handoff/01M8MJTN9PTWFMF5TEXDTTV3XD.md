---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-11-29T21:19:26Z
agent: claude-code
task: T-5
done: true
---

bfc prime plan lists skipped Grill Questions under "Not decided in the Grill"; write-plan and grill-intent skills updated

## Changed
cmd/bfc/primeplan.go: writeNotDecided after the Grill section (skipped and not answered later, with the author's reason when it is not the fixed text).
.beforecode/skills/write-plan/SKILL.md: step 1 turns each "Not decided in the Grill" Question into a stated assumption in Context or an Out of scope line.
.beforecode/skills/grill-intent/SKILL.md: "When to stop" lists each open Question with `bfc reply --skip <id>` for the author to run.
Golden TestPrimePlanListsSkippedQuestions. Commit on the plan branch (local).

## Acceptance criteria
AC-11: TestPrimePlanListsSkippedQuestions, TestSkillsTellAboutSkippedQuestions. AC-12: TestSkillsTellAboutSkippedQuestions.

## Tests
go build, go test ./... pass, golangci-lint pass.

## Left
none

## Questions
none
