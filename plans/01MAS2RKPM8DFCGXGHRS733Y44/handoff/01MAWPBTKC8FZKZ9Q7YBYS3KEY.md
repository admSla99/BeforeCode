---
author:
  name: Adam Slaninka
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-27T21:26:33Z
agent: claude-code
task: T-4
done: true
checks:
  - command: go test -count=1 -timeout 60s -run 'TestPhaseOf$' ./internal/core
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestPhaseOf (0.00s)
          --- FAIL: TestPhaseOf/queued:_a_step_at_the_limit_goes_on_by_itself (0.00s)
              phase_test.go:282: command = "bfc crew resume", want ""
              phase_test.go:300: waits on [{Ada ada@example.com}], want []
          --- FAIL: TestPhaseOf/queued:_a_crewmate_at_the_limit_goes_on_by_itself (0.00s)
              phase_test.go:282: command = "bfc crew resume", want ""
              phase_test.go:300: waits on [{Ada ada@example.com}], want []
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/core	0.012s
      FAIL
  - command: go test -count=1 -timeout 60s -run TestAutoResumeIsPersonal ./internal/config
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestAutoResumeIsPersonal (0.00s)
          roles_test.go:257: unset on: "", crewmate.auto_resume: the keys of a role are effort, skills, tools, mcp, max_cost
          roles_test.go:257: unset off: "", crewmate.auto_resume: the keys of a role are effort, skills, tools, mcp, max_cost
          roles_test.go:275: a team file: <nil>
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/config	0.010s
      FAIL
  - command: go test -count=1 -timeout 60s -run TestOneTries ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestOneTriesAtATime (0.00s)
          crewauto_test.go:59: a second one may try, or none after the first died
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	0.121s
      FAIL
  - command: go test -count=1 -timeout 60s -run 'TestPhaseOf$' ./internal/core
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestPhaseOf (0.00s)
          --- FAIL: TestPhaseOf/queued:_a_step_at_the_limit_goes_on_by_itself (0.00s)
              phase_test.go:282: command = "bfc crew resume", want ""
              phase_test.go:300: waits on [{Ada ada@example.com}], want []
          --- FAIL: TestPhaseOf/queued:_a_crewmate_at_the_limit_goes_on_by_itself (0.00s)
              phase_test.go:282: command = "bfc crew resume", want ""
              phase_test.go:300: waits on [{Ada ada@example.com}], want []
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/core	0.013s
      FAIL
  - command: go test -count=1 -timeout 60s -run TestAutoResumeIsPersonal ./internal/config
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestAutoResumeIsPersonal (0.00s)
          roles_test.go:257: unset on: "", crewmate.auto_resume: the keys of a role are effort, skills, tools, mcp, max_cost
          roles_test.go:257: unset off: "", crewmate.auto_resume: the keys of a role are effort, skills, tools, mcp, max_cost
          roles_test.go:275: a team file: <nil>
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/config	0.008s
      FAIL
  - command: go test -count=1 -timeout 60s -run TestOneTries ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestOneTriesAtATime (0.00s)
          crewauto_test.go:59: a second one may try, or none after the first died
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	0.055s
      FAIL
  - command: go test -count=1 -timeout 60s -run TestAutoResumeStartsAll ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestAutoResumeStartsAllAfterOneAnswer (16.58s)
          crewauto_test.go:108: 1 sessions of T-2 before T-1 has an answer
          crewauto_test.go:111: during the try: limit = <nil>, T-1 {ID:bfc-f1rf/T-1 Plan:01MAWNW06FF1RF2TS7E0BJBHS8 ShortID:bfc-f1rf Title:Payments Task:T-1 Text:Add the client. State:working StoppedBy:<nil> Wait:<nil> Model:<nil> Start:2026-12-27 21:18:10 +0000 UTC End:<nil> LastActivity:2026-12-27 21:18:10 +0000 UTC Quiet:false LastReport:<nil> Report:<nil> Cost:{Spent:0 Limit:<nil> Allow:<nil>} LastEntry:<nil>}
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	16.646s
      FAIL
  - command: go test -count=1 -timeout 60s -run TestARefusedTry ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      panic: test timed out after 1m0s
      	running tests:
      		TestARefusedTryWaitsAgain (1m0s)

      goroutine 3278 [running]:
      testing.(*M).startAlarm.func1()
      	/usr/local/go/src/testing/testing.go:2961 +0x2c4
      created by time.goFunc
      	/usr/local/go/src/time/sleep.go:182 +0x38

      goroutine 1 [chan receive, 1 minutes]:
      testing.tRunner.func1()
      	/usr/local/go/src/testing/testing.go:2144 +0x378
      testing.tRunner(0x73c435174908, 0x73c4355ed8c8)
      	/usr/local/go/src/testing/testing.go:2201 +0x100
      testing.runTests({0xc415ad, 0x1e}, {0xc53434, 0x26}, 0x73c4353b8900, {0x1bc8f20, 0x303, 0x303}, {0xc5?, 0x0?, ...})
      	/usr/local/go/src/testing/testing.go:2742 +0x400
      testing.(*M).Run(0x73c4352779a0)
      	/usr/local/go/src/testing/testing.go:2602 +0x578
      github.com/admSla99/BeforeCode/cmd/bfc.TestMain(0x73c4352779a0)
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/init_test.go:63 +0x4b4
      main.main()
      	_testmain.go:1590 +0x88

      goroutine 9 [sleep]:
      time.Sleep(0x2faf080)
      	/usr/local/go/src/runtime/time.go:368 +0x150
      github.com/admSla99/BeforeCode/cmd/bfc.(*crewRun).eventually(0x73c4353ab420, {0xc24bb3, 0x12}, 0x73c435583f20)
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/crewsteer_test.go:81 +0x68
      github.com/admSla99/BeforeCode/cmd/bfc.TestARefusedTryWaitsAgain(0x73c435174fc8)
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/crewauto_test.go:131 +0x15c
      testing.tRunner(0x73c435174fc8, 0x1aa81a0)
      	/usr/local/go/src/testing/testing.go:2195 +0xc4
      created by testing.(*T).Run in goroutine 1
      	/usr/local/go/src/testing/testing.go:2260 +0x3b8
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	60.060s
      FAIL
  - command: go test -count=1 -timeout 60s -run TestAutoResumeTakesUp ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestAutoResumeTakesUpAQuestionThatWaits (12.98s)
          crewauto_test.go:171: config set says ""
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	13.048s
      FAIL
  - command: go test -count=1 -timeout 60s -run TestTheStepsGoOn ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestTheStepsGoOnByThemselves (10.14s)
          crewauto_test.go:205: state = {Plan:01MAWP0A8769QFWDSD4590776F ShortID:bfc-69qf State:limit Message:bfc-69qf waits at the limit of the Claude subscription, which resets at 2026-12-27 21:20, and goes on by itself. Step: At:2026-12-27 21:20:26.488345226 +0000 UTC}
          crewauto_test.go:208: rounds = []
          crewauto_test.go:211: the changes of the refused fix session are lost: ["README.md" "T-1.txt" "T-2.txt"]
          crewauto_test.go:220: 0 sessions for the pull request, want the refused one and one more
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	10.209s
      FAIL
  - command: go test -count=1 -timeout 60s -run TestTheFirstMateResumes ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      testing.(*M).startAlarm.func1()
      	/usr/local/go/src/testing/testing.go:2961 +0x2c4
      created by time.goFunc
      	/usr/local/go/src/time/sleep.go:182 +0x38

      goroutine 1 [chan receive, 1 minutes]:
      testing.tRunner.func1()
      	/usr/local/go/src/testing/testing.go:2144 +0x378
      testing.tRunner(0x651a8b884908, 0x651a8bcef8c8)
      	/usr/local/go/src/testing/testing.go:2201 +0x100
      testing.runTests({0xc415ad, 0x1e}, {0xc53434, 0x26}, 0x651a8bac8900, {0x1bc8f20, 0x303, 0x303}, {0xc1?, 0x0?, ...})
      	/usr/local/go/src/testing/testing.go:2742 +0x400
      testing.(*M).Run(0x651a8b9af9a0)
      	/usr/local/go/src/testing/testing.go:2602 +0x578
      github.com/admSla99/BeforeCode/cmd/bfc.TestMain(0x651a8b9af9a0)
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/init_test.go:63 +0x4b4
      main.main()
      	_testmain.go:1590 +0x88

      goroutine 9 [sleep]:
      time.Sleep(0x2faf080)
      	/usr/local/go/src/runtime/time.go:368 +0x150
      github.com/admSla99/BeforeCode/cmd/bfc.questionRepo.becomes({_, {_, _}, {_, _}, {_, _}, {_, _}}, {_, ...}, ...)
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/crewquestion_test.go:111 +0xbc
      github.com/admSla99/BeforeCode/cmd/bfc.TestTheFirstMateResumesOnlyInTheDevelopersWords(0x651a8b884fc8)
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/crewauto_test.go:251 +0x6d4
      testing.tRunner(0x651a8b884fc8, 0x1aa9450)
      	/usr/local/go/src/testing/testing.go:2195 +0xc4
      created by testing.(*T).Run in goroutine 1
      	/usr/local/go/src/testing/testing.go:2260 +0x3b8

      goroutine 196 [syscall]:
      os/signal.signal_recv()
      	/usr/local/go/src/runtime/sigqueue.go:152 +0x114
      os/signal.loop()
      	/usr/local/go/src/os/signal/signal_unix.go:23 +0x1c
      created by os/signal.Notify.func2.1 in goroutine 9
      	/usr/local/go/src/os/signal/signal.go:164 +0x28
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	60.060s
      FAIL
  - command: go test -count=1 -timeout 60s -run 'TestAgentPresets|TestThePresets|Preset' ./cmd/bfc
    result: passed
    rejects: true
    output: |2-
             agentpresets_test.go:111: claude arguments = "-p\n--output-format\nstream-json\n--verbose\n--strict-mcp-config\n--model\nsonnet\n--effort\nmedium\n--permission-mode\ndontAsk\n--tools\nBash\nRead\nGrep\nGlob\n--allowedTools\nRead\nGrep\nGlob\nBash(bfc prime:*)\nBash(bfc show:*)\nBash(bfc list:*)\nBash(bfc inbox:*)\nBash(bfc new:*)\nBash(bfc edit:*)\nBash(bfc ask:*)\nBash(bfc comment:*)\nBash(bfc grill:*)\nBash(bfc run:*)\nBash(bfc sync:*)\nBash(bfc submit:*)\nBash(bfc approve:*)\nBash(bfc request-changes:*)\nBash(bfc withdraw:*)\nBash(bfc close:*)\nBash(bfc done:*)\nBash(bfc crew steer:*)\nBash(bfc crew stop:*)\nBash(bfc crew spawn:*)\nBash(bfc crew close:*)\nBash(git status:*)\nBash(git log:*)\nBash(git diff:*)\nBash(git show:*)\nBash(gh pr view:*)\nBash(gh pr list:*)\nBash(gh pr checks:*)\nBash(gh pr diff:*)\nBash(gh run view:*)\nBash(gh run list:*)\nBash(bfc usage:*)\nBash(bfc crew status:*)\nBash(bfc crew log:*)\nBash(bfc crew show:*)\nBash(head:*)\nBash(tail:*)\nBash(grep:*)\nBash(wc:*)\nBash(rtk bfc prime:*)\nBash(rtk bfc show:*)\nBash(rtk bfc list:*)\nBash(rtk bfc inbox:*)\nBash(rtk bfc new:*)\nBash(rtk bfc edit:*)\nBash(rtk bfc ask:*)\nBash(rtk bfc comment:*)\nBash(rtk bfc grill:*)\nBash(rtk bfc run:*)\nBash(rtk bfc sync:*)\nBash(rtk bfc submit:*)\nBash(rtk bfc approve:*)\nBash(rtk bfc request-changes:*)\nBash(rtk bfc withdraw:*)\nBash(rtk bfc close:*)\nBash(rtk bfc done:*)\nBash(rtk bfc crew steer:*)\nBash(rtk bfc crew stop:*)\nBash(rtk bfc crew spawn:*)\nBash(rtk bfc crew close:*)\nBash(rtk git status:*)\nBash(rtk git log:*)\nBash(rtk git diff:*)\nBash(rtk git show:*)\nBash(rtk gh pr view:*)\nBash(rtk gh pr list:*)\nBash(rtk gh pr checks:*)\nBash(rtk gh pr diff:*)\nBash(rtk gh run view:*)\nBash(rtk gh run list:*)\nBash(rtk bfc usage:*)\nBash(rtk bfc crew status:*)\nBash(rtk bfc crew log:*)\nBash(rtk bfc crew show:*)\nBash(rtk head:*)\nBash(rtk read:*)\nBash(rtk tail:*)\nBash(rtk grep:*)\nBash(rtk wc:*)\n--\ngo\n", want ["-p" "--output-format" "stream-json" "--verbose" "--strict-mcp-config" "--model" "sonnet" "--effort" "medium" "--permission-mode" "dontAsk" "--tools" "Bash" "Read" "Grep" "Glob" "--allowedTools" "Read" "Grep" "Glob" "Bash(bfc prime:*)" "Bash(bfc show:*)" "Bash(bfc list:*)" "Bash(bfc inbox:*)" "Bash(bfc new:*)" "Bash(bfc edit:*)" "Bash(bfc ask:*)" "Bash(bfc comment:*)" "Bash(bfc grill:*)" "Bash(bfc run:*)" "Bash(bfc sync:*)" "Bash(bfc submit:*)" "Bash(bfc approve:*)" "Bash(bfc request-changes:*)" "Bash(bfc withdraw:*)" "Bash(bfc close:*)" "Bash(bfc done:*)" "Bash(bfc crew steer:*)" "Bash(bfc crew stop:*)" "Bash(bfc crew spawn:*)" "Bash(bfc crew close:*)" "Bash(bfc crew resume:*)" "Bash(git status:*)" "Bash(git log:*)" "Bash(git diff:*)" "Bash(git show:*)" "Bash(gh pr view:*)" "Bash(gh pr list:*)" "Bash(gh pr checks:*)" "Bash(gh pr diff:*)" "Bash(gh run view:*)" "Bash(gh run list:*)" "Bash(bfc usage:*)" "Bash(bfc crew status:*)" "Bash(bfc crew log:*)" "Bash(bfc crew show:*)" "Bash(head:*)" "Bash(tail:*)" "Bash(grep:*)" "Bash(wc:*)" "Bash(rtk bfc prime:*)" "Bash(rtk bfc show:*)" "Bash(rtk bfc list:*)" "Bash(rtk bfc inbox:*)" "Bash(rtk bfc new:*)" "Bash(rtk bfc edit:*)" "Bash(rtk bfc ask:*)" "Bash(rtk bfc comment:*)" "Bash(rtk bfc grill:*)" "Bash(rtk bfc run:*)" "Bash(rtk bfc sync:*)" "Bash(rtk bfc submit:*)" "Bash(rtk bfc approve:*)" "Bash(rtk bfc request-changes:*)" "Bash(rtk bfc withdraw:*)" "Bash(rtk bfc close:*)" "Bash(rtk bfc done:*)" "Bash(rtk bfc crew steer:*)" "Bash(rtk bfc crew stop:*)" "Bash(rtk bfc crew spawn:*)" "Bash(rtk bfc crew close:*)" "Bash(rtk bfc crew resume:*)" "Bash(rtk git status:*)" "Bash(rtk git log:*)" "Bash(rtk git diff:*)" "Bash(rtk git show:*)" "Bash(rtk gh pr view:*)" "Bash(rtk gh pr list:*)" "Bash(rtk gh pr checks:*)" "Bash(rtk gh pr diff:*)" "Bash(rtk gh run view:*)" "Bash(rtk gh run list:*)" "Bash(rtk bfc usage:*)" "Bash(rtk bfc crew status:*)" "Bash(rtk bfc crew log:*)" "Bash(rtk bfc crew show:*)" "Bash(rtk head:*)" "Bash(rtk read:*)" "Bash(rtk tail:*)" "Bash(rtk grep:*)" "Bash(rtk wc:*)" "--" "go"]
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	1.179s
      FAIL
  - command: go test -count=1 -timeout 60s -run TestConfigShows ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestConfigShowsEveryRoleWithTheLayerOfEachValue (0.89s)
          config_test.go:242: crewmate.auto_resume = off from , want [off built in]
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	0.941s
      FAIL
  - command: go test -count=1 -timeout 60s -run TestTheFirstmateSkillOnA ./cmd/bfc
    result: failed
    rejects: true
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t0.254s"
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: go test -count=1 ./internal/core ./internal/config ./internal/tui ./internal/doctor ./internal/docscheck
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/core	0.037s
      ok  	github.com/admSla99/BeforeCode/internal/config	0.017s
      ok  	github.com/admSla99/BeforeCode/internal/tui	20.620s
      ok  	github.com/admSla99/BeforeCode/internal/doctor	0.874s
      ok  	github.com/admSla99/BeforeCode/internal/docscheck	0.011s
  - command: go test -count=1 -run TestTheFirstmateSkillOnA ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestTheFirstmateSkillOnAQuestion (0.00s)
          crewfirstmate_test.go:184: the skill lacks "Only when the developer asks: `bfc crew resume --words"
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	0.054s
      FAIL
  - command: go test -count=1 -timeout 180s -run 'TestOneTries|TestAutoResume|TestARefusedTry' ./cmd/bfc
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t30.622s"
  - command: go test -count=1 -timeout 180s -run 'TestTheStepsGoOn|TestTheFirstMateResumes|TestWhatTheLimitHolds|TestConfigShows|TestTheStepsOfTheRunnerWait|TestAQuestionWaits' ./cmd/bfc
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t38.267s"
  - command: go test -count=1 -timeout 180s -run 'Firstmate|FirstMate|Skill|Preset|Prime' ./cmd/bfc
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t65.871s"
---

