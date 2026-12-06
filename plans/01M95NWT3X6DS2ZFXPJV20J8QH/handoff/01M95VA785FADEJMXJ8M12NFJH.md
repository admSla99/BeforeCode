---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T14:14:50Z
agent: claude-code
task: T-2
done: true
---

Core rule CheckRequirement, skip_check on the done Event, Status.SkippedCheck in the index

## Changed
internal/core/requirement.go: PullRequest, PullRequestState (open, merged, closed), CheckRequirement(prs, checks) []string. Event.SkipCheck (yaml skip_check, only on done; older bfc ignore it). Status.SkippedCheck: the ULID of the reason Message of a done with skip_check. internal/index stores it (column skipped_check, schema version 6). Commits f65ccca, 4e024f4.

## Acceptance criteria
AC-3 to AC-6 (the rule): TestCheckRequirement in internal/core/requirement_test.go (no check, merged counts, closed not, stale, older head, abbreviated head, Finding, out of scope, cannot-verify, acknowledged, newest only, several pull requests).
AC-8 (format): TestADoneEventCarriesSkipCheck, TestDeriveReportsASkippedCheck.
The bfc done side of these is T-4.

## Tests
go test ./internal/core ./internal/index ok; golangci-lint 0 issues on both.

## Left
none

## Questions
none
