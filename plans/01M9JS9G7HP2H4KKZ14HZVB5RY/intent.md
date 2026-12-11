---
title: Fix the flaky TestGrillEscCancelsTheTurn
labels: [test]
---

## Problem

`TestGrillEscCancelsTheTurn` in `internal/tui` sometimes fails in CI, last on macOS with `-race` on `main` after the merge of #191: `waitFor: "send answer" not on the screen after 10s`, with the screen showing "No Questions yet" and "Turn cancelled.". The test presses Esc as soon as "agent is thinking" shows and expects the fake agent's Question to exist by then, but the fake records it in its own goroutine, so Esc can cancel the turn before the Question exists. A flaky test makes red CI runs that have to be re-run by hand.

## Who it is for

Maintainers and agents whose pull requests and `main` runs fail on this test for no fault of their change.

## How we know it worked

The test waits for the Question the fake agent records before it presses Esc, and passes every time when run many times in a row with `-race`.

## Out of scope

Changing the Grill screen or how a cancelled turn behaves; other flaky tests.
