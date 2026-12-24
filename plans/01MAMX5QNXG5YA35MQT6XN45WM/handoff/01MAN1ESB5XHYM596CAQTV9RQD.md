---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-24T22:06:29Z
agent: claude-code
task: T-3
done: true
checks:
  - command: bash 'C:\Users\Adam\AppData\Local\Temp/at.sh' 3bcec30357e5ad050c7379c6ed4f8351380785b9 python 'C:\Users\Adam\AppData\Local\Temp/mut.py' 'C:\Users\Adam\AppData\Local\Temp/m3.json'
    result: failed
    rejects: true
    output: "REJECTED no report wakes: failed: TestADecisionBecomesOneQuestion, TestALostSnapshotLosesNoStuckCrewmate, TestAStuckReportWakesOnceAndThenBlocks\n   crewwake_test.go:147: told:\n   crewwake_test.go:376: told:\n   crewwake_test.go:106: the turn did not fail:\nREJECTED the Task is not made Blocked after the turn: failed: TestADecisionBecomesOneQuestion, TestAStuckReportWakesOnceAndThenBlocks\n   crewwake_test.go:150: woke again:\n   crewwake_test.go:154: Questions = []\n   crewwake_test.go:122: Handoffs = []\nREJECTED each done wakes: failed: TestAFinishedPlanWakesOnce\n   crewwake_test.go:306: woke before the plan was finished:\n   crewwake_test.go:313: the turn is not told once of \"Crewmate bfc-bc15/T-1 reports done: Worked on T-1.\":\n   crewwake_test.go:313: the turn is not told once of \"Crewmate bfc-bc15/T-2 reports done: Worked on T-2.\":\nREJECTED the attempt is not counted: failed: TestTheFirstmateHelpsOnce, TestWordsOfTheDeveloperGiveANewAttempt\n   crewwake_test.go:245: the attempt is not counted\n   crewwake_test.go:226: Handoffs = [], want the second report\n   crewwake_test.go:229: Inbox = []\nREJECTED the developer gives no new attempt: failed: TestWordsOfTheDeveloperGiveANewAttempt\n   crewwake_test.go:251: the words of the developer left the attempt used\nSURVIVED a wake steers everyone: failed: \n   FAIL\tgithub.com/admSla99/BeforeCode/cmd/bfc [build failed]\nFAIL\n# github.com/admSla99/BeforeCode/cmd/bfc [github.com/admSla99/BeforeCode/cmd/bfc.test]\ncmd\\bfc\\crewsteer.go:208:2: declared and not used: wake\n\nREJECTED only the last report is told: failed: TestSeveralReportsAreOneTurn\n   crewwake_test.go:348: not told once of \"reports stuck: One.\":\n   crewwake_test.go:348: not told once of \"reports stuck: Two.\":\nREJECTED the skill does not say it: failed: TestTheFirstmateIsToldToHelpOnce\n   crewwake_test.go:391: the prompt lacks \"**Help a stuck crewmate once.**\"\n7 of 8 rejected\nat 3bcec30357e5ad050c7379c6ed4f8351380785b9: exit 0"
  - command: bash 'C:\Users\Adam\AppData\Local\Temp/at.sh' 3bcec30357e5ad050c7379c6ed4f8351380785b9 bash 'C:\Users\Adam\AppData\Local\Temp/par.sh' 'Firstmate|FirstMate|Wake|wakes|Snapshot|Report|HelpsOnce|NewAttempt|Steering|Steer|Decision|FinishedPlan|AnswerInTheRun|Prime|Skill|Role|Stuck' 5
    result: failed
    rejects: false
    output: |-
      152 tests in 5 shards
      exit 0
      --- FAIL: TestPrimeFirstmatePrintsTheSkillAndTheDevelopersContext (13.52s)
          primefirstmate_test.go:69: missing "# The First mate\n\nYou are the First mate of this clone: the agent its developer talks to (ADR 0044). The output of `bfc prime firstmate` holds this skill, then the developer's git author, their plans with what each waits for, the items of `bfc inbox --json` and the plans of the runner. Each turn answers one message of the developer. Plans are the only record: say nothing about a plan that you did not read with `bfc show <id> --json` in this turn.\n\n## H
      exit 1
      exit 0
      --- FAIL: TestAnAnswerInTheRunThatLeftItStuck (16.25s)
          crewwake_test.go:182: no crewmate of T-1
      exit 1
      exit 0
      logs in /tmp/par.1694
      at 3bcec30357e5ad050c7379c6ed4f8351380785b9: exit 1
  - command: bash 'C:\Users\Adam\AppData\Local\Temp/at.sh' 3bcec30357e5ad050c7379c6ed4f8351380785b9 go test -count=1 ./internal/docscheck ./internal/core ./internal/doctor
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/docscheck	0.451s
      ok  	github.com/admSla99/BeforeCode/internal/core	0.491s
      ok  	github.com/admSla99/BeforeCode/internal/doctor	2.029s
      at 3bcec30357e5ad050c7379c6ed4f8351380785b9: exit 0
  - command: bash 'C:\Users\Adam\AppData\Local\Temp/at.sh' 3bcec30357e5ad050c7379c6ed4f8351380785b9 python 'C:\Users\Adam\AppData\Local\Temp/mut.py' 'C:\Users\Adam\AppData\Local\Temp/m3b.json'
    result: passed
    rejects: true
    output: |-
      REJECTED an answer in the run that left it stuck is not seen: failed: TestAnAnswerInTheRunThatLeftItStuck
         crewwake_test.go:182: no crewmate of T-1
      1 of 1 rejected
      at 3bcec30357e5ad050c7379c6ed4f8351380785b9: exit 1
  - command: bash 'C:\Users\Adam\AppData\Local\Temp/at.sh' a67df4839b055f21a65b5fdcf637fd4b137bbd4c bash 'C:\Users\Adam\AppData\Local\Temp/par.sh' 'Firstmate|FirstMate|Wake|wakes|Snapshot|Report|HelpsOnce|NewAttempt|Steer|Decision|FinishedPlan|AnswerInTheRun|Prime|Skill|Role|Stuck|Record|Conflict|ImplementRun|SentBack|Words|Stop|RunBlocked|Reply' 5
    result: failed
    rejects: false
    output: |-
      226 tests in 5 shards
      exit 0
      --- FAIL: TestARecordIsNeverHalfWritten (2.90s)
          crewwords_test.go:137: the record was not there 0 times; writing it: rename C:\Users\Adam\AppData\Local\Temp\TestARecordIsNeverHalfWritten2588940488\001\bfc-1aaa\T-1.json.tmp C:\Users\Adam\AppData\Local\Temp\TestARecordIsNeverHalfWritten2588940488\001\bfc-1aaa\T-1.json: Access is denied.
      exit 1
      --- FAIL: TestWordsStartAStoppedCrewmateInTheSameRun (207.93s)
          crewsteer_test.go:468: T-1 completed did not happen; the log of T-1:
      exit 1
      exit 0
      exit 0
      logs in /tmp/par.951
      at a67df4839b055f21a65b5fdcf637fd4b137bbd4c: exit 1
  - command: bash 'C:\Users\Adam\AppData\Local\Temp/at.sh' a67df4839b055f21a65b5fdcf637fd4b137bbd4c go test -count=1 ./internal/docscheck ./internal/core ./internal/doctor ./internal/tui
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/docscheck	0.523s
      ok  	github.com/admSla99/BeforeCode/internal/core	0.517s
      ok  	github.com/admSla99/BeforeCode/internal/doctor	1.138s
      ok  	github.com/admSla99/BeforeCode/internal/tui	16.096s
      at a67df4839b055f21a65b5fdcf637fd4b137bbd4c: exit 0
  - command: bash 'C:\Users\Adam\AppData\Local\Temp/at.sh' a67df4839b055f21a65b5fdcf637fd4b137bbd4c python 'C:\Users\Adam\AppData\Local\Temp/mut.py' 'C:\Users\Adam\AppData\Local\Temp/m3c.json'
    result: passed
    rejects: true
    output: |-
      REJECTED no report wakes: failed: TestADecisionBecomesOneQuestion, TestALostSnapshotLosesNoStuckCrewmate, TestAStuckReportWakesOnceAndThenBlocks
         crewwake_test.go:376: told:
         crewwake_test.go:147: told:
         crewwake_test.go:106: the turn did not fail:
      REJECTED the Task is not made Blocked after the turn: failed: TestADecisionBecomesOneQuestion, TestAStuckReportWakesOnceAndThenBlocks
         crewwake_test.go:150: woke again:
         crewwake_test.go:154: Questions = []
         crewwake_test.go:122: Handoffs = []
      REJECTED each done wakes: failed: TestAFinishedPlanWakesOnce
         crewwake_test.go:306: woke before the plan was finished:
         crewwake_test.go:313: the turn is not told once of "Crewmate bfc-ythn/T-1 reports done: Worked on T-1.":
         crewwake_test.go:313: the turn is not told once of "Crewmate bfc-ythn/T-2 reports done: Worked on T-2.":
      REJECTED the attempt is not counted: failed: TestTheFirstmateHelpsOnce, TestWordsOfTheDeveloperGiveANewAttempt
         crewwake_test.go:245: the attempt is not counted
         crewwake_test.go:226: Handoffs = [], want the second report
         crewwake_test.go:229: Inbox = []
      REJECTED the developer gives no new attempt: failed: TestWordsOfTheDeveloperGiveANewAttempt
         crewwake_test.go:251: the words of the developer left the attempt used
      REJECTED a wake steers everyone: failed: TestSteeringInAWake
         crewwake_test.go:278: a working one in a wake: <nil>
         crewwake_test.go:282: one that was helped: <nil>
         crewwake_test.go:285: refused words were kept
      REJECTED only the last report is told: failed: TestSeveralReportsAreOneTurn
         crewwake_test.go:348: not told once of "reports stuck: One.":
         crewwake_test.go:348: not told once of "reports stuck: Two.":
      REJECTED the skill does not say it: failed: TestTheFirstmateIsToldToHelpOnce
         crewwake_test.go:391: the prompt lacks "**Help a stuck crewmate once.**"
      REJECTED an answer in the run that left it stuck is not seen: failed: TestAnAnswerInTheRunThatLeftItStuck
         crewwake_test.go:185: T-1 completed did not happen; the log of T-1:
      REJECTED a record is written in place: failed: TestARecordIsNeverHalfWritten
         crewwords_test.go:137: the record was not there 1 times; writing it: <nil>
      10 of 10 rejected
      at a67df4839b055f21a65b5fdcf637fd4b137bbd4c: exit 1
  - command: bash 'C:\Users\Adam\AppData\Local\Temp/at.sh' 1f6da2f64abf63dd03c2917e8920c8fcc9cfc15a go test -count=1 ./internal/docscheck ./internal/core ./internal/doctor ./internal/tui ./internal/agent/...
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/docscheck	0.357s
      ok  	github.com/admSla99/BeforeCode/internal/core	0.550s
      ok  	github.com/admSla99/BeforeCode/internal/doctor	1.170s
      ok  	github.com/admSla99/BeforeCode/internal/tui	16.118s
      ?   	github.com/admSla99/BeforeCode/internal/agent	[no test files]
      ok  	github.com/admSla99/BeforeCode/internal/agent/claude	6.782s
      at 1f6da2f64abf63dd03c2917e8920c8fcc9cfc15a: exit 0
  - command: bash 'C:\Users\Adam\AppData\Local\Temp/at.sh' 1f6da2f64abf63dd03c2917e8920c8fcc9cfc15a bash 'C:\Users\Adam\AppData\Local\Temp/par.sh' 'Firstmate|FirstMate|Wake|wakes|Snapshot|Report|HelpsOnce|NewAttempt|Steer|Decision|FinishedPlan|AnswerInTheRun|Prime|Skill|Role|Stuck|Record|Conflict|ImplementRun|SentBack|Words|Stop|RunBlocked|Reply' 6
    result: passed
    rejects: false
    output: |-
      226 tests in 6 shards
      exit 0
      exit 0
      exit 0
      exit 0
      exit 0
      exit 0
      logs in /tmp/par.20804
      at 1f6da2f64abf63dd03c2917e8920c8fcc9cfc15a: exit 0
