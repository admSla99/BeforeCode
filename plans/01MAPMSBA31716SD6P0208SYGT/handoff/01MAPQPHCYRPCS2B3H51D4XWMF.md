---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-25T13:54:26Z
agent: claude-code
task: T-2
done: true
checks:
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-20.json ./internal/shellgate -run TestShips
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestShips (0.00s)
          ships_test.go:23: "git commit -m x": <nil>, want it refused
          ships_test.go:23: "git -C . commit -m x": <nil>, want it refused
          ships_test.go:23: "git add -A && git commit -qm x": <nil>, want it refused
          ships_test.go:23: "bash -c 'git commit -m x'": <nil>, want it refused
          ships_test.go:23: "rtk git commit -m x": <nil>, want it refused
          ships_test.go:23: "GIT_DIR=x git commit": <nil>, want it refused
          ships_test.go:23: "bfc evidence run -- git commit -m x": <nil>, want it refused
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/shellgate	0.345s
      FAIL
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-21.json ./internal/config -run TestTheRoleOfACrewmateNeedsVersion13
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestTheRoleOfACrewmateNeedsVersion13 (0.00s)
          roles_test.go:233: version 12: <nil>
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/config	0.372s
      FAIL
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-22.json ./internal/config -run 'TestRender|TestParse'
    result: passed
    rejects: true
    output: "        approval:\n          # Approvals by people other than the plan author needed before a plan is approved.\n          # 0: the plan author may approve their own plan (self-approval).\n          required_approvals: 0\n        \n        sync:\n          # false: plans stay in this clone and are never pushed (bfc init --local).\n          enabled: false\n        \n        claude:\n          # The command that starts Claude Code: a name on PATH or an absolute path.\n          command: claude\n          # false: the PreToolUse hook allows edits without an approved plan.\n          enforce: true\n--- FAIL: TestRenderWritesTheCurrentVersion (0.00s)\n    config_test.go:246: rendered file has no \"version: 13\\n\":\n        # BeforeCode configuration. Change it through a pull request.\n        version: 12\n        \n        approval:\n          # Approvals by people other than the plan author needed before a plan is approved.\n          # 0: the plan author may approve their own plan (self-approval).\n          required_approvals: 1\n        \n        sync:\n          # false: plans stay in this clone and are never pushed (bfc init --local).\n          enabled: true\n          # The git remote that receives refs/beforecode/plans. Only when enabled.\n          remote: origin\n          # Seconds between background syncs while the TUI is open (5 to 3600).\n          interval: 15\n        \n        claude:\n          # The command that starts Claude Code: a name on PATH or an absolute path.\n          command: claude\n          # false: the PreToolUse hook allows edits without an approved plan.\n          enforce: true\nFAIL\nFAIL\tgithub.com/admSla99/BeforeCode/internal/config\t0.372s\nFAIL"
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-25.json ./internal/store -run TestOnlyTheWorktreeOfAQuestionIsRemoved
    result: passed
    rejects: true
    output: |-
      # github.com/admSla99/BeforeCode/internal/store
      C:\Users\Adam\AppData\Local\Temp\claude\ea62b5a4b89f6904\3181abcc-dd1a-4efc-a956-4c298d91e5d3\scratchpad\mutT-25.go:98:2: declared and not used: info
      FAIL	github.com/admSla99/BeforeCode/internal/store [build failed]
      FAIL
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-24.json ./internal/store -run TestTheWorktreeOfAQuestion
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestTheWorktreeOfAQuestion (1.07s)
          crewworktree_test.go:60: branches = "+ crew-ab12\n* main\n+ plan--T-1\n+ plan--review", want "* main\n+ plan--T-1\n+ plan--review"
          crewworktree_test.go:63: HEAD is on refs/heads/crew-ab12
          crewworktree_test.go:108: branches = "crew-ab12\n* main\n+ plan--T-1\n+ plan--review", want "* main\n+ plan--T-1\n+ plan--review"
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/store	1.481s
      FAIL
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-26.json ./internal/store -run TestOnlyTheWorktreeOfAQuestionIsRemoved
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestOnlyTheWorktreeOfAQuestionIsRemoved (1.62s)
          crewworktree_test.go:126: RemoveCrewWorktree("bfc-7k2m/T-1") is no error
          crewworktree_test.go:129: AddCrewWorktree("bfc-7k2m/T-1") is no error
          crewworktree_test.go:126: RemoveCrewWorktree("T-1") is no error
          crewworktree_test.go:129: AddCrewWorktree("T-1") is no error
          crewworktree_test.go:126: RemoveCrewWorktree("crew-") is no error
          crewworktree_test.go:129: AddCrewWorktree("crew-") is no error
          crewworktree_test.go:126: RemoveCrewWorktree("crew-AB12") is no error
          crewworktree_test.go:129: AddCrewWorktree("crew-AB12") is no error
          crewworktree_test.go:126: RemoveCrewWorktree("crew-ab123") is no error
          crewworktree_test.go:129: AddCrewWorktree("crew-ab123") is no error
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/store	2.026s
      FAIL
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-23.json ./cmd/bfc -run TestInit
    result: passed
    rejects: true
    output: "--- FAIL: TestInitCreatesConfigTemplatesAndPlansRefWithoutCommitting (1.17s)\n    init_test.go:220: config.yaml is not version 13 without exempt paths:\n        # BeforeCode configuration. Change it through a pull request.\n        version: 12\n        \n        approval:\n          # Approvals by people other than the plan author needed before a plan is approved.\n          # 0: the plan author may approve their own plan (self-approval).\n          required_approvals: 1\n        \n        sync:\n          # false: plans stay in this clone and are never pushed (bfc init --local).\n          enabled: true\n          # The git remote that receives refs/beforecode/plans. Only when enabled.\n          remote: origin\n          # Seconds between background syncs while the TUI is open (5 to 3600).\n          interval: 15\n        \n        claude:\n          # The command that starts Claude Code: a name on PATH or an absolute path.\n          command: claude\n          # false: the PreToolUse hook allows edits without an approved plan.\n          enforce: true\nFAIL\nFAIL\tgithub.com/admSla99/BeforeCode/cmd/bfc\t2.042s\nFAIL"
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-27.json ./cmd/bfc -run TestNothingShipsFromAQuestion
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestNothingShipsFromAQuestion (7.62s)
          crewplace_test.go:42: "git commit -m x": "allow", "bfc hook shell: no rule refuses it"; want the denial of the question
          crewplace_test.go:42: "rtk git commit -m x": "allow", "bfc hook shell: no rule refuses it"; want the denial of the question
          crewplace_test.go:42: "git push origin HEAD:refs/heads/copy": "allow", "bfc hook shell: gate.allow permits it"; want the denial of the question
          crewplace_test.go:42: "rtk git push": "allow", "bfc hook shell: gate.allow permits it"; want the denial of the question
          crewplace_test.go:42: "git branch copy": "allow", "bfc hook shell: gate.allow permits it"; want the denial of the question
          crewplace_test.go:42: "git switch -c copy": "allow", "bfc hook shell: no rule refuses it"; want the denial of the question
          crewplace_test.go:42: "gh pr create --fill": "allow", "bfc hook shell: gate.allow permits it"; want the denial of the question
          crewplace_test.go:42: "rtk gh pr create --fill": "allow", "bfc hook shell: gate.allow permits it"; want the denial of the question
          crewplace_test.go:42: "npm publish": "allow", "bfc hook shell: gate.allow permits it"; want the denial of the question
          crewplace_test.go:42: "bfc new Copy": "allow", "bfc hook shell: no rule refuses it"; want the denial of the question
          crewplace_test.go:42: "bfc comment bfc-1qsr -m x": "allow", "bfc hook shell: no rule refuses it"; want the denial of the question
          crewplace_test.go:42: "rtk bfc claim bfc-1qsr": "allow", "bfc hook shell: no rule refuses it"; want the denial of the question
          crewplace_test.go:42: "bfc handoff bfc-1qsr T-1 -m x": "allow", "bfc hook shell: no rule refuses it"; want the denial of the question
          crewplace_test.go:42: "bfc crew allow crew-ab12": "allow", "bfc hook shell: no rule refuses it"; want the denial of the question
          crewplace_test.go:42: "bfc config set crewmate.max_cost 50": "allow", "bfc hook shell: no rule refuses it"; want the denial of the question
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	7.809s
      FAIL
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-28.json ./cmd/bfc -run TestAQuestionEditsOnlyInItsWorktree
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestAQuestionEditsOnlyInItsWorktree (8.01s)
          crewplace_test.go:76: an edit of C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test2862875580\worktrees\repo-ec9085be\crew\crew-ab12\main.go is denied: there is no Current plan: run bfc start <id> to work on a plan in its own branch, or bfc use <id> to set it without changing the branch; bfc prime says more
          crewplace_test.go:76: an edit of main.go is denied: there is no Current plan: run bfc start <id> to work on a plan in its own branch, or bfc use <id> to set it without changing the branch; bfc prime says more
          crewplace_test.go:76: an edit of C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test2862875580\worktrees\repo-ec9085be\crew\crew-ab12\sub\new.go is denied: there is no Current plan: run bfc start <id> to work on a plan in its own branch, or bfc use <id> to set it without changing the branch; bfc prime says more
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	8.159s
      FAIL
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-29.json ./cmd/bfc -run TestAQuestionEditsOnlyInItsWorktree
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestAQuestionEditsOnlyInItsWorktree (7.74s)
          crewplace_test.go:92: an edit in the developer's own worktree needs no plan
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	7.905s
      FAIL
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-210.json ./cmd/bfc -run TestDoctorNamesAWorktreeWithoutAQuestion
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestDoctorNamesAWorktreeWithoutAQuestion (5.78s)
          crewplace_test.go:117: bfc doctor:
              ok    git version: git version 2.54.0.windows.1 (needs 2.38)
              ok    repository: C:/Users/Adam/AppData/Local/Temp/TestDoctorNamesAWorktreeWithoutAQuestion1676056606/001/repo
              ok    config: .beforecode/config.yaml is valid; local mode
              ok    plans ref: refs/beforecode/plans at 572bf52
              skip  fetch refspec: local mode: plans are not shared
              skip  remote: local mode: plans are not shared
              ok    objects: all present
              skip  in sync: local mode: plans are not shared
              ok    format-version: 2
              ok    index: readable and current
              ok    event files: 3 valid
              ok    check files: 0 readable
              ok    handoff files: 0 readable
              ok    plans: 1 valid
              ok    worktrees: none to remove
              ok    questions: no unfinished crewmate for a question and no worktree without one
              ok    skipped events: none
              ok    short IDs: unique
              ok    skills: .beforecode/skills: answer-thread, firstmate, grill-intent, implement-task, plan-check, write-plan
              ok    claude: C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test1129832412\fixtures\fakeclaude.exe is C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test1129832412\fixtures\fakeclaude.exe
              FAIL  claude models: 2 of 2 models refused by C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test1129832412\fixtures\fakeclaude.exe
                    haiku: no answer
                    opus: no answer
                    fix: correct claude.models in .beforecode/config.yaml to models that C:\Users\Adam\AppData\Local\Temp\bfc-cmd-test1129832412\fixtures\fakeclaude.exe accepts (claude --model <name>)
              ok    roles: the settings of the roles are valid
              skip  gh: the plan check is neither required nor automatic, and done.on_merge is not auto (check and done in .beforecode/config.yaml)
              skip  claude hook: no .claude/settings.json; bfc setup claude sets up Claude Code
              skip  claude shell hook: no .claude/settings.json; bfc setup claude sets up Claude Code
              skip  claude Gates: no .claude/settings.json; bfc setup claude sets up Claude Code
              skip  claude skill: no .claude/skills/beforecode/SKILL.md; bfc setup claude writes it
              ok    old plan check workflow: none
              skip  Desktop app's bfc: no Desktop app has recorded its bfc in C:\Users\Adam\AppData\Local\Temp\bfc-test-no-config-dir\bfc\desktop.json
              Error: 1 check(s) failed
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	5.916s
      FAIL
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-20.json ./internal/store -run TestOnlyTheWorktreeOfAQuestionIsRemoved
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestOnlyTheWorktreeOfAQuestionIsRemoved (0.24s)
          crewworktree_test.go:141: a directory that is no worktree was removed
          crewworktree_test.go:145: C:/Users/Adam/AppData/Local/Temp/TestOnlyTheWorktreeOfAQuestionIsRemoved3595671734/002/001-9c63eb63/crew/crew-ab12 is gone: GetFileAttributesEx C:/Users/Adam/AppData/Local/Temp/TestOnlyTheWorktreeOfAQuestionIsRemoved3595671734/002/001-9c63eb63/crew/crew-ab12: The system cannot find the file specified.
      FAIL
      FAIL	github.com/admSla99/BeforeCode/internal/store	0.608s
      FAIL
  - command: go test -count=3 ./internal/shellgate ./internal/config ./internal/doctor
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/shellgate	0.415s
      ok  	github.com/admSla99/BeforeCode/internal/config	0.429s
      ok  	github.com/admSla99/BeforeCode/internal/doctor	3.859s
  - command: go test -count=3 ./internal/store -run Question
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/store\t10.562s"
  - command: go test -count=1 ./cmd/bfc -run 'Hook|TestDoctor|TestAgentPresets|Role|Config|Session'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t110.457s"
  - command: go test -count=3 ./cmd/bfc -run 'Question$|TestAQuestion|TestInit'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t111.918s"
---

The place of a crewmate for a question exists: a worktree without a branch, from which nothing ships.

## Changed
internal/store/crewworktree.go (add, list, remove by ID only), internal/shellgate/ships.go (the rule that gate.allow cannot lift), hook.go (edits without a plan only there), hookshell.go (mark crew/<ID>, questionBfc, questionTools), config version 13 with roles.crewmate, bfc doctor 'questions', docs and ADR 0003, 0036, 0042, 0060.

## Acceptance criteria
- AC-2, AC-3: the place and the refusals are covered by crewplace_test.go, ships_test.go, crewworktree_test.go; the run itself in T-3
- AC-9: version 13 covered by roles_test.go
- AC-16: bfc doctor names a worktree without a crewmate; the unfinished ones in T-3

## Tests
See the readings. One --rejects reading of TestOnlyTheWorktreeOfAQuestionIsRemoved was a build failure of my mutation; the one after it is the real failure.

## Left
none

## Questions
none
