---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T12:37:56Z
agent: claude-code
task: T-2
done: true
---

writeReview, claim and handoff take Event IDs from core.EventIDs after the plan's newest Event

## Changed
cmd/bfc/handoff.go: new eventIDs(ctx, s, plan, now) reads the plan's Events (readEvents) and returns core.NewEventIDs(now, newest, crypto/rand). Used by writeReview (reason Message, then Event), bfc claim and bfc handoff (Handoff, then Event). `at` stays time.Now(). cmd/bfc/clockskew_test.go: #130 repro helpers futurePlan/futureEvent/futureApproved and tests. Commit "Writers take Event IDs after the plan's newest Event (bfc-3pkj T-2)".

## Acceptance criteria
AC-1: covered, TestCloseCountsWhenThePlansEventsLieInTheFuture (state closed via show --json, Event later than all).
AC-2: covered, Test{Submit,Approve,Claim,Handoff}CountsWhenThePlansEventsLieInTheFuture via bfc show --json.
AC-3: covered, TestANewEventTakesTheWallClockWhenItIsAhead; `at` within the wall clock window checked in every future test.
AC-4: covered for close and request-changes (TestRequestChangesCountsWhenThePlansEventsLieInTheFuture): Message ULID between the previous Event and its own. done uses the same code path.
AC-6: no encoding changes; all existing tests pass.

## Tests
go build ./..., go test ./... (898 passed), golangci-lint run: all pass.

## Left
none. T-3 adds the loud failure after writing.

## Questions
none
