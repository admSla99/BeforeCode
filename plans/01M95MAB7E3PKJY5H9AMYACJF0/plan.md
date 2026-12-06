## Context

GitHub issue #130. The maintainer chose option 3 there (2026-12-06): both a later ULID and a loud failure.

What exists:
- Events are ordered by ULID only (ADR 0002 section 4; `at` is for display). `core.Derive` and `core.SkippedEvents` (`internal/core/state.go`) skip Events before `created` or that do not fit the state at their point. `bfc doctor` lists skipped Events.
- Events are written in three places, each with a ULID from the wall clock:
  - `writeReview` in `cmd/bfc/review.go` (submit, approve, request changes, withdraw, close, done; the TUI uses it too, through `tuiPlans` in `cmd/bfc/tui.go`). It also writes the reason Message with the same generator.
  - `bfc claim` in `cmd/bfc/claim.go`. It already re-derives after writing and fails when its Claim does not hold the Task (`claimOutcome`).
  - `bfc handoff` in `cmd/bfc/handoff.go` (released, completed).
- `readEvents` in `cmd/bfc/handoff.go` reads a plan's Events in ULID order.
- The deterministic repro from #130: write a plan whose Events lie one minute in the future, then `bfc close` it; it prints `closed (final)` and the plan stays `draft`.

## Approach

1. **A later ULID.** A new function in `core` (no I/O) hands out Event IDs for one write: the timestamp is the later of the wall clock and the newest Event's ULID time plus 1 ms, with monotonic entropy, so several IDs of one write stay in order. The writer reads the plan's Events (`readEvents`), passes the newest ULID and uses the generator for every Event and the reason Message it writes. `at` stays the real wall clock time. This keeps one clone consistent and makes skew between clones harmless for the order of one writer's own actions. No file format changes.
2. **A loud failure.** After writing, each of the three writers derives the plan again and checks that its own Event is not among `core.SkippedEvents`. If it is, the command fails with an error that names the plan and the Event type and points to `bfc doctor`, for example `the closed Event of bfc-ab12 was written but does not count; run bfc doctor`. The Event stays in the ref (append-only). `bfc claim` keeps its `claimOutcome` message for a lost race.
3. Record the decision in a short ADR (0023) and a note in ADR 0002 section 4, since it touches how a writer picks the ULID.

## Affected areas

- `internal/core`: the ID generator and its tests.
- `cmd/bfc/review.go`, `cmd/bfc/claim.go`, `cmd/bfc/handoff.go`: use the generator; check after writing. Tests in `cmd/bfc`.
- `docs/adr/0023-…md`, `docs/adr/0002-data-format-v1.md` (section 4, a note), `docs/design.md` if it describes how IDs are made.

## Out of scope

- Messages and plan check results written outside these three writers (`bfc ask`, `bfc reply`, `bfc check record`); they do not change the plan state.
- The ordering rule of ADR 0002: Events stay ordered by ULID only.
- Detecting or fixing clock skew between clones; `bfc doctor` changes.

## Tasks

- T-1: Add the Event ID generator to `core` with unit tests: wall clock ahead of the newest Event, behind it, equal to it, and several IDs in one write in increasing order.
- T-2: Use the generator in `writeReview`, `bfc claim` and `bfc handoff`, with the newest Event read from the plan. Tests in `cmd/bfc` for the #130 repro: with the plan's Events one minute in the future, close, submit, approve, claim and handoff each make their Event count.
- T-3: After writing, `writeReview` and `bfc handoff` fail loudly when their own Event is skipped, and `bfc claim` does the same before its `claimOutcome` check. The check is one small function shared by the three writers (the plan's Events, its plan.md blob and the new Event's ULID in, an error out), tested directly with a skipped and a counted Event; one `cmd/bfc` test makes a write's Event skipped (for example by writing a later `closed` Event between the write and the check through a test hook, or another way the implementer finds simpler) and sees the error.
- T-4: ADR 0023 for the decision, a note in ADR 0002 section 4, and `docs/design.md` if needed.

## Acceptance criteria

- AC-1: With a plan whose Events lie one minute in the future (the #130 repro), `bfc close` makes the plan `closed`, and the new Event's ULID is later than every other Event of the plan.
- AC-2: The same holds for submit, approve, claim and handoff: each new Event counts in `bfc show --json`.
- AC-3: When the wall clock is ahead of the plan's newest Event, the new Event's ULID time is the wall clock time; its `at` field is always the wall clock time.
- AC-4: The reason Message of request changes, close and done gets a ULID from the same generator, earlier than its Event.
- AC-5: When a command's own Event is skipped after writing, `writeReview` (CLI and TUI), `bfc claim` and `bfc handoff` exit non-zero with an error that names the plan's Short ID and the Event type and says `run bfc doctor`; they print no success line.
- AC-6: No file format changes: the Event and Message files written have the same fields as before, and existing tests pass.
- AC-7: ADR 0023 records the decision, and ADR 0002 section 4 links to it.
