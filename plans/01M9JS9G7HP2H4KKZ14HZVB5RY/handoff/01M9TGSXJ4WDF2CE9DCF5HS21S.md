---
author:
  name: Adam Slaninka
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-14T14:55:13Z
agent: claude-code
task: T-1
done: false
---

waitAsked added and used before Esc in TestGrillEscCancelsTheTurn; not verified: go build/test could not run

## Changed
internal/tui/grill_test.go: new helper waitAsked(t, f, n) polls f.askedCount() under f.mu until >= n, fails after waitLimit; TestGrillEscCancelsTheTurn calls waitAsked(t, g, 1) after "agent is thinking" and before Esc, with a comment saying why. Commit cfec38c on bfc-p2h4-fix-the-flaky-testgrillesccancelstheturn (pushed). No other file changed.

## Acceptance criteria
AC-1: covered by the code change (not yet run).
AC-2: not verified.
AC-3: not verified; only grill_test.go changed.

## Tests
None ran: the agent's session was not permitted to run go build, go test or golangci-lint (each needed approval that a non-interactive run cannot give).

## Left
Run go build ./..., go test -race -run TestGrillEsc -count=50 ./internal/tui, go test -race ./internal/tui and golangci-lint run. If they pass, hand off T-1 with --done and open the PR (body with "Closes"/"Plan: bfc-p2h4"). If they fail, fix waitAsked in grill_test.go.

## Questions
none
