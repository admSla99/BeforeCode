---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-28T22:06:50Z
agent: claude-code
model: sonnet
task: T-5
done: true
checks:
  - command: go test -count=1 ./internal/docscheck
    result: failed
    rejects: false
    output: |-
      --- FAIL: TestRealRepositoryPasses (0.00s)
          docscheck_test.go:56: the repository fails its own docs check:
              AGENTS.md has 1501 words, more than 1,500: move the excess to the page under docs/ that owns it (the table in AGENTS.md says which) and keep AGENTS.md short
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/docscheck	0.406s
      FAIL
  - command: go test -count=1 ./internal/docscheck
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/docscheck\t0.403s"
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: go vet ./cmd/bfc
    result: passed
    rejects: false
    output: ""
  - command: go test -count=1 ./cmd/bfc -run 'Help|TestRunnerWorksPlansSideBySide'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t29.905s"
  - command: go test -count=1 ./internal/docscheck
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/docscheck\t0.412s"
---

T-5 is committed as `05472235`: the docs and the `bfc run` help now say that one runner works several plans at once and that the steps after the last Task take room. **The pull request must say that this departs from ADR 0061**, which kept the runner to one plan at a time.

## Intent
Record how the runner works after T-1 to T-4 (AC-16, and T-5's list of documents).

## What changed
- **New ADR:** `docs/adr/0062-the-runner-works-several-plans-at-once.md`. I added "Amended by" notes to ADR 0037, 0055 and 0061, and an index line in `docs/README.md`.
- **Pages:** I updated `docs/design.md`, `docs/guide.md`, `CONTEXT.md` (Runner, Crewmate) and `AGENTS.md`.
- **Help:** `bfc run --help` now covers several plans, taking turns, the steps that wait for room, and going on with unfinished plans.
- **Small extra fix:** `docs/design.md` still said `i` runs up to `run.parallel` sessions, which has been wrong since ADR 0061.
- **`AGENTS.md` wording:** I shortened the runner line to stay under the 1,500-word limit.

## Verified
- `go test -count=1 ./internal/docscheck` passes. It failed twice along the way because `AGENTS.md` was too long.
- `go build ./...` and `go vet ./cmd/bfc` pass.
- `go test -count=1 ./cmd/bfc -run 'Help|TestRunnerWorksPlansSideBySide'` passes.
- I added or edited no tests, so there was no run against code that should be rejected.

## Risk
Low: apart from documents, only the help text of `bfc run` changed.

## Not done
I did not run the whole `cmd/bfc` package. Earlier Handoffs report that many of its tests fail inside an agent session because `bfc` refuses people-only commands, so CI has to confirm it.
