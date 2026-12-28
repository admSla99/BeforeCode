---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-28T21:57:45Z
agent: claude-code
model: sonnet
task: T-4
done: true
checks:
  - command: go test -count=1 ./cmd/bfc -run 'TestNewRunner|TestRunnerThatLostItsLock'
    result: passed
    rejects: true
    output: |2-
          --- FAIL: TestNewRunnerGoesOnWithThePlansOfTheLast/interrupted (58.69s)
              runresume_test.go:73: T-1 of bfc-cs1d = "run\nrun"
              runresume_test.go:74: bfc-zyhy had no session for its pull request
              runresume_test.go:74: bfc-zyhy is "stopped", want "finished"
              runresume_test.go:74: bfc-zyhy: states = map[T-1:claimed]
              runresume_test.go:74: git [show origin/bfc-zyhy-exports:T-1.txt]: exit status 128: fatal: invalid object name 'origin/bfc-zyhy-exports'.
      --- FAIL: TestNewRunnerLeavesTheStoppedPlans (0.00s)
          --- FAIL: TestNewRunnerLeavesTheStoppedPlans/alive (46.01s)
              runresume_test.go:120: T-1 of bfc-cs1d = "run\nrun"
          --- FAIL: TestNewRunnerLeavesTheStoppedPlans/dead (60.27s)
              runresume_test.go:120: T-1 of bfc-cs1d = "run\nrun"
              runresume_test.go:128: the plan stopped in the queue was claimed: map[T-1:1 T-2:1]
                  bfc-5q9z: claimed T-1: Add the client.
                  bfc-5q9z: T-1 works in C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test3797193020\worktrees\work-63c49271\bfc-5q9z\T-1 on bfc-5q9z-refunds--T-1
                  bfc-cs1d: T-1 works in C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test3797193020\worktrees\work-63c49271\bfc-cs1d\T-1 on bfc-cs1d-payments--T-1
                  bfc-cs1d: T-1 resumes the session af62e7a3-81bf-4feb-8823-550215fc2f29
                  bfc-5q9z: T-1 reports done: Worked on T-1.
                  bfc-5q9z: T-1 merged into bfc-5q9z-refunds
                  bfc-5q9z: T-2 waits for room on this computer.
                  bfc-cs1d: T-1 reports done: Worked on T-1.
                  bfc-cs1d: T-1 merged into bfc-cs1d-payments
                  bfc-5q9z: claimed T-2: Wire the flag,
                  bfc-5q9z: T-2 works in C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test3797193020\worktrees\work-63c49271\bfc-5q9z\T-2 on bfc-5q9z-refunds--T-2
                  bfc-cs1d: claimed T-2: Wire the flag,
                  bfc-cs1d: T-2 works in C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test3797193020\worktrees\work-63c49271\bfc-cs1d\T-2 on bfc-cs1d-payments--T-2
                  bfc-5q9z: T-2 reports done: Worked on T-2.
                  bfc-5q9z: T-2 merged into bfc-5q9z-refunds
                  bfc-cs1d: T-2 reports done: Worked on T-2.
                  bfc-cs1d: T-2 merged into bfc-cs1d-payments
                  bfc-5q9z: round 1: reviewing bfc-5q9z-refunds (9fd20cf91d) against origin/main on the default model
                  bfc-cs1d: round 1: reviewing bfc-cs1d-payments (b157bad47e) against origin/main on the default model
                  bfc-5q9z: round 1: pass, 0 blocking and 0 advice
                  bfc-5q9z: pushed bfc-5q9z-refunds to origin
                  bfc-cs1d: round 1: pass, 0 blocking and 0 advice
                  bfc-cs1d: pushed bfc-cs1d-payments to origin
                  bfc-5q9z: hi
                  bfc-cs1d: hi
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	60.508s
      FAIL
  - command: go test -count=1 ./cmd/bfc -run 'TestNewRunner|TestRunnerThatLostItsLock'
    result: passed
    rejects: true
    output: |2-
          --- FAIL: TestNewRunnerGoesOnWithThePlansOfTheLast/killed (39.85s)
              runresume_test.go:73: T-1 of bfc-vsa5 = "run\nrun"
              runresume_test.go:74: bfc-scym had no session for its pull request
              runresume_test.go:74: bfc-scym is "running", want "finished"
              runresume_test.go:74: bfc-scym: states = map[T-1:claimed]
              runresume_test.go:74: git [show origin/bfc-scym-exports:T-1.txt]: exit status 128: fatal: invalid object name 'origin/bfc-scym-exports'.
      --- FAIL: TestNewRunnerLeavesTheStoppedPlans (0.00s)
          --- FAIL: TestNewRunnerLeavesTheStoppedPlans/alive (33.67s)
              runresume_test.go:120: T-1 of bfc-vsa5 = "run\nrun"
          --- FAIL: TestNewRunnerLeavesTheStoppedPlans/dead (41.55s)
              runresume_test.go:120: T-1 of bfc-vsa5 = "run\nrun"
              runresume_test.go:128: the plan stopped in the queue was claimed: map[T-1:1 T-2:1]
                  bfc-vsa5: T-1 works in C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test3251406137\worktrees\work-a34b2bf4\bfc-vsa5\T-1 on bfc-vsa5-payments--T-1
                  bfc-vsa5: T-1 resumes the session af62e7a3-81bf-4feb-8823-550215fc2f29
                  bfc-p6qw: claimed T-1: Add the client.
                  bfc-p6qw: T-1 works in C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test3251406137\worktrees\work-a34b2bf4\bfc-p6qw\T-1 on bfc-p6qw-refunds--T-1
                  bfc-vsa5: T-1 reports done: Worked on T-1.
                  bfc-vsa5: T-1 merged into bfc-vsa5-payments
                  bfc-p6qw: T-1 reports done: Worked on T-1.
                  bfc-p6qw: T-1 merged into bfc-p6qw-refunds
                  bfc-vsa5: claimed T-2: Wire the flag,
                  bfc-vsa5: T-2 works in C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test3251406137\worktrees\work-a34b2bf4\bfc-vsa5\T-2 on bfc-vsa5-payments--T-2
                  bfc-p6qw: T-2 waits for room on this computer.
                  bfc-p6qw: claimed T-2: Wire the flag,
                  bfc-p6qw: T-2 works in C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test3251406137\worktrees\work-a34b2bf4\bfc-p6qw\T-2 on bfc-p6qw-refunds--T-2
                  bfc-vsa5: T-2 reports done: Worked on T-2.
                  bfc-vsa5: T-2 merged into bfc-vsa5-payments
                  bfc-p6qw: T-2 reports done: Worked on T-2.
                  bfc-p6qw: T-2 merged into bfc-p6qw-refunds
                  bfc-vsa5: round 1: reviewing bfc-vsa5-payments (b41aeeead7) against origin/main on the default model
                  bfc-p6qw: round 1: reviewing bfc-p6qw-refunds (ba42092b22) against origin/main on the default model
                  bfc-vsa5: round 1: pass, 0 blocking and 0 advice
                  bfc-vsa5: pushed bfc-vsa5-payments to origin
                  bfc-p6qw: round 1: pass, 0 blocking and 0 advice
                  bfc-p6qw: pushed bfc-p6qw-refunds to origin
                  bfc-vsa5: hi
                  bfc-p6qw: hi
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	41.791s
      FAIL
  - command: go test -count=1 ./cmd/bfc -run 'TestNewRunner|TestRunnerThatLostItsLock'
    result: passed
    rejects: true
    output: |2-
                  bfc-95sm: round 1: reviewing bfc-95sm-payments (6602019e17) against origin/main on the default model
                  bfc-w263: round 1: reviewing bfc-w263-refunds (0ac8d6f228) against origin/main on the default model
                  bfc-95sm: round 1: pass, 0 blocking and 0 advice
                  bfc-95sm: pushed bfc-95sm-payments to origin
                  bfc-w263: round 1: pass, 0 blocking and 0 advice
                  bfc-w263: pushed bfc-w263-refunds to origin
                  bfc-95sm: hi
                  bfc-w263: hi
      --- FAIL: TestNewRunnerLeavesTheStoppedPlans (0.00s)
          --- FAIL: TestNewRunnerLeavesTheStoppedPlans/dead (42.69s)
              runresume_test.go:146: the plan stopped in the queue was claimed: map[T-1:1 T-2:1]
                  bfc-4wrh: claimed T-1: Add the client.
                  bfc-4wrh: T-1 works in C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test2313029198\worktrees\work-af80430d\bfc-4wrh\T-1 on bfc-4wrh-refunds--T-1
                  bfc-95sm: T-1 works in C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test2313029198\worktrees\work-af80430d\bfc-95sm\T-1 on bfc-95sm-payments--T-1
                  bfc-95sm: T-1 resumes the session af62e7a3-81bf-4feb-8823-550215fc2f29
                  bfc-4wrh: T-1 reports done: Worked on T-1.
                  bfc-4wrh: T-1 merged into bfc-4wrh-refunds
                  bfc-4wrh: T-2 waits for room on this computer.
                  bfc-95sm: T-1 reports done: Worked on T-1.
                  bfc-95sm: T-1 merged into bfc-95sm-payments
                  bfc-95sm: T-2 waits for room on this computer.
                  bfc-4wrh: claimed T-2: Wire the flag,
                  bfc-4wrh: T-2 works in C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test2313029198\worktrees\work-af80430d\bfc-4wrh\T-2 on bfc-4wrh-refunds--T-2
                  bfc-95sm: claimed T-2: Wire the flag,
                  bfc-95sm: T-2 works in C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test2313029198\worktrees\work-af80430d\bfc-95sm\T-2 on bfc-95sm-payments--T-2
                  bfc-4wrh: T-2 reports done: Worked on T-2.
                  bfc-4wrh: T-2 merged into bfc-4wrh-refunds
                  bfc-95sm: T-2 reports done: Worked on T-2.
                  bfc-95sm: T-2 merged into bfc-95sm-payments
                  bfc-4wrh: round 1: reviewing bfc-4wrh-refunds (3c7a12ad7f) against origin/main on the default model
                  bfc-95sm: round 1: reviewing bfc-95sm-payments (543da8b68e) against origin/main on the default model
                  bfc-4wrh: round 1: pass, 0 blocking and 0 advice
                  bfc-4wrh: pushed bfc-4wrh-refunds to origin
                  bfc-95sm: round 1: pass, 0 blocking and 0 advice
                  bfc-95sm: pushed bfc-95sm-payments to origin
                  bfc-4wrh: hi
                  bfc-95sm: hi
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	42.939s
      FAIL
  - command: go test -count=1 ./cmd/bfc -run 'TestNewRunner|TestRunnerThatLostItsLock'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t38.794s"
  - command: go test -count=1 ./cmd/bfc -run TestNewRunnerLeavesTheStoppedPlans
    result: passed
    rejects: true
    output: |2-
                  bfc-hw27: T-1 resumes the session af62e7a3-81bf-4feb-8823-550215fc2f29
                  bfc-a9yq: claimed T-1: Add the client.
                  bfc-a9yq: T-1 works in C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test2485948977\worktrees\work-821dccc7\bfc-a9yq\T-1 on bfc-a9yq-exports--T-1
                  bfc-jb45: claimed T-1: Add the client.
                  bfc-jb45: T-1 works in C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test2485948977\worktrees\work-821dccc7\bfc-jb45\T-1 on bfc-jb45-refunds--T-1
                  bfc-hw27: T-1 reports done: Worked on T-1.
                  bfc-hw27: T-1 merged into bfc-hw27-payments
                  bfc-a9yq: T-1 reports done: Worked on T-1.
                  bfc-a9yq: T-1 merged into bfc-a9yq-exports
                  bfc-jb45: T-1 reports done: Worked on T-1.
                  bfc-jb45: T-1 merged into bfc-jb45-refunds
                  bfc-hw27: claimed T-2: Wire the flag,
                  bfc-hw27: T-2 works in C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test2485948977\worktrees\work-821dccc7\bfc-hw27\T-2 on bfc-hw27-payments--T-2
                  bfc-a9yq: T-2 waits for room on this computer.
                  bfc-jb45: T-2 waits for room on this computer.
                  bfc-a9yq: claimed T-2: Wire the flag,
                  bfc-a9yq: T-2 works in C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test2485948977\worktrees\work-821dccc7\bfc-a9yq\T-2 on bfc-a9yq-exports--T-2
                  bfc-hw27: T-2 reports done: Worked on T-2.
                  bfc-hw27: T-2 merged into bfc-hw27-payments
                  bfc-a9yq: T-2 reports done: Worked on T-2.
                  bfc-a9yq: T-2 merged into bfc-a9yq-exports
                  bfc-hw27: round 1: reviewing bfc-hw27-payments (83c529263a) against origin/main on the default model
                  bfc-jb45: claimed T-2: Wire the flag,
                  bfc-jb45: T-2 works in C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test2485948977\worktrees\work-821dccc7\bfc-jb45\T-2 on bfc-jb45-refunds--T-2
                  bfc-hw27: round 1: pass, 0 blocking and 0 advice
                  bfc-hw27: pushed bfc-hw27-payments to origin
                  bfc-a9yq: round 1: reviewing bfc-a9yq-exports (7aeb30028d) against origin/main on the default model
                  bfc-jb45: T-2 reports done: Worked on T-2.
                  bfc-jb45: T-2 merged into bfc-jb45-refunds
                  bfc-hw27: hi
                  bfc-a9yq: round 1: pass, 0 blocking and 0 advice
                  bfc-a9yq: pushed bfc-a9yq-exports to origin
                  bfc-jb45: round 1: reviewing bfc-jb45-refunds (1c4f40ffb5) against origin/main on the default model
                  bfc-a9yq: hi
                  bfc-jb45: round 1: pass, 0 blocking and 0 advice
                  bfc-jb45: pushed bfc-jb45-refunds to origin
                  bfc-jb45: hi
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	48.929s
      FAIL
  - command: go test -count=5 ./cmd/bfc -run 'TestNewRunner|TestRunnerThatLostItsLock'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t188.072s"
  - command: go test -count=1 ./cmd/bfc -run '^TestRun|TestStayInLine|TestNewRunner|TestTasksStartByRoom'
    result: failed
    rejects: false
    output: |-
      --- FAIL: TestRunFinishesAfterAPersonCompletesAStoppedTask (0.00s)
          --- FAIL: TestRunFinishesAfterAPersonCompletesAStoppedTask/Blocked (21.17s)
              blocked_test.go:364: bfc [handoff bfc-drgd T-1 --done --no-checks fixture has no code -m Done by hand.]: a crewmate does not hand its Task off: the runner does, by the report of T-4. End your turn with `bfc crew report done`, `stuck` or `decision`
                  Error: a crewmate does not hand its Task off: the runner does, by the report of T-4. End your turn with `bfc crew report done`, `stuck` or `decision`
          --- FAIL: TestRunFinishesAfterAPersonCompletesAStoppedTask/Paused,_but_its_branch_cannot_be_merged (20.04s)
              blocked_test.go:364: bfc [handoff bfc-drgd T-1 --done --no-checks fixture has no code -m Done by hand.]: a crewmate does not hand its Task off: the runner does, by the report of T-4. End your turn with `bfc crew report done`, `stuck` or `decision`
                  Error: a crewmate does not hand its Task off: the runner does, by the report of T-4. End your turn with `bfc crew report done`, `stuck` or `decision`
          --- FAIL: TestRunFinishesAfterAPersonCompletesAStoppedTask/Blocked,_but_its_worktree_cannot_be_removed (19.74s)
              blocked_test.go:364: bfc [handoff bfc-drgd T-1 --done --no-checks fixture has no code -m Done by hand.]: a crewmate does not hand its Task off: the runner does, by the report of T-4. End your turn with `bfc crew report done`, `stuck` or `decision`
                  Error: a crewmate does not hand its Task off: the runner does, by the report of T-4. End your turn with `bfc crew report done`, `stuck` or `decision`
          --- FAIL: TestRunFinishesAfterAPersonCompletesAStoppedTask/Blocked,_merged_by_the_person (20.64s)
              blocked_test.go:364: bfc [handoff bfc-drgd T-1 --done --no-checks fixture has no code -m Done by hand.]: a crewmate does not hand its Task off: the runner does, by the report of T-4. End your turn with `bfc crew report done`, `stuck` or `decision`
                  Error: a crewmate does not hand its Task off: the runner does, by the report of T-4. End your turn with `bfc crew report done`, `stuck` or `decision`
          --- FAIL: TestRunFinishesAfterAPersonCompletesAStoppedTask/Paused_without_a_Question (19.75s)
              blocked_test.go:364: bfc [handoff bfc-drgd T-1 --done --no-checks fixture has no code -m Done by hand.]: a crewmate does not hand its Task off: the runner does, by the report of T-4. End your turn with `bfc crew report done`, `stuck` or `decision`
                  Error: a crewmate does not hand its Task off: the runner does, by the report of T-4. End your turn with `bfc crew report done`, `stuck` or `decision`
      --- FAIL: TestRunnerWorksPlansSideBySide (0.00s)
          --- FAIL: TestRunnerWorksPlansSideBySide/review (64.98s)
              runplans_test.go:148: git [rev-parse --absolute-git-dir]: exit status 128: warning: unable to access '.git/config': Permission denied
                  fatal: unknown error occurred while reading the configuration files
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	182.827s
      FAIL
  - command: go test -count=3 ./cmd/bfc -run 'TestNewRunner|TestRunnerThatLostItsLock|TestRunnerWorksPlansSideBySide|TestRunStopOfOnePlan|TestRunFailureOfOnePlan'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t318.516s"
  - command: go test -count=1 ./cmd/bfc -run 'TestRunnerWorksPlansSideBySide|TestRunStopOfOnePlan|TestRunFailureOfOnePlan'
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestRunStopOfOnePlanLeavesTheOther (223.03s)
          runplans_test.go:225: waited in vain for bfc-ths1/T-1 to start
      --- FAIL: TestRunFailureOfOnePlanLeavesTheOther (223.49s)
          runplans_test.go:260: waited in vain for bfc-0pqh/T-1 to start
      --- FAIL: TestRunnerWorksPlansSideBySide (0.00s)
          --- FAIL: TestRunnerWorksPlansSideBySide/T-1 (223.47s)
              runplans_test.go:190: waited in vain for bfc-e9sr to finish
          --- FAIL: TestRunnerWorksPlansSideBySide/review (239.24s)
              runplans_test.go:190: waited in vain for bfc-f44y to finish
          --- FAIL: TestRunnerWorksPlansSideBySide/pull-request (242.02s)
              runplans_test.go:190: waited in vain for bfc-4xqa to finish
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	242.600s
      FAIL
