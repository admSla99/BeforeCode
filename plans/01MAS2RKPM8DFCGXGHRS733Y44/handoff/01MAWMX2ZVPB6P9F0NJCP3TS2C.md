---
author:
  name: Adam Slaninka
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-27T21:01:02Z
agent: claude-code
task: T-3
done: true
checks:
  - command: go test -count=1 -timeout 100s -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/m3-core-phase.json -run 'TestPhaseOf$' ./internal/core
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestPhaseOf (0.00s)
          --- FAIL: TestPhaseOf/queued:_the_pull_request_at_the_limit (0.00s)
              phase_test.go:268: phase = {Name:reviewing Message:The runner opens the pull request. WaitsOn:[] Command:} (ok true), want queued
          --- FAIL: TestPhaseOf/queued:_the_Change_review_at_the_limit (0.00s)
              phase_test.go:268: phase = {Name:no-pull-request Message:Every Task is completed, but no pull request is open or merged. WaitsOn:[{Name:Ada Email:ada@example.com}] Command:bfc run bfc-1234 --background} (ok true), want queued
          --- FAIL: TestPhaseOf/queued:_one_at_the_limit,_one_for_room (0.00s)
              phase_test.go:271: command = "", want "bfc crew resume"
              phase_test.go:289: waits on [], want [{Ada ada@example.com}]
          --- FAIL: TestPhaseOf/queued:_a_crewmate_at_the_limit (0.00s)
              phase_test.go:268: phase = {Name:stopped Message:The run was interrupted before it finished the plan. WaitsOn:[{Name:Ada Email:ada@example.com}] Command:bfc run bfc-1234 --background} (ok true), want queued
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/core	0.012s
      FAIL
  - command: go test -count=1 -timeout 100s -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/m3-core-step.json -run TestAStepAtTheLimit ./internal/core
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestAStepAtTheLimitDoesNotWork (0.00s)
          phase_test.go:344: change-review at the limit: [{Name:change-review State:working Round:1 Verdict: Number:0}]
          phase_test.go:344: pull-request at the limit: [{Name:pull-request State:working Round:0 Verdict: Number:0}]
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/core	0.010s
      FAIL
  - command: go test -count=1 -timeout 100s -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/m3-core-item.json -run TestTheLimitIsOne ./internal/core
    result: failed
    rejects: true
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/core\t0.012s"
  - command: go test -count=1 -timeout 100s -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/m3-tui.json -run TestInboxShowsTheLimit ./internal/tui
    result: passed
    rejects: true
    output: "--- FAIL: TestInboxShowsTheLimitOnce (0.03s)\n    inbox_test.go:441: the Inbox lacks \"Limit     The limit of the Claude subscription keeps bfc-5v7x/T-1, bfc-5v7x/T-2 waiting; bfc crew resume starts it.\":\n        BeforeCode · inbox\n        ╭──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╮\n        │ 1 thing needs you.  1 limit                                                                                                                                  │\n        ╰──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────╯\n        Ready for you  nothing ready ───────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────\n        \n        Your work  nothing claimed ─────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────\n        \n        Ready for an agent  nothing ready ──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────\n        \n        Paused  nothing paused ─────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────\n        \n        \n        \n        \n        \n        \n        \n        \n        \n        \n        \n        \n        ↑/k up • ↓/j down • enter open • tab plans • q quit\nFAIL\nFAIL\tgithub.com/admSla99/BeforeCode/internal/tui\t0.068s\nFAIL"
  - command: go test -count=1 -timeout 100s -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/m3-claude.json -run 'TestATurnRefused|TestTheRefusal' ./internal/agent/claude
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestTheRefusalIsAnEventWithItsLine (0.00s)
          limit_test.go:89: events = [{Kind:result Text:done Tool: ToolID: Input:null Session:s1 WordsID: Err:<nil> Usage:<nil>}]
      --- FAIL: TestATurnRefusedAtALimitHasItsCause (0.00s)
          --- FAIL: TestATurnRefusedAtALimitHasItsCause/weekly (0.01s)
              limit_test.go:66: events = [{Kind:error Text:You've hit your limit Tool: ToolID: Input:null Session:s1 WordsID: Err:You've hit your limit Usage:<nil>}]
          --- FAIL: TestATurnRefusedAtALimitHasItsCause/a_type_of_later (0.00s)
              limit_test.go:66: events = [{Kind:error Text:You've hit your limit Tool: ToolID: Input:null Session:s1 WordsID: Err:You've hit your limit Usage:<nil>}]
          --- FAIL: TestATurnRefusedAtALimitHasItsCause/five_hours (0.00s)
              limit_test.go:66: events = [{Kind:error Text:You've hit your limit Tool: ToolID: Input:null Session:s1 WordsID: Err:You've hit your limit Usage:<nil>}]
          --- FAIL: TestATurnRefusedAtALimitHasItsCause/credits (0.00s)
              limit_test.go:66: events = [{Kind:error Text:You've hit your limit Tool: ToolID: Input:null Session:s1 WordsID: Err:You've hit your limit Usage:<nil>}]
          --- FAIL: TestATurnRefusedAtALimitHasItsCause/without_a_result (0.00s)
              limit_test.go:66: events = [{Kind:error Text:claude exited with status 1 Tool: ToolID: Input:null Session: WordsID: Err:claude exited with status 1 Usage:<nil>}]
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/agent/claude	0.723s
      FAIL
  - command: go test -count=1 -timeout 100s -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/m3-holds.json -run TestWhatTheLimitHolds ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestWhatTheLimitHolds (0.00s)
          crewlimit_test.go:97: b after 0s: holds = false
          crewlimit_test.go:109: after the reset: {Since:2026-12-29 20:53:40.239295873 +0000 UTC m=+172800.068902539 Reset:<nil> Waiting:[{ID:a At:2026-12-27 20:53:40.239295873 +0000 UTC m=+0.068902539} {ID:b At:2026-12-27 20:53:40.239295873 +0000 UTC m=+0.068902539} {ID:c At:2026-12-27 20:53:40.239295873 +0000 UTC m=+0.068902539} {ID:d At:2026-12-27 20:53:40.239295873 +0000 UTC m=+0.068902539}]}
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	0.077s
      FAIL
  - command: go test -count=1 -timeout 100s -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/m3-waits.json -run TestACrewmateWaitsAtTheLimit ./cmd/bfc
    result: passed
    rejects: true
    output: "        Bash(rtk bfc crew stop:*)\n        Bash(rtk bfc crew spawn:*)\n        Bash(rtk bfc crew close:*)\n        Bash(rtk git status:*)\n        Bash(rtk git log:*)\n        Bash(rtk git diff:*)\n        Bash(rtk git show:*)\n        Bash(rtk gh pr view:*)\n        Bash(rtk gh pr list:*)\n        Bash(rtk gh pr checks:*)\n        Bash(rtk gh pr diff:*)\n        Bash(rtk gh run view:*)\n        Bash(rtk gh run list:*)\n        Bash(rtk bfc usage:*)\n        Bash(rtk bfc crew status:*)\n        Bash(rtk bfc crew log:*)\n        Bash(rtk bfc crew show:*)\n        Bash(rtk head:*)\n        Bash(rtk read:*)\n        Bash(rtk tail:*)\n        Bash(rtk grep:*)\n        Bash(rtk wc:*)\n        --\n        Changes in the Plans ref since your last turn:\n        - bfc-w1a9 state: approved -> in-progress\n        - bfc-w1a9 Approval 01MAWMG61ETHKSEHVG4ATCDFBA arrived\n        - New Inbox item: {\"plan\":\"01MAWMG379W1A9RAVBB2RQVQFV\",\"short_id\":\"bfc-w1a9\",\"title\":\"Payments\",\"labels\":[],\"state\":\"in-progress\",\"done\":[{\"id\":\"T-2\",\"text\":\"Separate.\\nafter: none\",\"state\":\"completed\",\"holder\":{\"name\":\"Ada Lovelace\",\"email\":\"ada@example.com\"}}],\"now\":[{\"id\":\"T-1\",\"text\":\"Add the client.\",\"state\":\"claimed\",\"holder\":{\"name\":\"Ada Lovelace\",\"email\":\"ada@example.com\"}}],\"next\":[]}\n        - Crewmate bfc-w1a9/T-1 reports stuck: The session ended with an error: You've hit your limit. Its worktree /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/tmp/bfc-cmd-test2313354157/worktrees/repo-d36d979f/bfc-w1a9/T-1 stays.\n          It waits for you: help it once, or say nothing to it and bfc makes its Task Blocked after this turn.\n        - Crewmate bfc-w1a9/T-2 reports done: Worked on T-2.\n          Its work is merged.\n        \n        \n        ## Developer's message\n        \n        Continue from the changes in my plans; answer only what needs my attention.\n    crewlimit_test.go:155: states = map[T-1:paused T-2:completed]\nFAIL\nFAIL\tgithub.com/admSla99/BeforeCode/cmd/bfc\t3.830s\nFAIL"
  - command: go test -count=1 -timeout 100s -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/m3-same.json -run TestAResumeInTheSameRun ./cmd/bfc
    result: passed
    rejects: true
    output: |2-

      goroutine 941 [IO wait, 1 minutes]:
      internal/poll.runtime_pollWait(0xf4e3e4cef400, 0x72)
      	/usr/local/go/src/runtime/netpoll.go:351 +0xa0
      internal/poll.(*pollDesc).wait(0x51e93f00a1e0?, 0x51e93f034000?, 0x1)
      	/usr/local/go/src/internal/poll/fd_poll_runtime.go:84 +0x28
      internal/poll.(*pollDesc).waitRead(...)
      	/usr/local/go/src/internal/poll/fd_poll_runtime.go:89
      internal/poll.(*FD).Read(0x51e93f00a1e0, {0x51e93f034000, 0x8000, 0x8000})
      	/usr/local/go/src/internal/poll/fd_unix.go:170 +0x22c
      os.(*File).read(...)
      	/usr/local/go/src/os/file_posix.go:30
      os.(*File).Read(0x51e93eabf5f0, {0x51e93f034000?, 0xa63?, 0x8000?})
      	/usr/local/go/src/os/file.go:144 +0x68
      io.copyBuffer({0x1a97cb0, 0x51e93f00a0c0}, {0x1a97150, 0x51e93eabf5f0}, {0x0, 0x0, 0x0})
      	/usr/local/go/src/io/io.go:429 +0x18c
      io.Copy(...)
      	/usr/local/go/src/io/io.go:388
      os.genericWriteTo(0x51e93eabf5f0?, {0x1a97cb0?, 0x51e93f00a0c0?})
      	/usr/local/go/src/os/file.go:295 +0x44
      os.(*File).WriteTo(0x51e93eabf5f0, {0x1a97cb0, 0x51e93f00a0c0})
      	/usr/local/go/src/os/file.go:273 +0x9c
      io.copyBuffer({0x1a97cb0, 0x51e93f00a0c0}, {0x1a971d0, 0x51e93eabf5f0}, {0x0, 0x0, 0x0})
      	/usr/local/go/src/io/io.go:411 +0x98
      io.Copy(...)
      	/usr/local/go/src/io/io.go:388
      os/exec.(*Cmd).writerDescriptor.func1()
      	/usr/local/go/src/os/exec/exec.go:613 +0x40
      os/exec.(*Cmd).Start.func2(0x51e93ed641a0?)
      	/usr/local/go/src/os/exec/exec.go:768 +0x30
      created by os/exec.(*Cmd).Start in goroutine 759
      	/usr/local/go/src/os/exec/exec.go:767 +0x6d8

      goroutine 943 [select, 1 minutes]:
      os/exec.(*Cmd).watchCtx(0x51e93ed65d40, 0x51e93effe700)
      	/usr/local/go/src/os/exec/exec.go:808 +0x74
      created by os/exec.(*Cmd).Start in goroutine 759
      	/usr/local/go/src/os/exec/exec.go:794 +0x6ac
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	100.056s
      FAIL
  - command: go test -count=1 -timeout 100s -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/m3-stop.json -run TestAStopAtTheLimit ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestAStopAtTheLimit (0.00s)
          --- FAIL: TestAStopAtTheLimit/crew_stop (3.26s)
              crewlimit_test.go:276: the limit stays although nothing waits
          --- FAIL: TestAStopAtTheLimit/x (0.40s)
              crewlimit_test.go:273: crewmate = {ID:bfc-jbf6/T-1 Plan:01MAWMM8NQJBF6JM24E7KCJ6P4 ShortID:bfc-jbf6 Title:Payments Task:T-1 Text:Add the client. State:queued StoppedBy:<nil> Wait:0x3cd1bbab5bf0 Model:<nil> Start:2026-12-27 20:56:16 +0000 UTC End:2026-12-27 20:56:16 +0000 UTC LastActivity:2026-12-27 20:56:16 +0000 UTC Quiet:false LastReport:0x3cd1bb87b7a0 Report:<nil> Cost:{Spent:0 Limit:<nil> Allow:<nil>} LastEntry:<nil>}, want paused
              crewlimit_test.go:276: the limit stays although nothing waits
          --- FAIL: TestAStopAtTheLimit/run_stop (0.39s)
              crewlimit_test.go:273: crewmate = {ID:bfc-jbf6/T-1 Plan:01MAWMM8NQJBF6JM24E7KCJ6P4 ShortID:bfc-jbf6 Title:Payments Task:T-1 Text:Add the client. State:queued StoppedBy:<nil> Wait:0x3cd1bbc0a840 Model:<nil> Start:2026-12-27 20:56:16 +0000 UTC End:2026-12-27 20:56:17 +0000 UTC LastActivity:2026-12-27 20:56:17 +0000 UTC Quiet:false LastReport:0x3cd1bb87b2d0 Report:<nil> Cost:{Spent:0 Limit:<nil> Allow:<nil>} LastEntry:<nil>}, want paused
              crewlimit_test.go:276: the limit stays although nothing waits
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	4.115s
      FAIL
  - command: go test -count=1 -timeout 100s -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/m3-spend.json -run TestUsedUpCredits ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestUsedUpCreditsStopACrewmate (3.50s)
          crewlimit_test.go:290: crewmate = {ID:bfc-as14/T-1 Plan:01MAWMMWKPAS14GY16FGRVAS8M ShortID:bfc-as14 Title:Payments Task:T-1 Text:Add the client. State:queued StoppedBy:<nil> Wait:0x345c76c603c0 Model:<nil> Start:2026-12-27 20:56:36 +0000 UTC End:<nil> LastActivity:2026-12-27 20:56:37 +0000 UTC Quiet:false LastReport:<nil> Report:<nil> Cost:{Spent:0 Limit:<nil> Allow:<nil>} LastEntry:<nil>}
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	3.555s
      FAIL
  - command: go test -count=1 -timeout 100s -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/m3-question.json -run TestAQuestionWaitsAtTheLimit ./cmd/bfc
    result: failed
    rejects: true
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t4.978s"
  - command: go test -count=1 -timeout 100s -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/m3-steps.json -run TestTheStepsOfTheRunner ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestTheStepsOfTheRunnerWaitAtTheLimit (6.54s)
          crewlimit_test.go:431: review: rounds = ["1:failed" "1:failed"], want []
          crewlimit_test.go:431: fix: rounds = ["1:failed" "1:failed" "1:blocking"], want ["1:blocking"]
          crewlimit_test.go:431: pr: rounds = ["1:failed" "1:failed" "1:blocking" "2:pass"], want ["1:blocking" "2:pass"]
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	6.605s
      FAIL
  - command: go test -count=1 -timeout 100s -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/m3-fails.json -run TestAResumeThatFails ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      Error: bfc crew resume: bfc-5bd5 did not start and waits as before: starting the runner: fork/exec /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/tmp/TestAResumeThatFails3169538229/003/repo/gone: no such file or directory
      --- FAIL: TestAResumeThatFails (3.21s)
          crewlimit_test.go:488: the mark is {Since:0001-01-01 00:00:00 +0000 UTC Reset:<nil> Waiting:[]}, was {Since:2026-12-27 20:57:40.748124109 +0000 UTC Reset:2026-12-27 21:57:40 +0000 UTC Waiting:[{ID:bfc-5bd5/T-1 At:2026-12-27 20:57:40.748124109 +0000 UTC}]}
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	3.274s
      FAIL
  - command: go test -count=1 -timeout 100s -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/m3-limited.json -run TestLimitedIsOnly ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestLimitedIsOnlyARefusal (0.00s)
          crewlimit_test.go:496: another end counts as a refusal
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	0.057s
      FAIL
  - command: go test -count=1 -overlay /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/m3-i.json -run TestTheLimitIsOne ./internal/core
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestTheLimitIsOneItemThatWaits (0.00s)
          waitinglimit_test.go:19: got  The limit of the Claude subscription keeps a, b, c, d, e waiting; bfc crew resume starts it.
              want The limit of the Claude subscription keeps a, b, c and 2 more waiting; bfc crew resume starts it.
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/core	0.012s
      FAIL
  - command: go test -count=1 -timeout 100s -run TestAQuestionWaitsAtTheLimit ./cmd/bfc
    result: failed
    rejects: true
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t10.511s"
  - command: go test -count=1 ./internal/core ./internal/agent/... ./internal/tui ./internal/docscheck ./internal/config ./internal/doctor
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/core	0.030s
      ?   	github.com/admSla99/BeforeCode/internal/agent	[no test files]
      ok  	github.com/admSla99/BeforeCode/internal/agent/claude	9.990s
      ok  	github.com/admSla99/BeforeCode/internal/tui	20.301s
      ok  	github.com/admSla99/BeforeCode/internal/docscheck	0.015s
      ok  	github.com/admSla99/BeforeCode/internal/config	0.015s
      ok  	github.com/admSla99/BeforeCode/internal/doctor	0.821s
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: env TMPDIR=/tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/tmp T=110s /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/t.sh TestWhatTheLimit TestACrewmateWaitsAtTheLimit TestAResumeInTheSameRun TestAStopAtTheLimit TestUsedUpCredits 'TestAQuestionWaitsAtTheLimit|TestLimitedIsOnly' TestTheStepsOfTheRunner TestAResumeThatFails
    result: passed
    rejects: false
    output: |-
      == TestWhatTheLimit: 1 pass, 0 fail, exit 0
      == TestACrewmateWaitsAtTheLimit: 1 pass, 0 fail, exit 0
      == TestAResumeInTheSameRun: 1 pass, 0 fail, exit 0
      == TestAStopAtTheLimit: 4 pass, 0 fail, exit 0
      == TestUsedUpCredits: 1 pass, 0 fail, exit 0
      == TestAQuestionWaitsAtTheLimit|TestLimitedIsOnly: 2 pass, 0 fail, exit 0
      == TestTheStepsOfTheRunner: 1 pass, 0 fail, exit 0
      == TestAResumeThatFails: 1 pass, 0 fail, exit 0
  - command: cat /tmp/claude-1001/-home-ubuntu--t3-worktrees-BeforeCode-bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/f800ab01-ed22-49b3-9647-d6db37d485f2/scratchpad/reg.txt
    result: passed
    rejects: false
    output: |-
      == part: 164 pass, 0 fail, exit 0
      == part: 167 pass, 0 fail, exit 0
      == part: 181 pass, 0 fail, exit 0
  - command: go test -count=1 -timeout 50s -run TestAQuestionWaitsAtTheLimit ./cmd/bfc
    result: passed
    rejects: true
    output: |-
      panic: test timed out after 50s
      	running tests:
      		TestAQuestionWaitsAtTheLimit (50s)

      goroutine 7819 [running]:
      testing.(*M).startAlarm.func1()
      	/usr/local/go/src/testing/testing.go:2961 +0x2c4
      created by time.goFunc
      	/usr/local/go/src/time/sleep.go:182 +0x38

      goroutine 1 [chan receive]:
      testing.tRunner.func1()
      	/usr/local/go/src/testing/testing.go:2144 +0x378
      testing.tRunner(0x7fc18a266908, 0x7fc18a7118c8)
      	/usr/local/go/src/testing/testing.go:2201 +0x100
      testing.runTests({0xc41377, 0x1e}, {0xc530ae, 0x26}, 0x7fc18a4aa900, {0x1bc8ec0, 0x2fd, 0x2fd}, {0xc1?, 0x0?, ...})
      	/usr/local/go/src/testing/testing.go:2742 +0x400
      testing.(*M).Run(0x7fc18a315b80)
      	/usr/local/go/src/testing/testing.go:2602 +0x578
      github.com/admSla99/BeforeCode/cmd/bfc.TestMain(0x7fc18a315b80)
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/init_test.go:63 +0x4b4
      main.main()
      	_testmain.go:1578 +0x88

      goroutine 9 [sleep]:
      time.Sleep(0x2faf080)
      	/usr/local/go/src/runtime/time.go:368 +0x150
      github.com/admSla99/BeforeCode/cmd/bfc.questionRepo.becomes({_, {_, _}, {_, _}, {_, _}, {_, _}}, {_, ...}, ...)
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/crewquestion_test.go:111 +0xbc
      github.com/admSla99/BeforeCode/cmd/bfc.TestAQuestionWaitsAtTheLimit(0x7fc18a266fc8)
      	/home/ubuntu/.t3/worktrees/BeforeCode/bfc-8dfc-crewmates-by-r-4c48f7f84bfbe0aa/cmd/bfc/crewlimit_test.go:318 +0x194
      testing.tRunner(0x7fc18a266fc8, 0x1aa33a0)
      	/usr/local/go/src/testing/testing.go:2195 +0xc4
      created by testing.(*T).Run in goroutine 1
      	/usr/local/go/src/testing/testing.go:2260 +0x3b8
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	50.060s
      FAIL
---

Changed:
- The adapter names the cause of a refusal (`agent.LimitError`), from the last top-level `rate_limit_event`.
- `.git/beforecode/run/limit.json` is the mark of the clone (`cmd/bfc/crewlimit.go`). Tasks, questions, the Change review, its fix session and the session for the pull request wait at it and keep everything. Nothing new starts before the reset.
- `bfc crew resume` (a person only) starts everything that waited. The Inbox, `bfc work`, `bfc prime`, `bfc crew status` and the TUI name the limit once.
- Used up credits and spending caps stop a Crewmate (`stopped_by: spend`).
- ADR 0061 has the decisions; `internal/agent/claude/testdata/README.md` says that a refusal was not seen.

Acceptance criteria: AC-8, AC-9, AC-10, AC-11, AC-14. AC-15 in part (`bfc inbox`).

Tests: 512 related tests of cmd/bfc and the packages core, agent, tui, config, doctor and docscheck pass. Each new test failed once against broken code. Two readings with --rejects say "failed": there the broken code was not reached (local time equals UTC here; the question runs in a binary of its own). Later readings with another break, and with the overlay in that binary too, failed as they should.

Left: auto resume, `--words` for the First mate and the vocabulary (T-4), the app (T-5).

Questions: none.
