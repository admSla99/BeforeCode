---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T12:48:49Z
agent: claude-code
task: T-3
done: true
---

writeReview, claim and handoff fail loudly when their own Event is skipped after writing

## Changed
internal/core/eventid.go: CheckCounted(shortID, events, planBlob, ours) error — "the <type> Event of <short> was written but does not count; run bfc doctor" (also fails when ours is missing). It takes the Short ID besides the Events, plan.md blob and ULID, for the message.
cmd/bfc/counted.go: checkCounted reads the plan's Events and plan.md blob from the ref and calls it; afterWrite(ctx) runs a test hook (context value afterWriteKey, a func()) right after the write.
review.go, handoff.go: check right after the write, before any output. claim.go: after the push and loadPlan; when an earlier Claim holds the Task (lost race, which derivation also skips), claimOutcome's message is kept, else checkCounted runs before claimOutcome.
Commit "Writers fail when their own Event does not count (bfc-3pkj T-3)".

## Acceptance criteria
AC-5: covered. Direct: TestCheckCounted{PassesAnEventThatCounts,FailsASkippedEvent,FailsAMissingEvent}. cmd: TestAWriteWhoseEventIsSkippedFails (submit, claim, handoff; a closed Event is written just before the new one through the hook; error names Short ID, type, bfc doctor; no success line). TUI goes through writeReview (tuiPlans returns its error). Lost race: TestALostClaimKeepsItsMessage.
AC-6: no format changes; existing tests pass.

## Tests
go build ./..., go test ./... (906 passed), golangci-lint run: all pass. The new cmd tests fail with the check disabled.

## Left
none. T-4: ADR 0023, note in ADR 0002 section 4, design.md.

## Questions
none