Changed:
- `crewmate.auto_resume` (`on`/`off`, personal, off by default): the runner and the questions' processes stay alive at the limit, and exactly one tries with its real work after the known reset, else 30 minutes after the refusal. Its first answer starts the rest; a new refusal waits again by the same rule. Turned on while work waits, it counts for that work.
- `bfc crew resume --words` for the First mate, only with whole sentences of the message that its turn answers; refused in a wake and for every other agent. The skill of the First mate says so.
- With auto resume the limit is no item in the Inbox and waits on nobody. `limit` in the JSON has `auto_resume` and `next`.
- Vocabulary and documents: CONTEXT.md, AGENTS.md, docs/design.md, docs/guide.md, ADR 0061 decisions 10 to 18, notes in ADR 0003, 0037, 0038, 0055, 0058, 0060.

Acceptance criteria: AC-12, AC-13. AC-15 in part (`bfc inbox`).

Tests: TestOneTriesAtATime, TestAutoResumeStartsAllAfterOneAnswer, TestARefusedTryWaitsAgain, TestAutoResumeTakesUpAQuestionThatWaits, TestTheStepsGoOnByThemselves, TestTheFirstMateResumesOnlyInTheDevelopersWords, TestAutoResumeIsPersonal. Each new or edited test was seen to fail once against broken code. One rejects reading of the skill test says failed: go:embed does not read an overlay, so the mutant was not reached; the next reading has the file changed itself and passed. Related tests of cmd/bfc ran in three parts: 510 pass; two tests of the skill failed because the skill was edited during the run, and pass since.

Left: the app and the real run (T-5).

Questions: none.
