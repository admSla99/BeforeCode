---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T14:31:55Z
agent: claude-code
task: T-7
done: true
---

bfc doctor checks gh when the plan check is required or automatic

## Changed
internal/doctor: check "gh" after "claude": skip without check.required or check.run: auto; warn when gh (or BFC_GH) is not found or gh auth status fails; ok with its path otherwise. A warning, not a failure, because --skip-check works without gh.

## Acceptance criteria
AC-15: TestDoctorChecksGhForThePlanCheck.

## Tests
go test -run TestDoctor... ./cmd/bfc ok; golangci-lint 0 issues.

## Left
none

## Questions
none
