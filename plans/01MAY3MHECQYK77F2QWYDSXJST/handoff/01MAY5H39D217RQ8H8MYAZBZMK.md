---
author:
  name: Adam Slaninka
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-28T11:10:49Z
agent: claude-code
task: T-1
done: true
checks:
  - command: /home/ubuntu/.cache/bfc-qyk7-tmp/run.sh
    result: passed
    rejects: true
    output: |2-
          crewauto_test.go:606: the Inbox has the limit <nil>, want ["bfc-1vv9/T-1"] waiting
          crewauto_test.go:606: a try is noted: open /home/ubuntu/.cache/bfc-qyk7-tmp/TestATryThatWaitsForRoomIsInterrupted1537638380/003/repo/.git/beforecode/run/limit.json: no such file or directory
          crewauto_test.go:608: resumed [], the mark is there: false
      --- FAIL: TestATryThatWaitsForRoomIsInterrupted (0.45s)
      === CONT  TestOnlyAnInterruptKeepsTheWorkAtTheLimit/any_other_end
          crewauto_test.go:575: it ended the try of another process: <nil>, {Since:2026-12-28 09:59:08.382444031 +0000 UTC Reset:2026-12-28 10:00:08.382444031 +0000 UTC Last:2026-12-28 09:59:08.382444031 +0000 UTC Waiting:[{ID:bfc-bbbb/T-1 At:2026-12-28 09:59:08.382444031 +0000 UTC}] Trying:<nil>}
      === CONT  TestOnlyAnInterruptKeepsTheWorkAtTheLimit/bfc_crew_stop
          crewauto_test.go:575: it ended the try of another process: <nil>, {Since:2026-12-28 09:59:08.384806207 +0000 UTC Reset:2026-12-28 10:00:08.384806207 +0000 UTC Last:2026-12-28 09:59:08.384806207 +0000 UTC Waiting:[{ID:bfc-bbbb/T-1 At:2026-12-28 09:59:08.384806207 +0000 UTC}] Trying:<nil>}
      === CONT  TestOnlyAnInterruptKeepsTheWorkAtTheLimit/bfc_run_stop
          crewauto_test.go:575: it ended the try of another process: <nil>, {Since:2026-12-28 09:59:08.387280464 +0000 UTC Reset:2026-12-28 10:00:08.387280464 +0000 UTC Last:2026-12-28 09:59:08.387280464 +0000 UTC Waiting:[{ID:bfc-bbbb/T-1 At:2026-12-28 09:59:08.387280464 +0000 UTC}] Trying:<nil>}
      === CONT  TestOnlyAnInterruptKeepsTheWorkAtTheLimit/a_lost_lock
          crewauto_test.go:575: it ended the try of another process: <nil>, {Since:2026-12-28 09:59:08.389537559 +0000 UTC Reset:2026-12-28 10:00:08.389537559 +0000 UTC Last:2026-12-28 09:59:08.389537559 +0000 UTC Waiting:[{ID:bfc-bbbb/T-1 At:2026-12-28 09:59:08.389537559 +0000 UTC}] Trying:<nil>}
          crewauto_test.go:585: the mark = {Since:2026-12-28 09:59:08.389537559 +0000 UTC Reset:2026-12-28 10:00:08.389537559 +0000 UTC Last:2026-12-28 09:59:08.389537559 +0000 UTC Waiting:[{ID:bfc-bbbb/T-1 At:2026-12-28 09:59:08.389537559 +0000 UTC}] Trying:<nil>}
      --- FAIL: TestOnlyAnInterruptKeepsTheWorkAtTheLimit (0.00s)
          --- FAIL: TestOnlyAnInterruptKeepsTheWorkAtTheLimit/an_interrupt (0.00s)
          --- FAIL: TestOnlyAnInterruptKeepsTheWorkAtTheLimit/any_other_end (0.00s)
          --- FAIL: TestOnlyAnInterruptKeepsTheWorkAtTheLimit/bfc_crew_stop (0.00s)
          --- FAIL: TestOnlyAnInterruptKeepsTheWorkAtTheLimit/bfc_run_stop (0.00s)
          --- FAIL: TestOnlyAnInterruptKeepsTheWorkAtTheLimit/a_lost_lock (0.00s)
      === CONT  TestAStepIsInterruptedDuringItsTry/change-review
          crewauto_test.go:742: bfc crew status has the limit <nil>, want ["bfc-ktd5/change-review"] waiting
          crewauto_test.go:742: the Inbox has the limit <nil>, want ["bfc-ktd5/change-review"] waiting
          crewauto_test.go:748: resumed [], the mark is there: false
      === CONT  TestAStopEndsTheTry/the_plan
      === CONT  TestAStepIsInterruptedDuringItsTry/pull-request
          crewauto_test.go:742: bfc crew status has the limit <nil>, want ["bfc-zwfe/pull-request"] waiting
          crewauto_test.go:742: the Inbox has the limit <nil>, want ["bfc-zwfe/pull-request"] waiting
          crewauto_test.go:748: resumed [], the mark is there: false
      --- FAIL: TestAStepIsInterruptedDuringItsTry (0.00s)
          --- FAIL: TestAStepIsInterruptedDuringItsTry/change-review (7.06s)
          --- FAIL: TestAStepIsInterruptedDuringItsTry/pull-request (6.91s)
      === CONT  TestAStopEndsTheTry/the_crewmate
      === CONT  TestAStopEndsTheTry/the_Task
      --- PASS: TestAStopEndsTheTry (0.00s)
          --- PASS: TestAStopEndsTheTry/the_plan (0.49s)
          --- PASS: TestAStopEndsTheTry/the_crewmate (0.50s)
          --- PASS: TestAStopEndsTheTry/the_Task (0.56s)
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	207.067s
      FAIL
  - command: /home/ubuntu/.cache/bfc-qyk7-tmp/run.sh
    result: passed
    rejects: true
    output: |-
      === RUN   TestAStopEndsTheTry/the_Task
      === PAUSE TestAStopEndsTheTry/the_Task
      === RUN   TestAStopEndsTheTry/the_crewmate
      === PAUSE TestAStopEndsTheTry/the_crewmate
      === CONT  TestAnInterruptAfterTheAnswerLeavesNoLimit
      --- PASS: TestAnInterruptAfterTheAnswerLeavesNoLimit (0.38s)
      === CONT  TestATaskIsInterruptedDuringItsTry
      --- PASS: TestATaskIsInterruptedDuringItsTry (1.26s)
      === CONT  TestATryThatWaitsForRoomIsInterrupted
      --- PASS: TestATryThatWaitsForRoomIsInterrupted (0.48s)
      === CONT  TestOnlyAnInterruptKeepsTheWorkAtTheLimit/any_other_end
      === CONT  TestOnlyAnInterruptKeepsTheWorkAtTheLimit/bfc_crew_stop
          crewauto_test.go:585: the mark = {Since:2026-12-28 09:59:50.232324968 +0000 UTC Reset:2026-12-28 10:00:50.232324968 +0000 UTC Last:2026-12-28 09:59:50.232324968 +0000 UTC Waiting:[{ID:bfc-aaaa/T-1 At:2026-12-28 09:59:50.232324968 +0000 UTC} {ID:bfc-bbbb/T-1 At:2026-12-28 09:59:50.232324968 +0000 UTC}] Trying:<nil>}
      === CONT  TestOnlyAnInterruptKeepsTheWorkAtTheLimit/bfc_run_stop
          crewauto_test.go:585: the mark = {Since:2026-12-28 09:59:50.234347502 +0000 UTC Reset:2026-12-28 10:00:50.234347502 +0000 UTC Last:2026-12-28 09:59:50.234347502 +0000 UTC Waiting:[{ID:bfc-aaaa/T-1 At:2026-12-28 09:59:50.234347502 +0000 UTC} {ID:bfc-bbbb/T-1 At:2026-12-28 09:59:50.234347502 +0000 UTC}] Trying:<nil>}
      === CONT  TestOnlyAnInterruptKeepsTheWorkAtTheLimit/a_lost_lock
      --- FAIL: TestOnlyAnInterruptKeepsTheWorkAtTheLimit (0.00s)
          --- PASS: TestOnlyAnInterruptKeepsTheWorkAtTheLimit/an_interrupt (0.00s)
          --- PASS: TestOnlyAnInterruptKeepsTheWorkAtTheLimit/any_other_end (0.00s)
          --- FAIL: TestOnlyAnInterruptKeepsTheWorkAtTheLimit/bfc_crew_stop (0.00s)
          --- FAIL: TestOnlyAnInterruptKeepsTheWorkAtTheLimit/bfc_run_stop (0.00s)
          --- PASS: TestOnlyAnInterruptKeepsTheWorkAtTheLimit/a_lost_lock (0.00s)
      === CONT  TestAStepIsInterruptedDuringItsTry/change-review
      === CONT  TestAStopEndsTheTry/the_plan
          crewauto_test.go:704: the mark after the stop = {Since:2026-12-28 09:59:57.349425706 +0000 UTC Reset:2026-12-28 10:00:57.349425706 +0000 UTC Last:2026-12-28 09:59:57.349425706 +0000 UTC Waiting:[{ID:bfc-ne9y/T-1 At:2026-12-28 09:59:57.349425706 +0000 UTC} {ID:bfc-aaaa/T-1 At:2026-12-28 09:59:57.349425706 +0000 UTC}] Trying:<nil>}
      === CONT  TestAStepIsInterruptedDuringItsTry/pull-request
      --- PASS: TestAStepIsInterruptedDuringItsTry (0.00s)
          --- PASS: TestAStepIsInterruptedDuringItsTry/change-review (7.01s)
          --- PASS: TestAStepIsInterruptedDuringItsTry/pull-request (6.87s)
      === CONT  TestAStopEndsTheTry/the_crewmate
          crewauto_test.go:704: the mark after the stop = {Since:2026-12-28 10:00:04.710030983 +0000 UTC Reset:2026-12-28 10:01:04.710030983 +0000 UTC Last:2026-12-28 10:00:04.710030983 +0000 UTC Waiting:[{ID:bfc-ne9y/T-1 At:2026-12-28 10:00:04.710030983 +0000 UTC} {ID:bfc-aaaa/T-1 At:2026-12-28 10:00:04.710030983 +0000 UTC}] Trying:<nil>}
      === CONT  TestAStopEndsTheTry/the_Task
          crewauto_test.go:704: the mark after the stop = {Since:2026-12-28 10:00:05.366611137 +0000 UTC Reset:2026-12-28 10:01:05.366611137 +0000 UTC Last:2026-12-28 10:00:05.366611137 +0000 UTC Waiting:[{ID:bfc-ne9y/T-1 At:2026-12-28 10:00:05.366611137 +0000 UTC} {ID:bfc-aaaa/T-1 At:2026-12-28 10:00:05.366611137 +0000 UTC}] Trying:<nil>}
      --- FAIL: TestAStopEndsTheTry (0.00s)
          --- FAIL: TestAStopEndsTheTry/the_plan (0.49s)
          --- FAIL: TestAStopEndsTheTry/the_crewmate (0.66s)
          --- FAIL: TestAStopEndsTheTry/the_Task (0.61s)
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	26.806s
      FAIL
  - command: /home/ubuntu/.cache/bfc-qyk7-tmp/run.sh
    result: passed
    rejects: true
    output: |-
      === PAUSE TestAStepIsInterruptedDuringItsTry/pull-request
      === CONT  TestAStopEndsTheTry
      === RUN   TestAStopEndsTheTry/the_plan
      === PAUSE TestAStopEndsTheTry/the_plan
      === RUN   TestAStopEndsTheTry/the_Task
      === PAUSE TestAStopEndsTheTry/the_Task
      === RUN   TestAStopEndsTheTry/the_crewmate
      === PAUSE TestAStopEndsTheTry/the_crewmate
      === CONT  TestAnInterruptAfterTheAnswerLeavesNoLimit
          crewauto_test.go:660: the first answer did not get there
      --- FAIL: TestAnInterruptAfterTheAnswerLeavesNoLimit (180.24s)
      === CONT  TestATaskIsInterruptedDuringItsTry
      --- PASS: TestATaskIsInterruptedDuringItsTry (1.38s)
      === CONT  TestATryThatWaitsForRoomIsInterrupted
      --- PASS: TestATryThatWaitsForRoomIsInterrupted (0.47s)
      === CONT  TestOnlyAnInterruptKeepsTheWorkAtTheLimit/any_other_end
      === CONT  TestOnlyAnInterruptKeepsTheWorkAtTheLimit/bfc_crew_stop
      === CONT  TestOnlyAnInterruptKeepsTheWorkAtTheLimit/bfc_run_stop
      === CONT  TestOnlyAnInterruptKeepsTheWorkAtTheLimit/a_lost_lock
      --- PASS: TestOnlyAnInterruptKeepsTheWorkAtTheLimit (0.00s)
          --- PASS: TestOnlyAnInterruptKeepsTheWorkAtTheLimit/an_interrupt (0.00s)
          --- PASS: TestOnlyAnInterruptKeepsTheWorkAtTheLimit/any_other_end (0.00s)
          --- PASS: TestOnlyAnInterruptKeepsTheWorkAtTheLimit/bfc_crew_stop (0.00s)
          --- PASS: TestOnlyAnInterruptKeepsTheWorkAtTheLimit/bfc_run_stop (0.00s)
          --- PASS: TestOnlyAnInterruptKeepsTheWorkAtTheLimit/a_lost_lock (0.00s)
      === CONT  TestAStepIsInterruptedDuringItsTry/change-review
      === CONT  TestAStopEndsTheTry/the_plan
      === CONT  TestAStepIsInterruptedDuringItsTry/pull-request
      --- PASS: TestAStepIsInterruptedDuringItsTry (0.00s)
          --- PASS: TestAStepIsInterruptedDuringItsTry/change-review (7.11s)
          --- PASS: TestAStepIsInterruptedDuringItsTry/pull-request (6.92s)
      === CONT  TestAStopEndsTheTry/the_crewmate
      === CONT  TestAStopEndsTheTry/the_Task
      --- PASS: TestAStopEndsTheTry (0.00s)
          --- PASS: TestAStopEndsTheTry/the_plan (0.49s)
          --- PASS: TestAStopEndsTheTry/the_crewmate (0.48s)
          --- PASS: TestAStopEndsTheTry/the_Task (0.55s)
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	206.916s
      FAIL
  - command: go test -count=1 ./cmd/bfc -run 'TestAFailedSessionEndsTheTry$'
    result: failed
    rejects: true
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t8.368s"
  - command: go test -count=1 ./cmd/bfc -run 'TestAFailedSessionEndsTheTry$'
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestAFailedSessionEndsTheTry (8.34s)
          crewauto_test.go:839: the mark after the failed session = {Since:2026-12-28 10:05:16.766343949 +0000 UTC Reset:2026-12-28 10:06:16.766343949 +0000 UTC Last:2026-12-28 10:05:16.766343949 +0000 UTC Waiting:[{ID:bfc-6ztf/T-1 At:2026-12-28 10:05:16.766343949 +0000 UTC} {ID:bfc-aaaa/T-1 At:2026-12-28 10:05:16.766343949 +0000 UTC}] Trying:<nil>}
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	8.403s
      FAIL
  - command: /home/ubuntu/.cache/bfc-qyk7-tmp/run.sh
    result: passed
    rejects: false
    output: |-
      === PAUSE TestAStepIsInterruptedDuringItsTry/change-review
      === RUN   TestAStepIsInterruptedDuringItsTry/pull-request
      === PAUSE TestAStepIsInterruptedDuringItsTry/pull-request
      === CONT  TestAStopEndsTheTry
      === RUN   TestAStopEndsTheTry/the_plan
      === PAUSE TestAStopEndsTheTry/the_plan
      === RUN   TestAStopEndsTheTry/the_Task
      === PAUSE TestAStopEndsTheTry/the_Task
      === RUN   TestAStopEndsTheTry/the_crewmate
      === PAUSE TestAStopEndsTheTry/the_crewmate
      === CONT  TestAnInterruptAfterTheAnswerLeavesNoLimit
      --- PASS: TestAnInterruptAfterTheAnswerLeavesNoLimit (0.39s)
      === CONT  TestATaskIsInterruptedDuringItsTry
      --- PASS: TestATaskIsInterruptedDuringItsTry (1.30s)
      === CONT  TestATryThatWaitsForRoomIsInterrupted
      --- PASS: TestATryThatWaitsForRoomIsInterrupted (0.49s)
      === CONT  TestOnlyAnInterruptKeepsTheWorkAtTheLimit/any_other_end
      === CONT  TestOnlyAnInterruptKeepsTheWorkAtTheLimit/bfc_crew_stop
      === CONT  TestOnlyAnInterruptKeepsTheWorkAtTheLimit/bfc_run_stop
      === CONT  TestOnlyAnInterruptKeepsTheWorkAtTheLimit/a_lost_lock
      --- PASS: TestOnlyAnInterruptKeepsTheWorkAtTheLimit (0.00s)
          --- PASS: TestOnlyAnInterruptKeepsTheWorkAtTheLimit/an_interrupt (0.00s)
          --- PASS: TestOnlyAnInterruptKeepsTheWorkAtTheLimit/any_other_end (0.00s)
          --- PASS: TestOnlyAnInterruptKeepsTheWorkAtTheLimit/bfc_crew_stop (0.00s)
          --- PASS: TestOnlyAnInterruptKeepsTheWorkAtTheLimit/bfc_run_stop (0.00s)
          --- PASS: TestOnlyAnInterruptKeepsTheWorkAtTheLimit/a_lost_lock (0.00s)
      === CONT  TestAStepIsInterruptedDuringItsTry/change-review
      === CONT  TestAStopEndsTheTry/the_plan
      === CONT  TestAStepIsInterruptedDuringItsTry/pull-request
      --- PASS: TestAStepIsInterruptedDuringItsTry (0.00s)
          --- PASS: TestAStepIsInterruptedDuringItsTry/change-review (6.96s)
          --- PASS: TestAStepIsInterruptedDuringItsTry/pull-request (7.65s)
      === CONT  TestAStopEndsTheTry/the_crewmate
      === CONT  TestAStopEndsTheTry/the_Task
      --- PASS: TestAStopEndsTheTry (0.00s)
          --- PASS: TestAStopEndsTheTry/the_plan (0.49s)
          --- PASS: TestAStopEndsTheTry/the_crewmate (0.53s)
          --- PASS: TestAStopEndsTheTry/the_Task (0.56s)
      PASS
      ok  	github.com/admSla99/BeforeCode/cmd/bfc	102.620s
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: go test -count=1 -timeout 580s ./cmd/bfc -run '^(TestABrokenPersonalFileStartsNoCrewmate|TestAClosedPlanEndsTheTry|TestAConflictIsResolvedByItsCrewmate|TestAConflictOfACompletedTaskHasNoSession|TestAConflictOfALostSession|TestAConflictThatStaysIsStuck|TestACrewmateStopsAtItsCostLimit|TestACrewmateWaitsAtTheLimit|TestADecisionBecomesOneQuestion|TestAFailedPushEndsTheTry|TestAFailedSessionEndsTheTry|TestAFinishedPlanWakesOnce|TestAFixIsInterruptedBeforeItBegins|TestAHigherLimitLetsWordsStartACrewmateAgain|TestALostSnapshotLosesNoStuckCrewmate|TestAQuestionEditsOnlyInItsWorktree|TestAQuestionGoesOnAfterItsTryDied|TestAQuestionIsAnsweredWithoutAPlan|TestAQuestionIsInterruptedDuringItsTry|TestAQuestionWaitsAtTheLimit|TestAQuestionWaitsForRoom|TestAQuestionWithoutAReportIsStuck|TestAQueuedTaskIsGivenBack|TestAReadingStartsNoMoreThanItHasRoomFor|TestARecordIsNeverHalfWritten|TestARefusedTryWaitsAgain|TestAReportOfASessionThatStillRunsIsToldLater|TestAResolvedConflictWithoutChecks|TestAResumeInTheSameRun|TestAResumeThatFails|TestASessionIsSentBackOnce|TestAStepIsInterruptedDuringItsTry|TestAStepIsInterruptedWhileItWaits|TestAStopAfterWordsDuringAPendingStop|TestAStopAtTheLimit|TestAStopEndsTheTry|TestAStoppedCrewmateIsNotStuck|TestAStuckCrewmateKeepsEverything|TestAStuckCrewmateWithoutAFirstmateIsBlocked|TestAStuckReportThatIsOverWakesNobody|TestAStuckReportWakesOnceAndThenBlocks|TestATaskIsInterruptedDuringItsTry|TestATaskWaitsForRoom|TestATryEndsWithItsProcess|TestATryThatWaitsForRoomIsInterrupted|TestAnAnswerInTheRunThatLeftItStuck|TestAnInterruptAfterTheAnswerLeavesNoLimit|TestAnOldAnswerClosesByItself|TestAnUnreadableAnswerIsAFailedRound|TestAutoResumeStartsAllAfterOneAnswer|TestAutoResumeTakesUpAQuestionThatWaits|TestBlockingFindingsStartAFixSessionAndAnotherRound|TestCrewLogFollowsTheSession|TestCrewLogOfAnUnknownCrewmate|TestCrewLogStartsAtTheTail|TestCrewStatusAfterTheSession|TestCrewStatusListsFinishedPlans|TestCrewStatusListsTheTasksOfTheRunner|TestCrewStatusMarksAQuietCrewmate|TestCrewStatusOfADeadRunner|TestCrewStatusShowsTheLastEntry|TestCrewStatusWithoutCrewmates|TestCrewWritesNothing|TestDoctorNamesAWorktreeWithoutAQuestion|TestFirstmateRunsBfcCrew|TestFirstmateSkillSteersACrewmate|TestGivingAStoppedTaskBack|TestLimitedIsOnlyARefusal|TestLockLostWhenAnotherRunnerTakesIt|TestNoWordsOnceTheMergeBegan|TestNothingShipsFromAQuestion|TestOneCrewmateAlwaysStarts|TestOneTriesAtATime|TestOnlyACrewmateReports|TestOnlyAnInterruptKeepsTheWorkAtTheLimit|TestOnlyTheDeveloperAndTheFirstmateSteer|TestPrimeFirstmateSaysCrewmate|TestPullRequestWaitsForAPassingReview|TestQuestionsStartBeforeTasks|TestReviewCommandReviewsOnceWithNoFix|TestReviewStopsWhenTheCheckoutHoldsThePlanBranch|TestRunBackgroundStartsADetachedRunner|TestRunBlocksThePlanAfterThreeFixRounds|TestRunDoesNotReviewAPassedBranchAgain|TestRunDoesNotRunAClaimItDidNotMake|TestRunFromTheTUIStartsTheRunnerInTheBackground|TestRunHandsThePlanToALiveRunner|TestRunMovesALegacyWorktreeOutOfTheGitDirectory|TestRunRefusesADraftAPlanInReviewAndAnAgent|TestRunReleasesAFailedTaskStopsThePlanAndGoesOn|TestRunResumesAnInterruptedSessionInItsWorktree|TestRunReviewsTheChangeAfterTheLastTask|TestRunStartsANewSessionWhenResumeFails|TestRunStatusListsPlansAndTasks|TestRunStopReleasesTheClaimOfARunnerThatIsGone|TestRunStopReleasesTheRunningTask|TestRunTakesOverAStaleLockAndWorksHandedPlans|TestRunWorksThePlanAndEndsItself|TestSeveralReportsAreOneTurn|TestSkillAsksForTheChangeReviewBeforeThePullRequest|TestSpawnRefuses|TestSteerReachesAWorkingCrewmate|TestSteerRefuses|TestSteerTakesTheWordsBackWithoutARunner|TestSteeringInAWake|TestStopKeepsTheCrewmateUntilWordsStartItAgain|TestTheCostLimitOfAQuestion|TestTheFirstMateHearsWhyTasksWait|TestTheFirstMateResumesOnlyInTheDevelopersWords|TestTheFirstMateSpawnsOnlyInTheDevelopersWords|TestTheFirstmateHelpsOnce|TestTheFirstmateIsToldToHelpOnce|TestTheFirstmateSkillOnAQuestion|TestTheFirstmateSteersWithAnyText|TestTheLastRoomGoesToOne|TestTheLimitCountsEverySessionOfACrewmate|TestTheLimitHoldsAQuestionInTheLine|TestTheLimitWakesNobody|TestTheReportOfAQuestion|TestTheReportsOfAQuestionWakeTheFirstMate|TestTheStepsGoOnByThemselves|TestTheStepsOfTheRunnerWaitAtTheLimit|TestUsedUpCreditsStopACrewmate|TestWhatTheLimitHolds|TestWhereAQuestionStarts|TestWithNothingLeftNoSessionStarts|TestWordsAndAStopForAQuestion|TestWordsAtTheEndGetOneMoreTurnBeforeTheMerge|TestWordsAtTheEndOfAPausedSessionStartTheNext|TestWordsBeforeAStuckReportCounts|TestWordsClaimAPausedTaskAgain|TestWordsDuringAPendingStop|TestWordsOfTheDeveloperGiveANewAttempt|TestWordsStartAStoppedCrewmateInTheSameRun|TestWordsStartAStuckCrewmateInTheSameRun|TestWordsStartAnInterruptedCrewmateWithoutItsSession|TestWordsWaitForRoom|TestWordsWhileAPausedSessionStillRuns)$'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t207.728s"
---

