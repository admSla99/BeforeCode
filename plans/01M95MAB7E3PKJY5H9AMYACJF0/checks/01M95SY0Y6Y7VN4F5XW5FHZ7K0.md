---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-06T13:50:42Z
agent: claude-code
plan: 01M95MAB7E3PKJY5H9AMYACJF0
pr: 156
head_sha: afdb4617b5863e12b9b14184659d746b6f46cc25
base_sha: 18476bc0f37e620f77307ca4e5c6b49cbf49a257
plan_blob: 4ae91384905c5358e6b40c4fa85c5b93359c5019
criteria:
  AC-1: met
  AC-2: met
  AC-3: met
  AC-4: met
  AC-5: met
  AC-6: met
  AC-7: met
out_of_scope: []
---

7 met, 0 not met, 0 cannot verify; no out-of-scope changes.

| Criterion | Status | Reason |
| --- | --- | --- |
| AC-1 | met | `writeReview` takes IDs from `core.EventIDs` (max of wall clock and newest Event + 1 ms); `TestCloseCountsWhenThePlansEventsLieInTheFuture` closes a plan whose Events lie a minute ahead and checks the new Event is the latest. |
| AC-2 | met | `bfc claim` and `bfc handoff` use the same `eventIDs`; `Test{Submit,Approve,Claim,Handoff}CountsWhenThePlansEventsLieInTheFuture` check the state and Tasks in `bfc show --json`. |
| AC-3 | met | `NewEventIDs` keeps the wall clock when it is ahead (`TestEventIDsUseTheWallClockWhenItIsAheadOfTheNewestEvent`, `TestANewEventTakesTheWallClockWhenItIsAhead`); `At: now` is unchanged and the future tests check `at` against the wall clock. |
| AC-4 | met | The reason Message for request changes, close and done takes `ids.Next()` before the Event; close and request-changes tests check it lies between the previous Event and its own. |
| AC-5 | met | `core.CheckCounted` / `checkCounted` run after the write in `writeReview` (shared by the TUI), `bfc handoff` and `bfc claim` (before `claimOutcome`, except for a lost race); `TestAWriteWhoseEventIsSkippedFails` checks the message and that no success line is printed. |
| AC-6 | met | No change to `EncodeEvent`, `EncodeMessage` or `EncodeHandoff`; only the ULID choice changed, and the existing tests are untouched. |
| AC-7 | met | `docs/adr/0023-event-ids-after-the-newest-event.md` added; ADR 0002 section 4 links to it. |

No out-of-scope changes.
