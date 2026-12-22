---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-22T18:07:06Z
agent: claude-code
task: T-1
done: true
checks:
  - command: go test -count=1 -run 'TestPhaseOf|TestTaskSince' ./internal/core
    result: passed
    rejects: true
    output: |-
      # github.com/admSla99/BeforeCode/internal/core [github.com/admSla99/BeforeCode/internal/core.test]
      internal\core\phase.go:194:9: declared and not used: at
      FAIL	github.com/admSla99/BeforeCode/internal/core [build failed]
      FAIL
  - command: go test -count=5 ./internal/core
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/core\t0.566s"
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: go test -count=1 -run 'TestPhaseOf|TestTaskSince' ./internal/core
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestTaskSince (0.00s)
          phase_test.go:254: a Claim that lost counts: map[T-1:2026-12-22 10:04:00 +0000 UTC]
      --- FAIL: TestPhaseOfOnlyWherePlansHaveWork (0.00s)
          phase_test.go:228: done: phase {Name:ready Message:Nothing works on the plan; open Tasks: 2 of 2. WaitsOn:[{Name:Ada Email:ada@example.com}] Command:bfc run bfc-1234 --background}, ok true, want ok false
          phase_test.go:228: closed: phase {Name:ready Message:Nothing works on the plan; open Tasks: 2 of 2. WaitsOn:[{Name:Ada Email:ada@example.com}] Command:bfc run bfc-1234 --background}, ok true, want ok false
          phase_test.go:228: draft: phase {Name:ready Message:Nothing works on the plan; open Tasks: 2 of 2. WaitsOn:[{Name:Ada Email:ada@example.com}] Command:bfc run bfc-1234 --background}, ok true, want ok false
          phase_test.go:228: in-review: phase {Name:ready Message:Nothing works on the plan; open Tasks: 2 of 2. WaitsOn:[{Name:Ada Email:ada@example.com}] Command:bfc run bfc-1234 --background}, ok true, want ok false
      --- FAIL: TestPhaseOf (0.00s)
          --- FAIL: TestPhaseOf/died,_and_the_next_runner_works_elsewhere (0.00s)
              phase_test.go:191: phase = {Name:working Message:In progress: T-1 by Ben with claude-code. WaitsOn:[] Command:} (ok true), want stopped
          --- FAIL: TestPhaseOf/an_old_idle_message_is_left_out (0.00s)
              phase_test.go:205: message = "Nothing works on the plan; open Tasks: 1 of 2. T-1 is completed but not merged.", says "merged"
          --- FAIL: TestPhaseOf/an_old_failure,_every_Task_completed_since (0.00s)
              phase_test.go:191: phase = {Name:stopped Message:T-1 failed WaitsOn:[{Name:Ada Email:ada@example.com}] Command:bfc run bfc-1234 --background} (ok true), want no-pull-request
          --- FAIL: TestPhaseOf/an_old_failure,_the_Task_completed_since (0.00s)
              phase_test.go:191: phase = {Name:stopped Message:T-1 failed WaitsOn:[{Name:Ada Email:ada@example.com}] Command:bfc run bfc-1234 --background} (ok true), want ready
          --- FAIL: TestPhaseOf/an_old_failure,_a_Task_Paused_since (0.00s)
              phase_test.go:201: message = "T-9 failed", want "T-1 is Paused" in it
              phase_test.go:205: message = "T-9 failed", says "T-9"
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/core	0.498s
      FAIL
---

Added core.PhaseOf, the one rule for the Plan phase, and core.TaskSince.

## Changed
- internal/core/phase.go: `PhaseOf(PhaseInput)` tries the rows of the table in order; `RunnerView.Works` tells a run that goes on from one a dead runner left (its state is older than the lock of the runner after it); `TaskSince` has the time of the valid Event behind each Task state.
- CONTEXT.md: Plan phase.

## Acceptance criteria
- AC-1 partly: only approved and in-progress plans have a phase (TestPhaseOfOnlyWherePlansHaveWork). The command is T-2.
- AC-3, AC-4, AC-5, AC-6 partly: the rule, by TestPhaseOf. Reading the clone is T-2.

## Tests
go test ./internal/core five times: passed. With four guards broken, all three new tests fail on their assertions (the first --rejects reading was a build error and proves nothing; the second is the real one).

## Left
none

## Questions
none
