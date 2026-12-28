---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-28T22:03:54Z
agent: claude-code
model: sonnet
task: T-3
done: true
checks:
  - command: go test -count=1 ./cmd/bfc -run 'StepsOfTheRunnerWaitForRoom|AStoppedStep'
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestTheStepsOfTheRunnerWaitForRoom (202.40s)
          runsteps_test.go:163: waited in vain for session 3 in the line
      --- FAIL: TestAStoppedStepGivesItsRoomBack (0.00s)
          --- FAIL: TestAStoppedStepGivesItsRoomBack/waiting (202.40s)
              runsteps_test.go:221: waited in vain for the Change review in the line
          --- FAIL: TestAStoppedStepGivesItsRoomBack/running (202.43s)
              runsteps_test.go:221: waited in vain for the Change review in the line
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	202.703s
      FAIL
  - command: go test -count=1 ./internal/core -run TestPhaseOf
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestPhaseOf (0.00s)
          --- FAIL: TestPhaseOf/queued:_the_pull_request_waits_for_room (0.00s)
              phase_test.go:282: phase = {Name:reviewing Message:The runner opens the pull request. WaitsOn:[] Command:} (ok true), want queued
          --- FAIL: TestPhaseOf/queued:_the_Change_review_waits_for_room (0.00s)
              phase_test.go:282: phase = {Name:reviewing Message:Round 1 of the Change review is under way. WaitsOn:[] Command:} (ok true), want queued
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/core	0.649s
      FAIL
  - command: go test -count=1 ./cmd/bfc -run ARefusedStep
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestARefusedStepGivesItsRoomBack (0.00s)
          --- FAIL: TestARefusedStepGivesItsRoomBack/review (59.99s)
              runsteps_test.go:265: left in the room: ["bfc-944x/change-review"] at work, [] in the line
          --- FAIL: TestARefusedStepGivesItsRoomBack/fix (62.60s)
              runsteps_test.go:265: left in the room: ["bfc-y5bw/change-review" "bfc-y5bw/change-review"] at work, [] in the line
          --- FAIL: TestARefusedStepGivesItsRoomBack/pull_request (68.53s)
              runsteps_test.go:265: left in the room: ["bfc-6tbc/change-review" "bfc-6tbc/change-review" "bfc-6tbc/change-review" "bfc-6tbc/pull-request"] at work, [] in the line
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	68.965s
      FAIL
  - command: go test -count=5 ./cmd/bfc -run 'StepsOfTheRunnerWaitForRoom|AStoppedStep|ARefusedStep'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t216.491s"
  - command: go test -count=5 ./internal/core -run TestPhaseOf
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/core\t0.978s"
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: go vet ./cmd/bfc ./internal/core
    result: passed
    rejects: false
    output: ""
---

T-3 is done and committed as `1756bb86`: the Change review, its fix sessions and the pull request session now wait for room and count in it.

**What changed**
- Each of these sessions takes a place as `<Short ID>/change-review` or `<Short ID>/pull-request` before it starts. It gives the place back when it ends, is refused at the limit or is stopped.
- While a step waits, `bfc work` shows the plan as Queued for room. This needed a small change in `internal/core/phase.go`, which `plan.md` doesn't list under affected areas.
- The main code is `waitForStep` in `cmd/bfc/crewlimit.go`.

**Criteria:** AC-6, AC-7 and AC-8 are covered by the new tests in `cmd/bfc/runsteps_test.go`, plus two new rows in `TestPhaseOf`. For AC-7, the test checks that the room refuses another Task while a step runs; it doesn't start a second plan.

**What I checked**
- `go build ./...` and `go vet ./cmd/bfc ./internal/core` passed.
- The new tests failed without the change and then passed 5 times in a row. The refused-step test can't fail on the old code, so I ran it against a version that never gives the place back, and it failed there.

**Not verified**
- **Whole `cmd/bfc` package:** 810 tests passed, 143 failed and 2 were skipped. Most failures show `bfc` refusing people-only commands inside an agent; I didn't read every one.
    - I reran five less obvious ones. Four fail the same way without my change, and `TestTasksStartByRoom` passed on its own.
- **`TestTheStepsOfTheRunnerWaitAtTheLimit`:** this existing test covers the code I changed, but it needs `bfc crew resume`, which is refused here. **CI needs to run it.**

**One blocked command:** the shell gate refused an inline script that edited comments and committed, apparently reading the `//` in the Go comments as the path `/`. Nothing from it ran. I made those edits with the Edit tool and committed with a plain `git` command; nothing outside the worktree was involved.

**Left for T-5:** the docs still don't say that these steps take room.
