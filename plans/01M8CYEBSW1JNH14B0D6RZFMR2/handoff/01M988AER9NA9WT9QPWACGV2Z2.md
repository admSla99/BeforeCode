---
author:
  name: sla2mlv
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-07T12:40:38Z
agent: claude-code
task: T-1
done: true
---

Added core.CheckAcknowledge and moved the write of bfc acknowledge into writeAcknowledgement.

## Changed
- internal/core/check.go: CheckAcknowledge(st, actor, c) returns nil only when the plan is writable (CheckWritable), actor is the plan author (email, case-insensitive), and c has Findings or unverified criteria and no Acknowledgement.
- cmd/bfc/acknowledge.go: writeAcknowledgement(cmd, s, check, reason) (index.Plan, core.Message, error) finds the plan (findCheck), loads it and calls writeMessage with ref checks/<ULID>, commit "bfc acknowledge <id>". The command calls it; its behaviour is unchanged.
- Commit 1499f21, pushed to origin/bfc-1jnh-acknowledge-a-finding-in-the-tui.

## Acceptance criteria
- AC-8, AC-9 (rule part): CheckAcknowledge, tested by TestCheckAcknowledge in internal/core/check_test.go. The screens and tuiPlans.Acknowledge (T-2, T-3) still have to use it.
- AC-10: covered, the existing tests in cmd/bfc/acknowledge_test.go pass unchanged.

## Tests
go build ./... ok; go test -race ./... 945 passed; golangci-lint run 0 issues.

## Left
none for T-1. T-2 calls writeAcknowledgement from tuiPlans.Acknowledge, after checkPerson and core.CheckAcknowledge against the stored plan (it must load the plan and its PullRequestChecks itself; writeAcknowledgement does not check the plan-author rule, because the CLI keeps its rules).

## Questions
none
