# ADR 0023: A new Event's ULID comes after the plan's newest Event

Date: 2026-12-06. Status: accepted. Decided by the maintainer in plan bfc-3pkj (issue #130, option 3).

## Context

Events are ordered by ULID only (ADR 0002 section 4); `at` is for display. A ULID starts with the writer's wall clock time. When a clone's clock is behind the plan's newest Event (a time sync stepped it back, or a teammate's clock runs ahead), a new Event sorts before the existing ones and state derivation skips it: before `created`, or not fitting the state at its point. The command still reported success: `bfc close` printed `closed (final)` and the plan stayed `draft`. Every write was affected: submit, approve, request changes, withdraw, close, done, claim and handoff, in the CLI and the TUI. Three close tests failed together on Windows for this reason.

## Decision

1. **A later ULID.** A writer reads the plan's Events and takes its IDs from `core.EventIDs`: the ULID time is the later of the wall clock and the newest Event's ULID time plus 1 ms, with monotonic entropy, so the IDs of one write (the reason Message or the Handoff, then the Event) increase. `writeReview` (CLI and TUI), `bfc claim` and `bfc handoff` use it. `at` stays the real wall clock time.
2. **A loud failure.** After writing, each of these writers derives the plan again from the ref (`core.CheckCounted`). When its own Event is skipped or missing, the command fails with `the <type> Event of <Short ID> was written but does not count; run bfc doctor` and prints no success line. The Event stays in the ref, which is append-only, and `bfc doctor` lists it. A Claim that lost the race to an earlier Claim keeps its own message (`… went to <email>, whose Claim came first`).
3. **No format change.** The Event and Message files have the same fields; older `bfc` versions and other clones read the new Events as before. The ordering rule of ADR 0002 stays: Events are ordered by ULID only.

## Considered options

- **Only the later ULID.** Rejected alone: any other reason an Event is skipped, such as a concurrent write from another process landing just before it, would still print success.
- **Only the loud failure.** Rejected alone: a clone whose clock runs behind could not act on the plan at all until the clocks agree.
- **Order Events by `at`, or by the commit order of the ref.** Rejected: it changes the data format and the rule every clone derives by; `at` is as skewed as the ULID, and the commit order differs between clones after a merge.

## Consequences

- One clone stays consistent with itself, and skew between clones is harmless for the order of one writer's own actions. A clock far ahead in one clone moves the ULID time of later Events in every clone that writes after it; `at` still shows when they happened.
- Skew between clones is not detected or corrected; `bfc doctor` does not change.
- Messages and plan check results written by `bfc ask`, `bfc reply` and `bfc check record` keep the wall clock: they do not change the plan state.
