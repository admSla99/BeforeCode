---
author:
  name: Adam Slaninka
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-27T20:33:53Z
agent: claude-code
task: T-2
done: true
checks:
  - command: go test -count=1 -timeout 170s -v -run TestTasksStartByRoom ./cmd/bfc
    result: passed
    rejects: false
    output: |-
      === RUN   TestTasksStartByRoom
      === PAUSE TestTasksStartByRoom
      === CONT  TestTasksStartByRoom
      === RUN   TestTasksStartByRoom/1
      === PAUSE TestTasksStartByRoom/1
      === RUN   TestTasksStartByRoom/3
      === PAUSE TestTasksStartByRoom/3
      === RUN   TestTasksStartByRoom/5
      === PAUSE TestTasksStartByRoom/5
      === CONT  TestTasksStartByRoom/1
      === CONT  TestTasksStartByRoom/5
      === CONT  TestTasksStartByRoom/3
      --- PASS: TestTasksStartByRoom (0.00s)
          --- PASS: TestTasksStartByRoom/1 (14.85s)
          --- PASS: TestTasksStartByRoom/5 (3.93s)
          --- PASS: TestTasksStartByRoom/3 (6.57s)
      PASS
      ok  	github.com/admSla99/BeforeCode/cmd/bfc	25.529s
  - command: go test -count=1 -run 'TestAReadingStartsNoMoreThanItHasRoomFor|TestQuestionsStartBeforeTasks|TestTheLastRoomGoesToOne|TestATaskWaitsForRoom|TestWordsWaitForRoom|TestAQueuedTaskIsGivenBack|TestAQuestionWaitsForRoom|TestOneCrewmateAlwaysStarts|TestDoctorSaysThatRunParallel|TestCrew' ./cmd/bfc
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t28.722s"
  - command: go test -count=1 -timeout 100s -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/ta.json -run 'TestAReadingStartsNoMoreThanItHasRoomFor|TestQuestionsStartBeforeTasks|TestTheLastRoomGoesToOne|TestATaskWaitsForRoom|TestWordsWaitForRoom|TestAQueuedTaskIsGivenBack|TestAQuestionWaitsForRoom' ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      created by testing.(*T).Run in goroutine 1
      	/usr/local/go/src/testing/testing.go:2260 +0x3b8

      goroutine 15 [sleep]:
      time.Sleep(0x2faf080)
      	/usr/local/go/src/runtime/time.go:368 +0x150
      github.com/admSla99/BeforeCode/cmd/bfc.questionRepo.becomes({_, {_, _}, {_, _}, {_, _}, {_, _}}, {_, ...}, ...)
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/crewquestion_test.go:111 +0xbc
      github.com/admSla99/BeforeCode/cmd/bfc.TestAQuestionWaitsForRoom.func2()
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/crewroom_test.go:353 +0x1c4
      github.com/admSla99/BeforeCode/cmd/bfc.TestAQuestionWaitsForRoom(0x3494436dfd48)
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/crewroom_test.go:356 +0x190
      testing.tRunner(0x3494436dfd48, 0x1a85670)
      	/usr/local/go/src/testing/testing.go:2195 +0xc4
      created by testing.(*T).Run in goroutine 1
      	/usr/local/go/src/testing/testing.go:2260 +0x3b8

      goroutine 148 [select]:
      github.com/admSla99/BeforeCode/cmd/bfc.(*implementWork).waitForRoom(0x349443642a08, {0x3494435d4b04, 0x9}, {0x3494439d03e0, 0x1a})
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/crewroom.go:297 +0x1e8
      github.com/admSla99/BeforeCode/cmd/bfc.workQuestion({0x1a806c0, 0x1be4e60}, 0x3494435f8308, {0x3494435d4b04, 0x9})
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/crewwork.go:103 +0x624
      github.com/admSla99/BeforeCode/cmd/bfc.TestAQuestionWaitsForRoom.func2.1()
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/crewroom_test.go:352 +0x38
      created by github.com/admSla99/BeforeCode/cmd/bfc.TestAQuestionWaitsForRoom.func2 in goroutine 15
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/crewroom_test.go:352 +0x170

      goroutine 147 [select]:
      github.com/admSla99/BeforeCode/cmd/bfc.(*runLock).beat(0x34944397bb30, {0x1a80880, 0x349443a2a230}, 0xa15b4?, 0x1a87150)
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/runstate.go:163 +0x104
      created by github.com/admSla99/BeforeCode/cmd/bfc.(*runLock).keepAlive in goroutine 15
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/runstate.go:184 +0xd0

      goroutine 167 [select]:
      github.com/admSla99/BeforeCode/cmd/bfc.(*runLock).beat(0x349443666cf0, {0x1a80880, 0x349443a2a6e0}, 0xa15b4?, 0x3494435de0e0)
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/runstate.go:163 +0x104
      created by github.com/admSla99/BeforeCode/cmd/bfc.(*runLock).keepAlive in goroutine 148
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/runstate.go:184 +0xd0
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	100.185s
      FAIL
  - command: go test -count=1 ./internal/core ./internal/config ./internal/doctor ./internal/docscheck
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/core	0.135s
      ok  	github.com/admSla99/BeforeCode/internal/config	0.065s
      ok  	github.com/admSla99/BeforeCode/internal/doctor	3.185s
      ok  	github.com/admSla99/BeforeCode/internal/docscheck	0.043s
  - command: go test -count=1 -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/tc.json -run 'TestPhaseOf|AQueuedCrewmate' ./internal/core ./internal/tui
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestPhaseOf (0.00s)
          --- FAIL: TestPhaseOf/working:_one_works,_another_waits_for_room (0.00s)
              phase_test.go:260: message = "In progress: T-1. T-2 waits for room on this computer.", want "In progress: T-1 by Ben with claude-code. T-2 waits for room" in it
          --- FAIL: TestPhaseOf/queued:_a_crewmate_that_goes_on_waits_for_room (0.00s)
              phase_test.go:250: phase = {Name:working Message:In progress: T-1. T-1 waits for room on this computer. WaitsOn:[] Command:} (ok true), want queued
          --- FAIL: TestPhaseOf/working:_someone_else (0.00s)
              phase_test.go:260: message = "In progress: T-1.", want "Ben" in it
          --- FAIL: TestPhaseOf/working:_the_runner (0.00s)
              phase_test.go:260: message = "In progress: T-1.", want "Ben" in it
              phase_test.go:260: message = "In progress: T-1.", want "claude-code" in it
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/core	0.037s
      --- FAIL: TestAQueuedCrewmateSaysWhatItWaitsFor (0.00s)
          runview_test.go:202: last output "Waiting for output…", state "queued"
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/tui	0.050s
      FAIL
  - command: go test -count=1 ./internal/tui
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/tui\t23.793s"
  - command: go test -count=1 -timeout 100s -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/tb.json -run 'TestOneCrewmateAlwaysStarts|TestTasksStartByRoom/5' ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestOneCrewmateAlwaysStarts (0.00s)
          crewroom_test.go:80: no reading: the only one did not start
          crewroom_test.go:80: no room: the only one did not start
          crewroom_test.go:80: a reading that failed: the only one did not start
      --- FAIL: TestTasksStartByRoom (0.00s)
          --- FAIL: TestTasksStartByRoom/5 (70.14s)
              runparallel_test.go:234: runner after timeout: bfc-34dv: context deadline exceeded
                  context deadline exceeded
              runparallel_test.go:236: runner did not fill available session slots
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	70.373s
      FAIL
  - command: go test -count=1 -timeout 60s -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/ta.json -run 'TestAReadingStartsNoMoreThanItHasRoomFor|TestQuestionsStartBeforeTasks|TestTheLastRoomGoesToOne|TestATaskWaitsForRoom|TestWordsWaitForRoom|TestAQueuedTaskIsGivenBack' ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      created by github.com/admSla99/BeforeCode/cmd/bfc.(*crewRun).start in goroutine 14
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/crewsteer_test.go:60 +0x10c

      goroutine 716 [select]:
      github.com/admSla99/BeforeCode/cmd/bfc.(*implementWork).watchRoom(0x3a701585b408, {0x1a80880, 0x3a701565a6e0}, {0x3a70155be000, 0x1a}, 0x3a701576c230)
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/crewroom.go:317 +0xfc
      created by github.com/admSla99/BeforeCode/cmd/bfc.(*implementWork).run in goroutine 621
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/implementwork.go:149 +0x3f0

      goroutine 715 [select]:
      github.com/admSla99/BeforeCode/cmd/bfc.runPlan.func1()
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/run.go:290 +0xc4
      created by github.com/admSla99/BeforeCode/cmd/bfc.runPlan in goroutine 621
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/run.go:286 +0x3b8

      goroutine 618 [select]:
      github.com/admSla99/BeforeCode/cmd/bfc.(*runLock).beat(0x3a7015741d70, {0x1a80880, 0x3a701565a910}, 0xa15b4?, 0x1a87150)
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/runstate.go:163 +0x104
      created by github.com/admSla99/BeforeCode/cmd/bfc.(*runLock).keepAlive in goroutine 14
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/runstate.go:184 +0xd0

      goroutine 621 [select]:
      github.com/admSla99/BeforeCode/cmd/bfc.(*implementWork).run(0x3a701585b408)
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/implementwork.go:367 +0x2568
      github.com/admSla99/BeforeCode/cmd/bfc.runPlan({0x1a80880, 0x3a701565acd0}, 0x3a7015722008, {0x3a701558a8c0, 0xd5}, {0x3a70157511a0, 0x8}, {0x1a79888, 0x1be4e60})
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/run.go:306 +0x4ac
      github.com/admSla99/BeforeCode/cmd/bfc.runRunner({0x1a80880, 0x3a701565a960}, 0x3a7015722008, {0x3a701558a8c0, 0xd5}, {0x3a70157511a0, 0x8}, {0x1a79888, 0x1be4e60})
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/run.go:205 +0x4e0
      github.com/admSla99/BeforeCode/cmd/bfc.goRunner.func1()
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/run_test.go:38 +0x3c
      created by github.com/admSla99/BeforeCode/cmd/bfc.goRunner in goroutine 14
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/run_test.go:38 +0x138

      goroutine 625 [select]:
      github.com/admSla99/BeforeCode/cmd/bfc.(*runLock).beat(0x3a70157f2ea0, {0x1a80880, 0x3a701565ad20}, 0xa15b4?, 0x3a701584fe40)
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/runstate.go:163 +0x104
      created by github.com/admSla99/BeforeCode/cmd/bfc.(*runLock).keepAlive in goroutine 621
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/runstate.go:184 +0xd0
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	60.053s
      FAIL
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: go test -count=1 -timeout 60s -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/td.json -run 'TestAReadingStartsNoMoreThanItHasRoomFor|TestTheLastRoomGoesToOne' ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestAReadingStartsNoMoreThanItHasRoomFor (0.00s)
          crewroom_test.go:56: a reading that began before the starts settled 3 more
          crewroom_test.go:60: a reading that shows the three, with room for two more, started 0
          crewroom_test.go:67: at work [{bfc-aaaa/T-1 2026-12-27 20:33:43.234285331 +0000 UTC m=+0.130590350 runner} {bfc-aaaa/T-2 2026-12-27 20:33:43.234285331 +0000 UTC m=+0.130590350 runner} {bfc-aaaa/T-3 2026-12-27 20:33:43.234285331 +0000 UTC m=+0.130590350 runner} {bfc-aaaa/T-4 2026-12-27 20:33:54.234285331 +0000 UTC m=+11.130590350 runner} {bfc-aaaa/T-5 2026-12-27 20:33:54.234285331 +0000 UTC m=+11.130590350 runner} {bfc-aaaa/T-6 2026-12-27 20:33:54.234285331 +0000 UTC m=+11.130590350 runner}], in the line [{bfc-aaaa/T-7 2026-12-27 20:33:43.234285331 +0000 UTC m=+0.130590350 runner} {bfc-aaaa/T-8 2026-12-27 20:33:43.234285331 +0000 UTC m=+0.130590350 runner} {bfc-aaaa/T-9 2026-12-27 20:33:43.234285331 +0000 UTC m=+0.130590350 runner} {bfc-aaaa/T-10 2026-12-27 20:33:43.234285331 +0000 UTC m=+0.130590350 runner}]
      --- FAIL: TestTheLastRoomGoesToOne (0.03s)
          crewroom_test.go:179: 8 started in the last room
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	0.178s
      FAIL
  - command: go test -count=1 -run 'TestAReadingStartsNoMoreThanItHasRoomFor|TestTheLastRoomGoesToOne' ./cmd/bfc
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t0.105s"
---

