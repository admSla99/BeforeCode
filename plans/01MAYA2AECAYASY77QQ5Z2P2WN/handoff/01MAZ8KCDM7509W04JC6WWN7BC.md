---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-28T21:23:44Z
agent: claude-code
model: sonnet
task: T-2
done: true
checks:
  - command: go test -count=1 ./cmd/bfc -run 'TestRunnerWorksPlansSideBySide|TestRunStopOfOnePlan|TestRunFailureOfOnePlan'
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestRunFailureOfOnePlanLeavesTheOther (107.09s)
          runplans_test.go:254: waited in vain for bfc-j00s/T-1 to start
      --- FAIL: TestRunStopOfOnePlanLeavesTheOther (107.16s)
          runplans_test.go:219: waited in vain for bfc-wghh/T-1 to start
      --- FAIL: TestRunnerWorksPlansSideBySide (0.00s)
          --- FAIL: TestRunnerWorksPlansSideBySide/T-1 (107.14s)
              runplans_test.go:184: waited in vain for bfc-9efx to finish
          --- FAIL: TestRunnerWorksPlansSideBySide/review (113.27s)
              runplans_test.go:184: waited in vain for bfc-11yv to finish
          --- FAIL: TestRunnerWorksPlansSideBySide/pull-request (114.32s)
              runplans_test.go:184: waited in vain for bfc-dvmp to finish
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	114.501s
      FAIL
  - command: go test -count=1 ./cmd/bfc -run TestStayInLineKeeps
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestStayInLineKeepsTheOtherPlans (0.02s)
          runplans_test.go:303: the line = ["bfc-aaaa/T-2"], want ["bfc-aaaa/T-2" "bfc-bbbb/T-1"]
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	0.143s
      FAIL
  - command: go test -count=1 ./cmd/bfc -run TestRunnerWorksPlansSideBySide/review
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestRunnerWorksPlansSideBySide (0.00s)
          --- FAIL: TestRunnerWorksPlansSideBySide/review (107.80s)
              runplans_test.go:184: waited in vain for bfc-74xp to finish
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	107.961s
      FAIL
  - command: go test -count=5 ./cmd/bfc -run 'TestRunnerWorksPlansSideBySide|TestRunStopOfOnePlan|TestRunFailureOfOnePlan|TestStayInLineKeeps'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t152.240s"
  - command: go test -count=5 ./cmd/bfc -run '^TestImplementRunPushesThePlanBranchAndOpensThePullRequest$'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t61.672s"
  - command: go test -count=1 ./cmd/bfc -run '^TestImplementRunPushesThePlanBranchAndOpensThePullRequest$'
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestImplementRunPushesThePlanBranchAndOpensThePullRequest (17.40s)
          implementwork_test.go:431: the result does not end with the pull request's line:
              claimed T-1: Add the client.
              T-1 works in C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test2005228560\worktrees\work-6e748efd\bfc-jv4z\T-1 on bfc-jv4z-payments--T-1
              T-1 reports done: Worked on T-1.
              T-1 merged into bfc-jv4z-payments
              claimed T-2: Wire the flag,
              T-2 works in C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test2005228560\worktrees\work-6e748efd\bfc-jv4z\T-2 on bfc-jv4z-payments--T-2
              T-2 reports done: Worked on T-2.
              T-2 merged into bfc-jv4z-payments
              round 1: reviewing bfc-jv4z-payments (42ab03c99e) against origin/main on the default model
              round 1: pass, 0 blocking and 0 advice
              pushed bfc-jv4z-payments to origin
              hi
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	17.579s
      FAIL
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: go vet ./cmd/bfc
    result: passed
    rejects: false
    output: ""
  - command: go test -count=1 ./cmd/bfc -run 'TestImplementRunPushesThePlanBranchAndOpensThePullRequest|TestRunnerWorksPlansSideBySide|TestRunStopOfOnePlan|TestRunFailureOfOnePlan|TestStayInLineKeeps|TestRunParallel|TestTasksStartByRoom|TestPlansTakeTurns'
    result: failed
    rejects: false
    output: |-
      --- FAIL: TestTasksStartByRoom (0.00s)
          --- FAIL: TestTasksStartByRoom/5 (46.80s)
              runparallel_test.go:254: bfc-g7ya: T-1: claude exited with status 2: Get "http://127.0.0.1:61341/T-1": context deadline exceeded (Client.Timeout exceeded while awaiting headers)
                  bfc-g7ya: T-2: claude exited with status 2: Get "http://127.0.0.1:61341/T-2": context deadline exceeded (Client.Timeout exceeded while awaiting headers)
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	56.862s
      FAIL
  - command: go test -count=1 ./cmd/bfc -run 'TestImplementRunPushesThePlanBranchAndOpensThePullRequest|TestRunnerWorksPlansSideBySide|TestRunStopOfOnePlan|TestRunFailureOfOnePlan|TestStayInLineKeeps|TestRunParallel|TestTasksStartByRoom|TestPlansTakeTurns'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t46.430s"
---

T-2 is done and committed: one runner now works several approved plans at the same time.

## Changed
- **Dispatcher** (`cmd/bfc/run.go`): each plan runs in its own goroutine, and a plan handed to a live runner starts at once. A failed or stopped plan doesn't end the others, while an interrupt or a lost lock still ends all of them.
- **Shared mutex:** all plans share it for Claims, worktrees, merges, pushes and the git work after the last Task. It is released during agent turns, including the Change review, its fix sessions, the pull request session and the plan check, and while waiting at the subscription limit.
- **Line for room:** `stayInLine` now removes only the entries of its own plan.
- **Output:** every line about a plan names its Short ID, including multi-line failures.
- **Commits:** `78043906`, `a485584c`, `a0ee750e` and `ace5093e`.

## Acceptance criteria
- **Covered by `cmd/bfc/runplans_test.go`:** AC-1, AC-2, AC-9, AC-10, AC-11 and AC-15.
- **Not tested for AC-11:** both plans write the same files and each gets its own pull request, but no test checks the merge history between the two branches.

## Checks
- `go build ./...` and `go vet ./cmd/bfc` passed.
- The new tests passed 5 times in a row, before I later raised their wait limit from 90 s to 3 minutes; they passed again after that.
- Each new test was seen to fail against broken code:

| Broken on purpose | Failure shown |
| --- | --- |
| One plan at a time | Side-by-side, stop and failure tests waited in vain for the second plan |
| Line cleanup removes every plan's entries | The line lost `bfc-bbbb/T-1` |
| Change review keeps the mutex | The second plan never finished |
| Lines not prefixed with the plan | The pull request test failed on its last line |

## One existing test changed
`TestImplementRunPushesThePlanBranchAndOpensThePullRequest` expected the last output line to be exactly `hi`. It now expects `<Short ID>: hi`, as AC-15 requires, and is just as strict.

## Not verified
- **Whole package:** 142 `cmd/bfc` tests fail here, mostly or entirely because this session's markers make `bfc` refuse people-only commands; I didn't read every failure. The base commit also had 142 failures.
    - The only test failing with my change and not on the base was the one above, now fixed.
    - A test that stops early this way could hide a later assertion on output lines, so **CI needs to confirm the package**.
- **One other failure:** `TestTasksStartByRoom/5`, which I didn't edit, failed once in a combined run when its fake session timed out after 15 s. It passed in the later runs.

## Left
Nothing for T-2. Steps taking room is T-3, resuming after a crash is T-4, and the docs and `bfc run` help are T-5.