Interrupted work keeps its place at the limit; only its try ends, and its line names bfc crew resume.

## Changed
- cmd/bfc/crewlimit.go: endTry is a method of implementWork. It decides from the cause of the context (wasInterrupted): an interrupt clears only Trying, any other end takes the work out. It ends only a try with the token of this process.
- cmd/bfc/implementwork.go, cmd/bfc/crewwork.go: every place that ends a try uses it; the goroutine of a Task calls it before cancelTask(nil). A scheduler pass cut short by an interrupt no longer cleans the mark (staysAtLimit). The lines of the interrupt.
- docs/adr/0061: decision 17.
- Commit d440c29.

## Acceptance criteria
- AC-1: covered, TestATryThatWaitsForRoomIsInterrupted
- AC-2: covered, TestATaskIsInterruptedDuringItsTry
- AC-3: covered, TestAStepIsInterruptedDuringItsTry, TestAQuestionIsInterruptedDuringItsTry
- AC-4: covered, TestOnlyAnInterruptKeepsTheWorkAtTheLimit
- AC-5: covered, TestAStopEndsTheTry, TestAFailedSessionEndsTheTry, and the existing TestAClosedPlanEndsTheTry and TestAFailedPushEndsTheTry
- AC-6: covered, TestAnInterruptAfterTheAnswerLeavesNoLimit
- AC-7: covered, by the tests of AC-2, AC-3 and AC-6

## Tests
The new tests pass five times in a row; 138 tests of the Crewmates, the runner and the Change review pass. Against the code of main the tests of AC-1, AC-2, AC-3 (question, Change review, pull request) and AC-4 fail. The guards of AC-5 and AC-6 pass on main and were seen failing against broken code.
One reading with --rejects of TestAFailedSessionEndsTheTry says failed: that break alone (the cause read too late) is not caught, as the next pass of the scheduler (staysAtLimit) takes the work out too. With both broken it fails.

## Left
none

## Questions
none
