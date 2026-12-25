---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-25T14:13:34Z
agent: claude-code
task: T-3
done: true
checks:
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-32.json ./cmd/bfc -run TestSpawnRefuses
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestSpawnRefuses (9.09s)
          crewquestion_test.go:274: spawn ["--goal" "x\ny" "--words" "x"]: <nil>, want an error with "one line"
              crew-25s6
          crewquestion_test.go:274: spawn ["--goal" "x\ny" "--words" "x"] made ["crew-25s6"]
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	9.555s
      FAIL
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-31.json ./cmd/bfc -run TestAQuestionIsAnsweredWithoutAPlan
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestAQuestionIsAnsweredWithoutAPlan (17.46s)
          crewquestion_test.go:231: the worktree is still there: <nil>
          crewquestion_test.go:235: git still knows worktree C:/Users/Adam/AppData/Local/Temp/bfc-cmd-test4222101358/worktrees/work-52db2971/crew/crew-fvvk
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	17.699s
      FAIL
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-30.json ./cmd/bfc -run TestAQuestionIsAnsweredWithoutAPlan
    result: failed
    rejects: true
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t17.682s"
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-35.json ./cmd/bfc -run TestAQuestionWithoutAReportIsStuck
    result: passed
    rejects: true
    output: |-
      # github.com/admSla99/BeforeCode/cmd/bfc [github.com/admSla99/BeforeCode/cmd/bfc.test]
      C:\Users\Adam\AppData\Local\Temp\claude\ea62b5a4b89f6904\3181abcc-dd1a-4efc-a956-4c298d91e5d3\scratchpad\mutT-35.go:172:2: declared and not used: sentBack
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc [build failed]
      FAIL
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-33.json ./cmd/bfc -run TestSpawnRefuses
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestSpawnRefuses (10.66s)
          crewquestion_test.go:277: spawn ["--goal" "x" "--words" "x"]: <nil>, want an error with "max_cost"
              crew-78eb
          crewquestion_test.go:277: spawn ["--goal" "x" "--words" "x"] made ["crew-78eb"]
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	10.951s
      FAIL
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-34.json ./cmd/bfc -run TestTheReportOfAQuestion
    result: passed
    rejects: true
    output: "        \n        ## Not checked\n        none Options:[] Recommended: NoChecks: Sure:high Claim:crew-mz9d At:2026-12-25 14:01:13.1597627 +0000 UTC} {ID:01MAPR2Y9W5PAY0YTYP4MV04P3 Kind:answer By: Text:It does.\n        \n        ## Evidence\n        x Options:[] Recommended: NoChecks: Sure:high Claim:crew-mz9d At:2026-12-25 14:01:13.2764915 +0000 UTC} {ID:01MAPR2YDHATB1905HR6441H1W Kind:answer By: Text:It does. See ## Evidence and ## Not checked. Options:[] Recommended: NoChecks: Sure:high Claim:crew-mz9d At:2026-12-25 14:01:13.3937567 +0000 UTC} {ID:01MAPR2YH1SQ3JX7J16KF6S6X6 Kind:answer By: Text:It does. Options:[] Recommended: NoChecks: Sure: Claim:crew-mz9d At:2026-12-25 14:01:13.5052219 +0000 UTC} {ID:01MAPR2YM6RV5RERH4NVQ8R935 Kind:answer By: Text:## Evidence\n        x\n        ## Not checked\n        none Options:[] Recommended: NoChecks: Sure:high Claim:crew-mz9d At:2026-12-25 14:01:13.6068606 +0000 UTC}]\n    crewquestion_test.go:336: reports = [{ID:01MAPR2XZ5SXF04HEN8P9TQEKV Kind:answer By: Text:It does.\n        \n        ## Evidence\n        x.go:1\n        \n        ## Not checked\n        none Options:[] Recommended: NoChecks: Sure: Claim:crew-mz9d At:2026-12-25 14:01:12.9336127 +0000 UTC} {ID:01MAPR2Y2PR6SW2PJVXFSKZ2VM Kind:answer By: Text:It does.\n        \n        ## Evidence\n        x.go:1\n        \n        ## Not checked\n        none Options:[] Recommended: NoChecks: Sure:very Claim:crew-mz9d At:2026-12-25 14:01:13.0461752 +0000 UTC} {ID:01MAPR2Y67VBZ8X4BY2JWA013M Kind:answer By: Text:It does.\n        \n        ## Not checked\n        none Options:[] Recommended: NoChecks: Sure:high Claim:crew-mz9d At:2026-12-25 14:01:13.1597627 +0000 UTC} {ID:01MAPR2Y9W5PAY0YTYP4MV04P3 Kind:answer By: Text:It does.\n        \n        ## Evidence\n        x Options:[] Recommended: NoChecks: Sure:high Claim:crew-mz9d At:2026-12-25 14:01:13.2764915 +0000 UTC} {ID:01MAPR2YDHATB1905HR6441H1W Kind:answer By: Text:It does. See ## Evidence and ## Not checked. Options:[] Recommended: NoChecks: Sure:high Claim:crew-mz9d At:2026-12-25 14:01:13.3937567 +0000 UTC} {ID:01MAPR2YH1SQ3JX7J16KF6S6X6 Kind:answer By: Text:It does. Options:[] Recommended: NoChecks: Sure: Claim:crew-mz9d At:2026-12-25 14:01:13.5052219 +0000 UTC} {ID:01MAPR2YM6RV5RERH4NVQ8R935 Kind:answer By: Text:## Evidence\n        x\n        ## Not checked\n        none Options:[] Recommended: NoChecks: Sure:high Claim:crew-mz9d At:2026-12-25 14:01:13.6068606 +0000 UTC} {ID:01MAPR2YSMYC35DBZEZWAQCJAS Kind:stuck By: Text:No access. Options:[] Recommended: NoChecks: Sure: Claim:crew-mz9d At:2026-12-25 14:01:13.7807274 +0000 UTC} {ID:01MAPR2YWKPREVVG5WE0V7EZ4Q Kind:answer By: Text:It does.\n        \n        ## Evidence\n        x.go:1\n        \n        ## Not checked\n        none Options:[] Recommended: NoChecks: Sure:low Claim:crew-mz9d At:2026-12-25 14:01:13.8757548 +0000 UTC}]\nFAIL\nFAIL\tgithub.com/admSla99/BeforeCode/cmd/bfc\t6.685s\nFAIL"
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-37.json ./cmd/bfc -run TestTheCostLimitOfAQuestion
    result: failed
    rejects: true
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t8.570s"
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-38.json ./cmd/bfc -run TestWhereAQuestionStarts
    result: failed
    rejects: true
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t8.628s"
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-39.json ./cmd/bfc -run TestAnOldAnswerClosesByItself
    result: passed
    rejects: true
    output: |2-
          crewquestion_test.go:604: the worktree of the interrupted one is there: false, want true
          crewquestion_test.go:612: the worktree of the stuck one is there: false, want true
          crewquestion_test.go:612: the worktree of the stopped one is there: false, want true
          crewquestion_test.go:612: the worktree of the interrupted one is there: false, want true
          crewquestion_test.go:621: bfc doctor does not name the worktree that is left:
              ok    git version: git version 2.54.0.windows.1 (needs 2.38)
              ok    repository: C:/Users/Adam/AppData/Local/Temp/TestAnOldAnswerClosesByItself4249965112/001/repo
              ok    config: .beforecode/config.yaml is valid; local mode
              ok    plans ref: refs/beforecode/plans at c438e5f
              skip  fetch refspec: local mode: plans are not shared
              skip  remote: local mode: plans are not shared
              ok    objects: all present
              skip  in sync: local mode: plans are not shared
              ok    format-version: 2
              ok    index: readable and current
              ok    event files: 4 valid
              ok    check files: 0 readable
              ok    handoff files: 0 readable
              ok    plans: 1 valid
              ok    worktrees: none to remove
              ok    questions: no unfinished crewmate for a question and no worktree without one
              ok    skipped events: none
              ok    short IDs: unique
              ok    skills: .beforecode/skills: answer-thread, firstmate, grill-intent, implement-task, plan-check, write-plan
              ok    claude: claude is C:\Users\Adam\.local\bin\claude.exe
              skip  claude models: claude.models is not set in .beforecode/config.yaml; bfc names no model
              ok    roles: the settings of the roles are valid
              skip  gh: the plan check is neither required nor automatic, and done.on_merge is not auto (check and done in .beforecode/config.yaml)
              skip  claude hook: no .claude/settings.json; bfc setup claude sets up Claude Code
              skip  claude shell hook: no .claude/settings.json; bfc setup claude sets up Claude Code
              skip  claude Gates: no .claude/settings.json; bfc setup claude sets up Claude Code
              skip  claude skill: no .claude/skills/beforecode/SKILL.md; bfc setup claude writes it
              ok    old plan check workflow: none
              skip  Desktop app's bfc: no Desktop app has recorded its bfc in C:\Users\Adam\AppData\Local\Temp\bfc-test-no-config-dir\bfc\desktop.json
          crewquestion_test.go:624: the worktree that is left: []
          crewquestion_test.go:627: the worktree of the stopped one is there: false, want true
          crewquestion_test.go:627: the worktree of the interrupted one is there: false, want true
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	6.994s
      FAIL
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-310.json ./cmd/bfc -run TestAnOldAnswerClosesByItself
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestAnOldAnswerClosesByItself (5.95s)
          crewquestion_test.go:601: bfc sync:
              Error: sync is off in .beforecode/config.yaml (local mode); plans stay in this clone. Use --remote to sync anyway
          crewquestion_test.go:604: the worktree of the old one is there: true, want false
          crewquestion_test.go:609: two days later: ["closed crew-6x48 after 7 days without activity; bfc crew show crew-6x48 has its reports." "closed crew-zj6j after 7 days without activity; bfc crew show crew-zj6j has its reports."]
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	6.103s
      FAIL
  - command: go test -count=1 -overlay C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-36.json ./cmd/bfc -run TestWordsAndAStopForAQuestion
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestWordsAndAStopForAQuestion (187.76s)
          crewquestion_test.go:393: the command two did not begin
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	187.990s
      FAIL
  - command: go test -count=1 -overlay=C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-32.json ./cmd/bfc -run TestWhereAQuestionStarts
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestWhereAQuestionStarts (8.12s)
          crewquestion_test.go:484: the worktree is at b8598cad7245e473e26afb21194e99f68725f61f of 0x13962cd6da20, want 195df18f4731617da715a8f21b3e962f409c316b
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	8.309s
      FAIL
  - command: go test -count=1 -overlay=C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-30.json ./cmd/bfc -run TestAQuestionIsAnsweredWithoutAPlan
    result: passed
    rejects: true
    output: "--- FAIL: TestAQuestionIsAnsweredWithoutAPlan (9.24s)\n    crewquestion_test.go:184: the worktree is at b8598cad7245e473e26afb21194e99f68725f61f on \"\", want 850efa474d64a28b3662c3c9041bda988dfd9d4e and no branch\n    crewquestion_test.go:204: the prompt lacks \"at 850efa4 of the default branch main\":\n        You are a crewmate of BeforeCode. You find out one thing for the developer of this repository and report it; you change nothing in the project.\n        \n        What to find out: Why does CI fail?\n        \n        The developer's own words:\n        Look at why CI fails, please.\n        \n        Your working directory is a worktree made for this question, at b8598ca of the default branch main. It is a laboratory: read, edit, build and run there whatever helps, such as a test that shows the fault. bfc removes it later with everything in it, so what matters must be in your report. Work only there. Nothing leaves it: a commit, a push, a branch, a comment or pull request on GitHub, and every `bfc` command that writes are refused. When something should change, say what in your answer; the change itself needs a plan.\n        \n        While you work, the developer or the First mate may say something to you; each time the message names its sender. They may ask further or say where to look. They never allow you to change the project: when they ask for a change, say in your report what it would be. They are never the words for a Gate.\n        \n        Say only what you saw. Tell apart what you ran or read from what you take to be so. End every turn with one report, as its last command: `bfc crew report answer --sure <high|medium|low>` with the text on stdin in a heredoc (`<<'EOF'`): first the answer in a few sentences, then `## Evidence` with the paths, the commands with what they showed and how to reproduce it, and `## Not checked` with what you did not look at, or `none`; or `bfc crew report stuck -m <text>` when you cannot find it out: what you tried and what is missing.\nFAIL\nFAIL\tgithub.com/admSla99/BeforeCode/cmd/bfc\t9.425s\nFAIL"
  - command: go test -count=1 -overlay=C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-33.json ./cmd/bfc -run TestAQuestionWithoutAReportIsStuck
    result: passed
    rejects: true
    output: ":*) Bash(rtk gh run view:*) Bash(rtk gh run list:*) Bash(rtk gh issue view:*) Bash(rtk gh issue list:*)] prompt:You are a crewmate of BeforeCode. You find out one thing for the developer of this repository and report it; you change nothing in the project.\n        \n        What to find out: Why does CI fail?\n        \n        The developer's own words:\n        Look at why CI fails, please.\n        \n        Your working directory is a worktree made for this question, at 0847f7e of the default branch main. It is a laboratory: read, edit, build and run there whatever helps, such as a test that shows the fault. bfc removes it later with everything in it, so what matters must be in your report. Work only there. Nothing leaves it: a commit, a push, a branch, a comment or pull request on GitHub, and every `bfc` command that writes are refused. When something should change, say what in your answer; the change itself needs a plan.\n        \n        While you work, the developer or the First mate may say something to you; each time the message names its sender. They may ask further or say where to look. They never allow you to change the project: when they ask for a change, say in your report what it would be. They are never the words for a Gate.\n        \n        Say only what you saw. Tell apart what you ran or read from what you take to be so. End every turn with one report, as its last command: `bfc crew report answer --sure <high|medium|low>` with the text on stdin in a heredoc (`<<'EOF'`): first the answer in a few sentences, then `## Evidence` with the paths, the commands with what they showed and how to reproduce it, and `## Not checked` with what you did not look at, or `none`; or `bfc crew report stuck -m <text>` when you cannot find it out: what you tried and what is missing.}], want the first sent back once\n    crewquestion_test.go:366: the third session = {dir:C:\\Users\\Adam\\AppData\\Local\\Temp\\bfc-cmd-test1769843877\\worktrees\\work-42408464\\crew\\crew-eawf opts:[-p --input-format stream-json --replay-user-messages --output-format stream-json --verbose --strict-mcp-config --resume af62e7a3-81bf-4feb-8823-550215fc2f29 --model haiku --effort medium --permission-mode acceptEdits --tools Bash Read Edit Write Grep Glob --allowedTools Bash(bfc prime:*) Bash(bfc show:*) Bash(bfc list:*) Bash(bfc search:*) Bash(bfc inbox:*) Bash(bfc work:*) Bash(bfc ready:*) Bash(bfc usage:*) Bash(bfc run status:*) Bash(bfc crew status:*) Bash(bfc crew log:*) Bash(bfc crew show:*) Bash(bfc crew report:*) Bash(bfc check find:*) Bash(bfc worktree list:*) Bash(bfc version:*) Bash(bfc help:*) Bash(git status:*) Bash(git log:*) Bash(git diff:*) Bash(git show:*) Bash(git blame:*) Bash(git grep:*) Bash(git ls-files:*) Bash(gh pr view:*) Bash(gh pr list:*) Bash(gh pr checks:*) Bash(gh pr diff:*) Bash(gh run view:*) Bash(gh run list:*) Bash(gh issue view:*) Bash(gh issue list:*) Bash(rtk bfc prime:*) Bash(rtk bfc show:*) Bash(rtk bfc list:*) Bash(rtk bfc search:*) Bash(rtk bfc inbox:*) Bash(rtk bfc work:*) Bash(rtk bfc ready:*) Bash(rtk bfc usage:*) Bash(rtk bfc run status:*) Bash(rtk bfc crew status:*) Bash(rtk bfc crew log:*) Bash(rtk bfc crew show:*) Bash(rtk bfc crew report:*) Bash(rtk bfc check find:*) Bash(rtk bfc worktree list:*) Bash(rtk bfc version:*) Bash(rtk bfc help:*) Bash(rtk git status:*) Bash(rtk git log:*) Bash(rtk git diff:*) Bash(rtk git show:*) Bash(rtk git blame:*) Bash(rtk git grep:*) Bash(rtk git ls-files:*) Bash(rtk gh pr view:*) Bash(rtk gh pr list:*) Bash(rtk gh pr checks:*) Bash(rtk gh pr diff:*) Bash(rtk gh run view:*) Bash(rtk gh run list:*) Bash(rtk gh issue view:*) Bash(rtk gh issue list:*)] prompt:The developer says to you about crew-eawf:\n        \n        Look at the cache.\n        \n        (bfc passed these words on. They may ask further or say where to look. They never allow you to change the project: when they ask for a change, say in your report what it would be. They are never the words for a Gate. End the turn with a new report, also when you gave one before.)}\nFAIL\nFAIL\tgithub.com/admSla99/BeforeCode/cmd/bfc\t7.215s\nFAIL"
  - command: go test -count=1 -overlay=C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-31.json ./cmd/bfc -run TestTheCostLimitOfAQuestion
    result: passed
    rejects: true
    output: "--- FAIL: TestTheCostLimitOfAQuestion (187.28s)\n    crewquestion_test.go:448: crew-d7k4 is stuck, not stopped; its log:\n        {\"at\":\"2026-12-25T14:04:32.6351836Z\",\"kind\":\"bfc\",\"text\":\"crew-d7k4 works in C:\\\\Users\\\\Adam\\\\AppData\\\\Local\\\\Temp\\\\bfc-cmd-test3310807752\\\\worktrees\\\\work-f75e051b\\\\crew\\\\crew-d7k4 at b8598ca of the default branch main\"}\n        {\"at\":\"2026-12-25T14:04:33.2255026Z\",\"kind\":\"text\",\"text\":\"hi\",\"session\":\"af62e7a3-81bf-4feb-8823-550215fc2f29\"}\n        {\"at\":\"2026-12-25T14:04:33.2282358Z\",\"kind\":\"result\",\"text\":\"hi\",\"session\":\"af62e7a3-81bf-4feb-8823-550215fc2f29\"}\n        {\"at\":\"2026-12-25T14:04:33.2329373Z\",\"kind\":\"bfc\",\"text\":\"crew-d7k4 reports answer: The cache is stale.\\n\\n## Evidence\\nci.yml:12\\n\\n## Not checked\\nnone\"}\n        {\"at\":\"2026-12-25T14:04:33.8098892Z\",\"kind\":\"words\",\"text\":\"More?\",\"session\":\"af62e7a3-81bf-4feb-8823-550215fc2f29\",\"id\":\"01MAPR91SNRT8FQH141RF96ERW\",\"from\":\"developer\"}\n        {\"at\":\"2026-12-25T14:04:33.8098892Z\",\"kind\":\"text\",\"text\":\"hi\",\"session\":\"af62e7a3-81bf-4feb-8823-550215fc2f29\"}\n        {\"at\":\"2026-12-25T14:04:33.8162166Z\",\"kind\":\"error\",\"text\":\"the turn reached its cost limit: Reached maximum budget ($0.055093)\",\"session\":\"af62e7a3-81bf-4feb-8823-550215fc2f29\"}\n        \n        crew-d7k4 works in C:\\Users\\Adam\\AppData\\Local\\Temp\\bfc-cmd-test3310807752\\worktrees\\work-f75e051b\\crew\\crew-d7k4 at b8598ca of the default branch main\n        crew-d7k4 reports answer: The cache is stale.\n        \n        ## Evidence\n        ci.yml:12\n        \n        ## Not checked\n        none\nFAIL\nFAIL\tgithub.com/admSla99/BeforeCode/cmd/bfc\t187.452s\nFAIL"
  - command: go test -count=3 ./cmd/bfc -run 'Question$|AQuestion|SpawnRefuses|OldAnswer'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t242.061s"
  - command: go test -count=1 ./cmd/bfc -run 'Crew|Steer|Stuck|Words|Report|Limit|BrokenPersonal|TestAgentPresets|Role|Hook|Session'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t309.528s"
  - command: go test -count=1 ./cmd/bfc -run 'TestRun|Sync|TUI|Usage|TestDoctor|Worktree|TestInit|Prime|Setup|Docs'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t335.282s"
---

A crewmate answers a question without a plan: spawn, show, close, the report answer, and words, stop and limit as for a Task.

## Changed
cmd/bfc/crewquestion.go (record, states, status, spawn, show, close, the closing after 7 days, doctor), crewwork.go (the process of a turn: fetch, worktree, session, end), crew.go, crewsteer.go, crewcost.go, crewwords.go, crewreport.go (IDs crew-xxxx for the pair crew/ID), usagelog.go (crewmate), sync.go and tui.go (closing), docs/design.md (JSON), ADR 0060.

## Acceptance criteria
- AC-1 to AC-6, AC-13, AC-16: crewquestion_test.go
- AC-7: no agent but the First mate runs spawn and close, nobody but a person allow; the words of the First mate in T-4
- AC-9: bfc usage has the role crewmate. It prints the roles without a flag; there is no --by, and none was added
- AC-10 to AC-12 for a question: TestTheCostLimitOfAQuestion

## Tests
See the readings. Two mutation runs were repeated: the first time the built bfc of the test did not have the change (three passed for that reason, one was a build failure).

## Left
none

## Questions
none
