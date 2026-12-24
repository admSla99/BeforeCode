---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-24T09:55:14Z
agent: claude-code
task: T-1
done: true
checks:
  - command: go test -count=1 ./cmd/bfc -run Crew
    result: passed
    rejects: true
    output: |2-
              Error: unknown flag: --json
      --- FAIL: TestCrewLogOfAnUnknownCrewmate (2.91s)
          crew_test.go:332: bfc crew log bfc-ewm6/T-1: unknown flag: --json
              Error: unknown flag: --json
          crew_test.go:332: bfc crew log bfc-ewm6/T-9: unknown flag: --json
              Error: unknown flag: --json
          crew_test.go:332: bfc crew log bfc-zzzz/T-1: unknown flag: --json
              Error: unknown flag: --json
          crew_test.go:332: bfc crew log bfc-ewm6: unknown flag: --json
              Error: unknown flag: --json
          crew_test.go:332: bfc crew log ../../config: unknown flag: --json
              Error: unknown flag: --json
      --- FAIL: TestCrewStatusOfADeadRunner (3.00s)
          crew_test.go:171: bfc [crew status --json]: unknown flag: --json
              Error: unknown flag: --json
      --- FAIL: TestCrewLogFollowsTheSession (3.04s)
          crew_test.go:259: bfc [crew log bfc-ewm6/T-1 --json]: unknown flag: --json
              Error: unknown flag: --json
      --- FAIL: TestCrewStatusMarksAQuietCrewmate (3.06s)
          crew_test.go:224: bfc [crew status --json]: unknown flag: --json
              Error: unknown flag: --json
      --- FAIL: TestCrewStatusShowsTheLastEntry (3.06s)
          crew_test.go:245: bfc [crew status --json]: unknown flag: --json
              Error: unknown flag: --json
      --- FAIL: TestCrewWritesNothing (6.54s)
          crew_test.go:362: bfc [crew status --json]: unknown flag: --json
              Error: unknown flag: --json
      --- FAIL: TestCrewStatusAfterTheSession (0.00s)
          --- FAIL: TestCrewStatusAfterTheSession/paused,_completed (3.40s)
              crew_test.go:189: bfc [crew status --json]: unknown flag: --json
                  Error: unknown flag: --json
          --- FAIL: TestCrewStatusAfterTheSession/blocked (9.08s)
              crew_test.go:206: bfc [crew status --json]: unknown flag: --json
                  Error: unknown flag: --json
      --- FAIL: TestCrewStatusListsTheTasksOfTheRunner (10.28s)
          crew_test.go:137: bfc [crew status --json]: unknown flag: --json
              Error: unknown flag: --json
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	10.435s
      FAIL
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: go test -count=3 ./cmd/bfc -run Crew
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t25.967s"
  - command: go test -count=1 ./cmd/bfc ./internal/docscheck
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/cmd/bfc	392.485s
      ok  	github.com/admSla99/BeforeCode/internal/docscheck	0.239s
---

`bfc crew status` and `bfc crew log` show the crewmates of a clone and their sessions.

## Changed
`cmd/bfc/crew.go` (both commands and the shared reader `readRunLog`), `tuirun.go` uses that reader, `implement.go` writes `at` into log lines, `work.go` shares which plans are shown, `docs/design.md` describes the JSON. Beyond the fields the plan names, `status` has `last_entry`, the last text or tool call of a working crewmate, because the panel of T-4 shows the last step. `model` after the end comes from the Handoff.

## Acceptance criteria
AC-1 to AC-5: covered by `cmd/bfc/crew_test.go`.

## Tests
`go build ./...`, the tests of `cmd/bfc` and `internal/docscheck` pass; the new tests failed without the command and with the tail cut one byte short.

## Left
none

## Questions
none
