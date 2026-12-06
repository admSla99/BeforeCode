---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T12:28:18Z
agent: claude-code
task: T-1
done: true
---

core.EventIDs: ULIDs for one write, later than the plan's newest Event

## Changed
internal/core/eventid.go: NewEventIDs(now, newest, entropy) and Next(). Timestamp = max(wall clock, newest Event time + 1 ms); monotonic entropy so IDs of one write increase. A zero newest means no Events: wall clock. Commit "core: EventIDs hands out ULIDs after the plan's newest Event (bfc-3pkj T-1)".

## Acceptance criteria
AC-1: generator side covered by TestEventIDsFollowTheNewestEventWhenTheWallClockIsBehind; the bfc close repro is T-2.
AC-3: ULID time part covered by TestEventIDsUseTheWallClockWhenItIsAheadOfTheNewestEvent; `at` is set by the writers (T-2).
AC-4: ordering covered by TestEventIDsOfOneWriteIncrease; writers use it in T-2.
Equal clock: TestEventIDsMoveOnWhenTheWallClockEqualsTheNewestEvent.

## Tests
go build ./..., go test ./... (891 passed), golangci-lint run: all pass.

## Left
none. T-2 wires it into writeReview, claim and handoff: pass the last ULID of readEvents (ULID-ordered) and crypto/rand.Reader.

## Questions
none
