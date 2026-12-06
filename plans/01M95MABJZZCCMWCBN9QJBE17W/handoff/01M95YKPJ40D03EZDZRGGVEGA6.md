---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T15:12:26Z
agent: claude-code
task: T-2
done: true
---

The Claim write is one function, claimTask, for bfc claim and the TUI; Plans.Inbox returns tui.InboxData{Waiting, Work}.

## Changed
- cmd/bfc/claim.go: runClaim's pull/write/push/outcome moved into claimTask(ctx, cmd, query, task); runClaim prints its result.
- cmd/bfc/tui.go: tuiPlans.Claim calls claimTask; tuiPlans.Inbox loads plans with documents once and fills Waiting (gatherWaiting) and Work (new gatherWork in cmd/bfc/inbox.go, reading Handoffs only for plans with a Paused Task).
- internal/tui/plans.go: Plans.Inbox returns InboxData; new Plans.Claim. inbox.go reads d.Waiting (screen unchanged); fakes got Claim (fakePlans.Claim returns nil, T-3 extends it).
- Commit 433be22.

## Acceptance criteria
- AC-8: covered, TestTUIAdapterClaimsLikeBfcClaim (same Event; same refusal text as bfc claim).
- AC-5 (adapter part): Claim error is bfc claim's error; screen part is T-3.
- AC-3/AC-4 data through the adapter: TestTUIAdapterInboxGivesTheWork.

## Tests
go build ./..., golangci-lint run (no issues), go test ./... (911 passed). go test -race needs cgo, not available on this Windows machine; CI runs it.

## Left
none. T-3: the screen uses InboxData.Work, calls Plans.Claim in a tea.Cmd and returns a result message so the app syncs.

## Questions
none
