---
title: Never lose an Event to a clock that runs behind
labels: [phase-3]
---

## Problem

Events are ordered by ULID, and a ULID starts with the writer's wall clock time. When this clone's clock is behind the plan's newest Event (a time sync stepped it back, or a teammate's clock runs ahead), a new Event sorts before the existing ones and derivation skips it. The command still reports success: `bfc close` prints `closed (final)` and the plan stays `draft`. This hits every write: submit, approve, request changes, withdraw, close, done, claim and handoff, in the CLI and in the TUI. It made three close tests fail together on Windows. GitHub issue #130.

## Who it is for

- Everyone who takes a Gate or claims and hands off a Task, in the CLI or the TUI: what they did must count, or they must be told that it does not.
- Teams whose clones have clocks that differ by seconds or minutes.
- The test suite, which must not fail when the clock steps back.

## How we know it worked

- A plan whose Events lie one minute in the future can still be closed, submitted, approved, claimed and handed off from this clone, and the new Event counts.
- If an Event written by a command is still skipped for any reason, the command fails with a message that names the plan and points to `bfc doctor`, instead of printing success.
- No file format changes; old plans and other clones read the new Events as before.

## Out of scope

- Ordering of Messages and plan check results (they do not change the plan state).
- Changing the ordering rule of ADR 0002: Events are still ordered by ULID only.
- Detecting or correcting clock skew between clones.