---

Reports wake the First mate, which helps a stuck crewmate once before its Task is Blocked

## Changed
Commits 1f6da2f a67df48 06c8e5a 5b08c5e 3bcec30 and the one before the Desktop app. `cmd/bfc/crewwake.go` (what a turn is told, Blocked after a turn that did not help, the limit in a wake), `firstmatesnapshot.go`, `firstmate.go`, `crewsteer.go` (the attempt), the `firstmate` skill, ADR 0058 with notes in ADR 0037, 0044, 0047, 0055, 0056 and 0057, CONTEXT.md, AGENTS.md, docs/guide.md, docs/design.md. Found by the tests: the record of a Task was read half written (`runstate.go`, `crewwords.go`); the fake Claude Code left a command of a stopped turn at work beside the resumed session.

## Acceptance criteria
- AC-4: TestAStuckReportWakesOnceAndThenBlocks, TestSeveralReportsAreOneTurn, TestAFinishedPlanWakesOnce.
- AC-5: the `bfc` part, TestSeveralReportsAreOneTurn; the app in T-4.
- AC-6: TestTheFirstmateHelpsOnce.
- AC-7: TestAStuckReportWakesOnceAndThenBlocks, TestADecisionBecomesOneQuestion, TestAnAnswerInTheRunThatLeftItStuck.
- AC-8: TestSteeringInAWake, TestWordsOfTheDeveloperGiveANewAttempt.
- AC-12: TestTheFirstmateHelpsOnce, TestAStuckReportWakesOnceAndThenBlocks.
- AC-15: TestTheFirstmateIsToldToHelpOnce.

## Tests
At 1f6da2f 226 tests of cmd/bfc (First mate, crew, runner, prompts) and internal/docscheck, core, doctor, tui and agent passed. 10 of 10 mutants rejected at a67df48. Earlier failed readings stay in the Evidence: two tests that asked for a crewmate too early, the skill that was too long for `bfc prime firstmate`, and the two faults named above; each is fixed. The run at 1f6da2f has the tests of T-2 too (see the correction of its Handoff, 01MAN0B29BANQ64D576T12610W).

## Left
none

## Questions
none