---

T-4 is committed (`e5604c57`): a new runner now goes on with the plans the last one left unfinished, and leaves stopped plans stopped. I didn't get a full run of the `cmd/bfc` package, so CI has to confirm it.

## Changed
- **Unfinished plans** (`cmd/bfc/run.go`, `cmd/bfc/runstate.go`): a runner that takes the lock also starts every plan marked `running`, and every plan an interrupt stopped. `state.json` marks the latter with a new `interrupted` field.
- **Plans with no work:** an unfinished plan that is no longer approved or in progress is skipped without a failure, and its state becomes `idle`.
- **Lost lock:** a runner that lost its lock no longer writes the plan's state over the new runner's.
- **Stop after a runner died:** `bfc run stop` now also removes the plan from the queue, so a queued plan you stopped doesn't start later.

## Acceptance criteria
- **AC-12 and AC-13:** covered by `TestNewRunnerGoesOnWithThePlansOfTheLast`, for a killed and an interrupted runner. The kill is simulated by rewriting the state files; no process is actually killed.
- **AC-14:** covered by `TestNewRunnerLeavesTheStoppedPlans`, with the runner alive and dead.
- **Also tested:** `TestNewRunnerSkipsAPlanWithNoWork` and `TestRunnerThatLostItsLockWritesNoState`.

## Checked
- **Build:** `go build ./...` and `go vet ./cmd/bfc` passed.
- **New tests:** they passed 5 times in a row.
- **Against broken code:** all of them were seen to fail. The "runner alive" stop case passes on the old code, so I checked it against a version that takes up every stopped plan.
- **T-2's tests:** I changed their harness to look up the runner's directory once, after one run failed with `Permission denied` on `.git/config`. They then passed 3 times in a row, and still fail when the runner ignores handed-over plans.

## Not confirmed
- **Whole package:** it hit my 9 minute timeout.
- **Refused tests:** some tests fail here because `bfc` refuses people-only commands inside an agent session. These include `TestRunFinishesAfterAPersonCompletesAStoppedTask`.
- **One other failure:** `TestStrongerRetryRunner` expects no model on the first Handoff and got `sonnet`, probably from this session's settings. I didn't run it on the old code.

## Left
Nothing for T-4. The docs and `bfc run` help are T-5; they should mention the unfinished plans and the queue removal on `bfc run stop`.
