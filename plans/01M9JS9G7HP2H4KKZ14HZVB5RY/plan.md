## Context

`TestGrillEscCancelsTheTurn` (`internal/tui/grill_test.go`) starts a Grill turn with `g.hold` set, waits for "agent is thinking", presses Esc and expects the screen to show the agent's Question with "send answer". The fake agent (`fakeGrill.Turn`) records the Question in the turn's goroutine after it sent the first half of the text, while the screen shows "agent is thinking" as soon as the turn starts. When Esc arrives before the goroutine recorded the Question, the turn ends without it and the screen stays at "No Questions yet", as in the macOS CI failure on `main` (35128df, run 48767443174 attempt 1). `TestGrillEscBeforeTheQuestionIsRecorded` covers the other order on purpose with `askLate`, so the fake's behaviour stays as it is.

## Approach

Fix the test, not the screen: before pressing Esc, wait until the fake agent has recorded its Question. A helper `waitAsked(t, f, n)` in `grill_test.go` polls `f.askedCount()` under `f.mu` until it is at least `n`, and fails after `waitLimit` like `waitFor`. The comment in the test says why the wait is needed.

## Affected areas

- `internal/tui/grill_test.go`: `TestGrillEscCancelsTheTurn` and a new helper `waitAsked`.

## Out of scope

- The Grill screen, the turn's cancellation and `fakeGrill.Turn`.
- `TestGrillEscBeforeTheQuestionIsRecorded` and other flaky tests.
- `waitLimit` and `waitFor`.

## Tasks

- T-1: Add `waitAsked` and use it in `TestGrillEscCancelsTheTurn` before Esc; run the test many times with `-race`.

## Acceptance criteria

- AC-1: `TestGrillEscCancelsTheTurn` presses Esc only after the fake agent has recorded its Question (it waits through `waitAsked`).
- AC-2: `go test -race -run TestGrillEsc -count=50 ./internal/tui` passes.
- AC-3: `go test ./...` and `golangci-lint run` pass; no file outside `internal/tui/grill_test.go` changes.