Tasks and questions start when the computer has room, one after another in one line of the clone.

## Changed
cmd/bfc/crewroom.go: room.json with those at work, the line and the last reading, changed under a lock. The runner claims a Task only once it has room; a question waits in its own process. State queued with its reason in bfc crew status (field queued in --json), bfc work, bfc run status and the TUI. run.parallel is read but does nothing; bfc doctor says to remove it; bfc init does not write it. ADR 0061.

## Acceptance criteria
AC-3: TestTasksStartByRoom, TestDoctorSaysThatRunParallelDoesNothing. AC-4: TestAReadingStartsNoMoreThanItHasRoomFor, TestTheLastRoomGoesToOne. AC-5: TestOneCrewmateAlwaysStarts, TestTheLastRoomGoesToOne. AC-6: TestQuestionsStartBeforeTasks. AC-7: TestATaskWaitsForRoom, TestAQuestionWaitsForRoom.

## Tests
512 related tests of cmd/bfc, and internal/core, config, doctor, tui, docscheck. Each new or changed test also against code it should reject. TestRunParallelLimit and TestRunParallelConfig checked the limit that AC-3 ends; TestTasksStartByRoom replaces them.

## Left
AGENTS.md, design.md, guide.md, CONTEXT.md and the notes in older ADRs still name run.parallel: T-4 does them.

## Questions
none
