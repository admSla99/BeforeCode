---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T14:30:57Z
agent: claude-code
task: T-6
done: true
---

TUI: checks after a run, v to check, d asks for the skip reason

## Changed
internal/tui/check.go: Checker (Pending, Check), CheckOutcome, checkStatus. app.go: AppOptions.Checker; after a successful run, Pending then one check at a time (startChecks/checkDoneMsg), sync and reload after each; quit asks while a check runs. detail.go: v (keys.Check) when CheckablePRs and no run/check; check lines; d with CheckProblems lists them and asks for the reason, sending ActionDoneSkipCheck. plans.go: PlanDetail.CheckProblems, CheckablePRs, ActionDoneSkipCheck. cmd/bfc/tuicheck.go: detailCheck with a 2-minute cache per Plans ref tip, tuiChecker, tuiRequireCheck; tui.go Review enforces the rule and writes the skip. Commit ff1c876.

## Acceptance criteria
AC-10: TestChecksRunAfterARun, TestNoCheckAfterAFailedRun. AC-12: TestVStartsTheMissingCheck (golden), TestVNotOffered, TestTheDetailCarriesThePlanCheck. AC-13: TestDoneListsWhatKeepsThePlanBack (golden), TestDoneAsksForTheReasonToSkipTheCheck, TestTheTUIDoneKeepsTheRequiredCheck.

## Tests
go test -race ./internal/tui ok; targeted cmd/bfc ok; golangci-lint 0 issues.

## Left
none

## Questions
01M95VYN6R5QXR45J155GKBHN0: the key is v, not k (k is up on the tasks and discussion tabs).
