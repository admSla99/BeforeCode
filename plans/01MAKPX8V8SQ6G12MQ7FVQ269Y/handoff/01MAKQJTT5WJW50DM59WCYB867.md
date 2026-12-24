---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-24T09:54:42Z
agent: claude-code
task: T-1
done: true
checks:
  - command: go test -count=1 ./internal/core
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/core\t0.961s"
  - command: go test -count=1 ./cmd/bfc -run 'Firstmate|Wake'
    result: failed
    rejects: false
    output: |-
      # github.com/admSla99/BeforeCode/cmd/bfc [github.com/admSla99/BeforeCode/cmd/bfc.test]
      cmd\bfc\firstmatewake_test.go:42:6: started redeclared in this block
      	cmd\bfc\config_test.go:41:6: other declaration of started
      cmd\bfc\firstmatewake_test.go:55:96: invalid operation: started(t, turns) != before (map can only be compared to nil)
      cmd\bfc\firstmatewake_test.go:63:125: invalid operation: before + 1 (mismatched types map[string][]string and untyped int)
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc [build failed]
      FAIL
  - command: go test -count=1 ./cmd/bfc -run 'Firstmate|Wake'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t82.924s"
  - command: go test -count=1 ./internal/core -run TestAnswerTakenUp
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestAnswerTakenUp (0.00s)
          --- FAIL: TestAnswerTakenUp/a_draft_whose_round_has_an_open_Question (0.00s)
              takenup_test.go:69: AnswerTakenUp = false, want true
          --- FAIL: TestAnswerTakenUp/a_completed_Task,_answered_between_its_Handoffs (0.00s)
              takenup_test.go:69: AnswerTakenUp = false, want true
          --- FAIL: TestAnswerTakenUp/a_completed_Task,_answered_before_it (0.00s)
              takenup_test.go:69: AnswerTakenUp = false, want true
          --- FAIL: TestAnswerTakenUp/a_claimed_Task (0.00s)
              takenup_test.go:69: AnswerTakenUp = false, want true
          --- FAIL: TestAnswerTakenUp/only_an_older_Handoff_of_a_Paused_Task (0.00s)
              takenup_test.go:69: AnswerTakenUp = false, want true
          --- FAIL: TestAnswerTakenUp/a_Blocked_Task_that_another_Question_still_blocks (0.00s)
              takenup_test.go:69: AnswerTakenUp = false, want true
          --- FAIL: TestAnswerTakenUp/a_Blocked_Task_that_is_taken_up (0.00s)
              takenup_test.go:69: AnswerTakenUp = false, want true
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/core	0.605s
      FAIL
  - command: go test -count=1 ./cmd/bfc -run TestWake
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestWakeWaitsForTheWholeGrillRound (0.00s)
          --- FAIL: TestWakeWaitsForTheWholeGrillRound/skip_false (14.38s)
              firstmatewake_test.go:179: the round has an open Question: the First mate woke: {"kind":"text","text":"hi","session":"af62e7a3-81bf-4feb-8823-550215fc2f29"}
                  {"kind":"reply","text":"hi"}
          --- FAIL: TestWakeWaitsForTheWholeGrillRound/skip_true (14.47s)
              firstmatewake_test.go:179: the round has an open Question: the First mate woke: {"kind":"text","text":"hi","session":"af62e7a3-81bf-4feb-8823-550215fc2f29"}
                  {"kind":"reply","text":"hi"}
      --- FAIL: TestWakeLeavesTheAnswerOfABlockedTaskToTheRunner (19.66s)
          firstmatewake_test.go:117: before the Claim: the First mate woke: {"kind":"text","text":"hi","session":"af62e7a3-81bf-4feb-8823-550215fc2f29"}
              {"kind":"reply","text":"hi"}
      --- FAIL: TestWakeReadsTheLateAnswerToADeparture (0.00s)
          --- FAIL: TestWakeReadsTheLateAnswerToADeparture/late_false (19.47s)
              firstmatewake_test.go:158: answered before the Handoff: the First mate woke: {"kind":"text","text":"hi","session":"af62e7a3-81bf-4feb-8823-550215fc2f29"}
                  {"kind":"reply","text":"hi"}
      --- FAIL: TestWakeIgnoresAFinishedRoundOutsideADraft (20.78s)
          firstmatewake_test.go:212: the session that holds the Task has the answer: the First mate woke: {"kind":"text","text":"hi","session":"af62e7a3-81bf-4feb-8823-550215fc2f29"}
              {"kind":"reply","text":"hi"}
      --- FAIL: TestWakeGoesOnWithABlockedTaskWithoutARunner (20.86s)
          firstmatewake_test.go:133: another open Question blocks the Task: the First mate woke: {"kind":"text","text":"hi","session":"af62e7a3-81bf-4feb-8823-550215fc2f29"}
              {"kind":"reply","text":"hi"}
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	24.555s
      FAIL
  - command: go test -count=1 ./cmd/bfc -run TestWakeGoesOnWithAnAnswerNobodyWaitsFor
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestWakeGoesOnWithAnAnswerNobodyWaitsFor (18.99s)
          firstmatewake_test.go:237: the First mate asked: the First mate did not wake: {"woke":false}
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	19.343s
      FAIL
  - command: go test -count=3 ./cmd/bfc -run TestWake
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t70.879s"
  - command: go test -count=1 ./internal/docscheck
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/docscheck\t0.620s"
---

The First mate wakes for an answer only when no runner, Task or open Grill round goes on with it.

## Changed
core.AnswerTakenUp (internal/core/blocked.go) holds the rule on Tasks, Handoffs and Grill rounds. cmd/bfc/firstmatesnapshot.go applies it to answers that are new since the last turn; a finished round wakes only on a draft. The snapshot file keeps its format. ADR 0055, a line in ADR 0044, CONTEXT.md (Wake), docs/design.md, docs/guide.md, docs/README.md. Commit 688a41d.

## Acceptance criteria
- AC-1: covered, TestWakeLeavesTheAnswerOfABlockedTaskToTheRunner.
- AC-2: covered, TestWakeGoesOnWithABlockedTaskWithoutARunner.
- AC-3: covered, TestWakeReadsTheLateAnswerToADeparture.
- AC-4: covered, TestWakeWaitsForTheWholeGrillRound, TestWakeIgnoresAFinishedRoundOutsideADraft.
- AC-5: covered, TestWakeGoesOnWithAnAnswerNobodyWaitsFor and the existing TestFirstmateWakeAndDelta.
- AC-6: covered by the two tests of AC-4.
All rules also in the table of TestAnswerTakenUp.

## Tests
go test of internal/core, internal/docscheck and cmd/bfc -run 'Firstmate|Wake' pass; the new tests failed against the old behaviour and passed 3 times in a row.

## Left
none

## Questions
none
