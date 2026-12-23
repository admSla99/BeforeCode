---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T08:44:57Z
agent: claude-code
task: T-2
done: true
checks:
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: go test -count=1 -run 'Grill|Thread|Firstmate|FirstMate|Answer|Doctor|Models' ./cmd/bfc
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t130.158s"
  - command: go test -count=1 -run 'Run|Review|Implement|Check|Blocked|Retry|Usage|Report' ./cmd/bfc
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t208.649s"
  - command: go test -count=1 ./internal/doctor ./internal/docscheck
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/doctor	1.294s
      ok  	github.com/admSla99/BeforeCode/internal/docscheck	0.234s
  - command: go test -C C:/Users/Adam/AppData/Local/Temp/claude/56b5b34abfbe05e3/9bf18cad-330d-4a1d-860e-61fd62405517/scratchpad/m301/only-reported -count=1 -run 'EverySessionAppends|WithoutAReport' ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestASessionWithoutAReportIsLoggedAsNotReported (0.00s)
          --- FAIL: TestASessionWithoutAReportIsLoggedAsNotReported/says_nothing (1.45s)
              usagelog_test.go:206: open C:\Users\Adam\AppData\Local\Temp\TestASessionWithoutAReportIsLoggedAsNotReportedsays_nothing1479620685\001\sub\usage.jsonl: The system cannot find the path specified.
          --- FAIL: TestASessionWithoutAReportIsLoggedAsNotReported/no_usage_told (1.45s)
              usagelog_test.go:206: open C:\Users\Adam\AppData\Local\Temp\TestASessionWithoutAReportIsLoggedAsNotReportedno_usage_told3183325913\001\sub\usage.jsonl: The system cannot find the path specified.
          --- FAIL: TestASessionWithoutAReportIsLoggedAsNotReported/exits (1.45s)
              usagelog_test.go:206: open C:\Users\Adam\AppData\Local\Temp\TestASessionWithoutAReportIsLoggedAsNotReportedexits3275231307\001\sub\usage.jsonl: The system cannot find the path specified.
          --- FAIL: TestASessionWithoutAReportIsLoggedAsNotReported/is_stopped (1.95s)
              usagelog_test.go:203: events = [], want the Error of the stop
              usagelog_test.go:206: open C:\Users\Adam\AppData\Local\Temp\TestASessionWithoutAReportIsLoggedAsNotReportedis_stopped768509661\001\sub\usage.jsonl: The system cannot find the path specified.
      --- FAIL: TestEverySessionAppendsItsUsage (0.00s)
          --- FAIL: TestEverySessionAppendsItsUsage/the_Tasks,_the_reviews_and_a_fix_of_a_run (7.68s)
              usagelog_test.go:86: bfc run: bfc-jcy3: bfc-jcy3: round 1 of the Change review failed: the reviewer's answer cannot be read: the answer is neither a JSON object nor a reply that ends with one in a ```json fence
                  claimed T-1: Add the client.
                  T-1 works in C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test2800599856\worktrees\repo-8123f462\bfc-jcy3\T-1 on bfc-jcy3-payments--T-1
                  T-1 merged into bfc-jcy3-payments
                  claimed T-2: Wire the flag,
                  T-2 works in C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test2800599856\worktrees\repo-8123f462\bfc-jcy3\T-2 on bfc-jcy3-payments--T-2
                  T-2 merged into bfc-jcy3-payments
                  round 1: reviewing bfc-jcy3-payments (d1dd530f8c) against main on opus
                  round 1 failed: the reviewer's answer cannot be read: the answer is neither a JSON object nor a reply that ends with one in a ```json fence; its log is C:\Users\Adam\AppData\Local\Temp\TestEverySessionAppendsItsUsagethe_Tasks,_the_reviews_and_a_fix2883785483\001\repo\.git\beforecode\run\bfc-jcy3\review-1.log
                  the Change review failed: bfc-jcy3: round 1 of the Change review failed: the reviewer's answer cannot be read: the answer is neither a JSON object nor a reply that ends with one in a ```json fence
                  Error: bfc-jcy3: bfc-jcy3: round 1 of the Change review failed: the reviewer's answer cannot be read: the answer is neither a JSON object nor a reply that ends with one in a ```json fence
          --- FAIL: TestEverySessionAppendsItsUsage/the_pull_request (10.78s)
              usagelog_test.go:110: the run failed: bfc-tc3n: bfc-tc3n: round 1 of the Change review failed: the reviewer's answer cannot be read: the answer is neither a JSON object nor a reply that ends with one in a ```json fence
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	11.205s
      FAIL
---

Every session bfc starts appends one line with its usage to a log of the clone.

## Changed
cmd/bfc/usagelog.go (new): the log and usageLog.start, through which every session starts. checkturn.go, changereview.go, implementwork.go, tuigrill.go, tuithread.go, firstmate.go, doctor.go: they name their role. internal/doctor: Self.Start. ADR 0050.

## Acceptance criteria
AC-4, AC-6: TestEverySessionAppendsItsUsage. AC-5: TestASessionWithoutAReportIsLoggedAsNotReported. AC-7: TestALogThatCannotBeWrittenLeavesTheSessionAlone; the reading half comes with T-3.

## Tests
Six broken copies, each caught. The existing tests of every role pass.

## Left
none

## Questions
none
