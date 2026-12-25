---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-25T14:21:48Z
agent: claude-code
task: T-4
done: true
checks:
  - command: go test -count=1 -overlay=C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-40.json ./cmd/bfc -run TestTheFirstMateSpawnsOnlyInTheDevelopersWords
    result: passed
    rejects: true
    output: |-
      # github.com/admSla99/BeforeCode/cmd/bfc [github.com/admSla99/BeforeCode/cmd/bfc.test]
      C:\Users\Adam\AppData\Local\Temp\claude\ea62b5a4b89f6904\3181abcc-dd1a-4efc-a956-4c298d91e5d3\scratchpad\mutT-40.go:317:2: declared and not used: from
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc [build failed]
      FAIL
  - command: go test -count=1 -overlay=C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-41.json ./cmd/bfc -run TestTheFirstMateSpawnsOnlyInTheDevelopersWords
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestTheFirstMateSpawnsOnlyInTheDevelopersWords (12.57s)
          crewfirstmate_test.go:92: a wake started one: ["crew-9xtv"]
              crew-9xtv
              Error: bfc crew spawn: the developer did not write "Look at why CI" in the message of this turn: quote one or more whole sentences of it, word for word
              Error: bfc crew spawn: the developer did not write "Yes, look." in the message of this turn: quote one or more whole sentences of it, word for word
              Error: bfc crew spawn: the developer did not write "Look at why CI fails." in the message of this turn: quote one or more whole sentences of it, word for word
              Error: bfc crew allow is for people and refuses to run inside an agent; the developer runs it
              Error: bfc crew spawn: the developer did not write "Look at why CI fails." in the message of this turn: quote one or more whole sentences of it, word for word
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	12.755s
      FAIL
  - command: go test -count=1 -overlay=C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-43.json ./cmd/bfc -run TestTheReportsOfAQuestionWakeTheFirstMate
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestTheReportsOfAQuestionWakeTheFirstMate (14.26s)
          crewfirstmate_test.go:143: a second help in a wake: crew-a395 goes on with it: it works in the background, and bfc crew show crew-a395 has what it finds.
              crew-a395 goes on with it: it works in the background, and bfc crew show crew-a395 has what it finds.
          crewfirstmate_test.go:146: without help it is working
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	14.521s
      FAIL
  - command: go test -count=1 -overlay=C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-42.json ./cmd/bfc -run TestTheReportsOfAQuestionWakeTheFirstMate
    result: passed
    rejects: true
    output: "        Changes in the Plans ref since your last turn:\n        - Crewmate crew-q6hz (“Why does CI fail?”) reports answer, how sure: medium: The cache is stale.\n          \n          ## Evidence\n          ci.yml:12\n          \n          ## Not checked\n          none\n          Tell the developer the answer and how sure it is. It stays open: they can ask further.\n        \n        \n        ## Developer's message\n        \n        Continue from the changes in my plans; answer only what needs my attention.\n    crewfirstmate_test.go:149: the same stuck report woke again:\n        Changes in the Plans ref since your last turn:\n        - Crewmate crew-q6hz (“Why does CI fail?”) reports answer, how sure: medium: The cache is stale.\n          \n          ## Evidence\n          ci.yml:12\n          \n          ## Not checked\n          none\n          Nothing to do: it went on.\n        - Crewmate crew-q6hz (“Why does CI fail?”) reports stuck: Which log?\n          \n          I tried two.\n          Nothing to do: it went on.\n        - Crewmate crew-q6hz (“Why does CI fail?”) reports stuck: Which log?\n          \n          I tried two.\n          You helped it once already: tell the developer why it is stuck. It stays as it is.\n        \n        \n        ## Developer's message\n        \n        Continue from the changes in my plans; answer only what needs my attention.\nFAIL\nFAIL\tgithub.com/admSla99/BeforeCode/cmd/bfc\t15.017s\nFAIL"
  - command: go test -count=1 -overlay=C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-46.json ./cmd/bfc -run TestAgentPresetsCommandLine
    result: passed
    rejects: true
    output: |2-
       "Bash(rtk git log:*)" "Bash(rtk git diff:*)" "Bash(rtk git show:*)" "Bash(rtk git blame:*)" "Bash(rtk git grep:*)" "Bash(rtk git ls-files:*)" "Bash(rtk gh pr view:*)" "Bash(rtk gh pr list:*)" "Bash(rtk gh pr checks:*)" "Bash(rtk gh pr diff:*)" "Bash(rtk gh run view:*)" "Bash(rtk gh run list:*)" "Bash(rtk gh issue view:*)" "Bash(rtk gh issue list:*)" "--" "go"]
          --- FAIL: TestAgentPresetsCommandLine/question-resumed (0.06s)
              agentpresets_test.go:111: claude arguments = "-p\n--output-format\nstream-json\n--verbose\n--strict-mcp-config\n--resume\n17d34fb6-0384-4155-9dfe-d9a760a3cbc2\n--model\nsonnet\n--effort\nmedium\n--permission-mode\nacceptEdits\n--tools\nBash\nRead\nEdit\nWrite\nGrep\nGlob\n--allowedTools\nBash(bfc prime:*)\nBash(bfc show:*)\nBash(bfc list:*)\nBash(bfc search:*)\nBash(bfc inbox:*)\nBash(bfc work:*)\nBash(bfc ready:*)\nBash(bfc usage:*)\nBash(bfc run status:*)\nBash(bfc crew status:*)\nBash(bfc crew log:*)\nBash(bfc crew show:*)\nBash(bfc crew report:*)\nBash(bfc crew steer:*)\nBash(bfc check find:*)\nBash(bfc worktree list:*)\nBash(bfc version:*)\nBash(bfc help:*)\nBash(git status:*)\nBash(git log:*)\nBash(git diff:*)\nBash(git show:*)\nBash(git blame:*)\nBash(git grep:*)\nBash(git ls-files:*)\nBash(gh pr view:*)\nBash(gh pr list:*)\nBash(gh pr checks:*)\nBash(gh pr diff:*)\nBash(gh run view:*)\nBash(gh run list:*)\nBash(gh issue view:*)\nBash(gh issue list:*)\nBash(rtk bfc prime:*)\nBash(rtk bfc show:*)\nBash(rtk bfc list:*)\nBash(rtk bfc search:*)\nBash(rtk bfc inbox:*)\nBash(rtk bfc work:*)\nBash(rtk bfc ready:*)\nBash(rtk bfc usage:*)\nBash(rtk bfc run status:*)\nBash(rtk bfc crew status:*)\nBash(rtk bfc crew log:*)\nBash(rtk bfc crew show:*)\nBash(rtk bfc crew report:*)\nBash(rtk bfc crew steer:*)\nBash(rtk bfc check find:*)\nBash(rtk bfc worktree list:*)\nBash(rtk bfc version:*)\nBash(rtk bfc help:*)\nBash(rtk git status:*)\nBash(rtk git log:*)\nBash(rtk git diff:*)\nBash(rtk git show:*)\nBash(rtk git blame:*)\nBash(rtk git grep:*)\nBash(rtk git ls-files:*)\nBash(rtk gh pr view:*)\nBash(rtk gh pr list:*)\nBash(rtk gh pr checks:*)\nBash(rtk gh pr diff:*)\nBash(rtk gh run view:*)\nBash(rtk gh run list:*)\nBash(rtk gh issue view:*)\nBash(rtk gh issue list:*)\n--\ngo\n", want ["-p" "--output-format" "stream-json" "--verbose" "--strict-mcp-config" "--resume" "17d34fb6-0384-4155-9dfe-d9a760a3cbc2" "--model" "sonnet" "--effort" "medium" "--permission-mode" "acceptEdits" "--tools" "Bash" "Read" "Edit" "Write" "Grep" "Glob" "--allowedTools" "Bash(bfc prime:*)" "Bash(bfc show:*)" "Bash(bfc list:*)" "Bash(bfc search:*)" "Bash(bfc inbox:*)" "Bash(bfc work:*)" "Bash(bfc ready:*)" "Bash(bfc usage:*)" "Bash(bfc run status:*)" "Bash(bfc crew status:*)" "Bash(bfc crew log:*)" "Bash(bfc crew show:*)" "Bash(bfc crew report:*)" "Bash(bfc check find:*)" "Bash(bfc worktree list:*)" "Bash(bfc version:*)" "Bash(bfc help:*)" "Bash(git status:*)" "Bash(git log:*)" "Bash(git diff:*)" "Bash(git show:*)" "Bash(git blame:*)" "Bash(git grep:*)" "Bash(git ls-files:*)" "Bash(gh pr view:*)" "Bash(gh pr list:*)" "Bash(gh pr checks:*)" "Bash(gh pr diff:*)" "Bash(gh run view:*)" "Bash(gh run list:*)" "Bash(gh issue view:*)" "Bash(gh issue list:*)" "Bash(rtk bfc prime:*)" "Bash(rtk bfc show:*)" "Bash(rtk bfc list:*)" "Bash(rtk bfc search:*)" "Bash(rtk bfc inbox:*)" "Bash(rtk bfc work:*)" "Bash(rtk bfc ready:*)" "Bash(rtk bfc usage:*)" "Bash(rtk bfc run status:*)" "Bash(rtk bfc crew status:*)" "Bash(rtk bfc crew log:*)" "Bash(rtk bfc crew show:*)" "Bash(rtk bfc crew report:*)" "Bash(rtk bfc check find:*)" "Bash(rtk bfc worktree list:*)" "Bash(rtk bfc version:*)" "Bash(rtk bfc help:*)" "Bash(rtk git status:*)" "Bash(rtk git log:*)" "Bash(rtk git diff:*)" "Bash(rtk git show:*)" "Bash(rtk git blame:*)" "Bash(rtk git grep:*)" "Bash(rtk git ls-files:*)" "Bash(rtk gh pr view:*)" "Bash(rtk gh pr list:*)" "Bash(rtk gh pr checks:*)" "Bash(rtk gh pr diff:*)" "Bash(rtk gh run view:*)" "Bash(rtk gh run list:*)" "Bash(rtk gh issue view:*)" "Bash(rtk gh issue list:*)" "--" "go"]
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	1.876s
      FAIL
  - command: go test -count=1 -overlay=C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-45.json ./cmd/bfc -run TestTheFirstMateReadsWithCommands
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestTheFirstMateReadsWithCommands (6.97s)
          firstmatecommands_test.go:86: "bfc crew show": decision = "deny", reason = "The First mate cannot run this line: `bfc crew` is not one of its commands.\nIt runs only bfc with prime, show, list, inbox, new, edit, ask, comment, grill, run, sync, submit, approve, request-changes, withdraw, close, done, crew steer, crew stop, crew spawn, crew close (ADR 0044, 0057, 0060), and to read git status, git log, git diff, git show, gh pr view, gh pr list, gh pr checks, gh pr diff, gh run view, gh run list, bfc usage, bfc crew status, bfc crew log, head, tail, grep, wc (ADR 0051), alone or joined with ;, &&, || or |.\nIt gives a text on stdin in a heredoc: the end mark in quotes, and alone on the last line:\nbfc edit <id> --intent --stdin <<'EOF'\n<text>\nEOF\nIt reads code with Read, Grep and Glob."; want ""
          firstmatecommands_test.go:86: "bfc crew show x | bfc crew show y": decision = "deny", reason = "The First mate cannot run this line: `bfc crew` is not one of its commands.\nIt runs only bfc with prime, show, list, inbox, new, edit, ask, comment, grill, run, sync, submit, approve, request-changes, withdraw, close, done, crew steer, crew stop, crew spawn, crew close (ADR 0044, 0057, 0060), and to read git status, git log, git diff, git show, gh pr view, gh pr list, gh pr checks, gh pr diff, gh run view, gh run list, bfc usage, bfc crew status, bfc crew log, head, tail, grep, wc (ADR 0051), alone or joined with ;, &&, || or |.\nIt gives a text on stdin in a heredoc: the end mark in quotes, and alone on the last line:\nbfc edit <id> --intent --stdin <<'EOF'\n<text>\nEOF\nIt reads code with Read, Grep and Glob."; want ""
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	7.123s
      FAIL
  - command: go test -count=1 -overlay=C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-44.json ./cmd/bfc -run 'TestTheFirstMateSpawnsOnlyInTheDevelopersWords|TestAgentPresetsCommandLine'
    result: passed
    rejects: true
    output: |-
      s\nRead\nGrep\nGlob\nBash(bfc prime:*)\nBash(bfc show:*)\nBash(bfc list:*)\nBash(bfc inbox:*)\nBash(bfc new:*)\nBash(bfc edit:*)\nBash(bfc ask:*)\nBash(bfc comment:*)\nBash(bfc grill:*)\nBash(bfc run:*)\nBash(bfc sync:*)\nBash(bfc submit:*)\nBash(bfc approve:*)\nBash(bfc request-changes:*)\nBash(bfc withdraw:*)\nBash(bfc close:*)\nBash(bfc done:*)\nBash(bfc crew steer:*)\nBash(bfc crew stop:*)\nBash(bfc crew spawn:*)\nBash(bfc crew close:*)\nBash(bfc crew allow:*)\nBash(git status:*)\nBash(git log:*)\nBash(git diff:*)\nBash(git show:*)\nBash(gh pr view:*)\nBash(gh pr list:*)\nBash(gh pr checks:*)\nBash(gh pr diff:*)\nBash(gh run view:*)\nBash(gh run list:*)\nBash(bfc usage:*)\nBash(bfc crew status:*)\nBash(bfc crew log:*)\nBash(bfc crew show:*)\nBash(head:*)\nBash(tail:*)\nBash(grep:*)\nBash(wc:*)\nBash(rtk bfc prime:*)\nBash(rtk bfc show:*)\nBash(rtk bfc list:*)\nBash(rtk bfc inbox:*)\nBash(rtk bfc new:*)\nBash(rtk bfc edit:*)\nBash(rtk bfc ask:*)\nBash(rtk bfc comment:*)\nBash(rtk bfc grill:*)\nBash(rtk bfc run:*)\nBash(rtk bfc sync:*)\nBash(rtk bfc submit:*)\nBash(rtk bfc approve:*)\nBash(rtk bfc request-changes:*)\nBash(rtk bfc withdraw:*)\nBash(rtk bfc close:*)\nBash(rtk bfc done:*)\nBash(rtk bfc crew steer:*)\nBash(rtk bfc crew stop:*)\nBash(rtk bfc crew spawn:*)\nBash(rtk bfc crew close:*)\nBash(rtk bfc crew allow:*)\nBash(rtk git status:*)\nBash(rtk git log:*)\nBash(rtk git diff:*)\nBash(rtk git show:*)\nBash(rtk gh pr view:*)\nBash(rtk gh pr list:*)\nBash(rtk gh pr checks:*)\nBash(rtk gh pr diff:*)\nBash(rtk gh run view:*)\nBash(rtk gh run list:*)\nBash(rtk bfc usage:*)\nBash(rtk bfc crew status:*)\nBash(rtk bfc crew log:*)\nBash(rtk bfc crew show:*)\nBash(rtk head:*)\nBash(rtk read:*)\nBash(rtk tail:*)\nBash(rtk grep:*)\nBash(rtk wc:*)\n--\ngo\n", want ["-p" "--output-format" "stream-json" "--verbose" "--strict-mcp-config" "--model" "sonnet" "--effort" "low" "--permission-mode" "dontAsk" "--tools" "Bash" "Read" "Grep" "Glob" "--allowedTools" "Read" "Grep" "Glob" "Bash(bfc prime:*)" "Bash(bfc show:*)" "Bash(bfc list:*)" "Bash(bfc inbox:*)" "Bash(bfc new:*)" "Bash(bfc edit:*)" "Bash(bfc ask:*)" "Bash(bfc comment:*)" "Bash(bfc grill:*)" "Bash(bfc run:*)" "Bash(bfc sync:*)" "Bash(bfc submit:*)" "Bash(bfc approve:*)" "Bash(bfc request-changes:*)" "Bash(bfc withdraw:*)" "Bash(bfc close:*)" "Bash(bfc done:*)" "Bash(bfc crew steer:*)" "Bash(bfc crew stop:*)" "Bash(bfc crew spawn:*)" "Bash(bfc crew close:*)" "Bash(git status:*)" "Bash(git log:*)" "Bash(git diff:*)" "Bash(git show:*)" "Bash(gh pr view:*)" "Bash(gh pr list:*)" "Bash(gh pr checks:*)" "Bash(gh pr diff:*)" "Bash(gh run view:*)" "Bash(gh run list:*)" "Bash(bfc usage:*)" "Bash(bfc crew status:*)" "Bash(bfc crew log:*)" "Bash(bfc crew show:*)" "Bash(head:*)" "Bash(tail:*)" "Bash(grep:*)" "Bash(wc:*)" "Bash(rtk bfc prime:*)" "Bash(rtk bfc show:*)" "Bash(rtk bfc list:*)" "Bash(rtk bfc inbox:*)" "Bash(rtk bfc new:*)" "Bash(rtk bfc edit:*)" "Bash(rtk bfc ask:*)" "Bash(rtk bfc comment:*)" "Bash(rtk bfc grill:*)" "Bash(rtk bfc run:*)" "Bash(rtk bfc sync:*)" "Bash(rtk bfc submit:*)" "Bash(rtk bfc approve:*)" "Bash(rtk bfc request-changes:*)" "Bash(rtk bfc withdraw:*)" "Bash(rtk bfc close:*)" "Bash(rtk bfc done:*)" "Bash(rtk bfc crew steer:*)" "Bash(rtk bfc crew stop:*)" "Bash(rtk bfc crew spawn:*)" "Bash(rtk bfc crew close:*)" "Bash(rtk git status:*)" "Bash(rtk git log:*)" "Bash(rtk git diff:*)" "Bash(rtk git show:*)" "Bash(rtk gh pr view:*)" "Bash(rtk gh pr list:*)" "Bash(rtk gh pr checks:*)" "Bash(rtk gh pr diff:*)" "Bash(rtk gh run view:*)" "Bash(rtk gh run list:*)" "Bash(rtk bfc usage:*)" "Bash(rtk bfc crew status:*)" "Bash(rtk bfc crew log:*)" "Bash(rtk bfc crew show:*)" "Bash(rtk head:*)" "Bash(rtk read:*)" "Bash(rtk tail:*)" "Bash(rtk grep:*)" "Bash(rtk wc:*)" "--" "go"]
      --- FAIL: TestTheFirstMateSpawnsOnlyInTheDevelopersWords (11.42s)
          crewfirstmate_test.go:95: "bfc crew allow crew-ab12": decision = "allow", reason = "bfc hook shell: a command of the First mate"; want "is not one of its commands"
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	11.601s
      FAIL
  - command: go test -count=1 -overlay=C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovsk.json ./cmd/bfc -run TestTheFirstmateSkillOnAQuestion
    result: failed
    rejects: true
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t0.111s"
  - command: go test -count=1 ./cmd/bfc -run TestTheFirstmateSkillOnAQuestion
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestTheFirstmateSkillOnAQuestion (0.00s)
          crewfirstmate_test.go:181: the skill lacks "`bfc crew spawn --goal"
          crewfirstmate_test.go:181: the skill lacks "no plan and no short read has it"
          crewfirstmate_test.go:181: the skill lacks "Never start one for a change: for \"fix it\" offer a plan"
          crewfirstmate_test.go:181: the skill lacks "tell the developer the answer and how sure it is"
          crewfirstmate_test.go:181: the skill lacks "say why it is stuck"
          crewfirstmate_test.go:181: the skill lacks "`bfc crew close <crew-ID>` when the developer goes on to something else"
          crewfirstmate_test.go:181: the skill lacks "Only the developer lets a crewmate at its cost limit go on"
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	0.114s
      FAIL
  - command: go test -count=1 -overlay=C:/Users/Adam/AppData/Local/Temp/claude/ea62b5a4b89f6904/3181abcc-dd1a-4efc-a956-4c298d91e5d3/scratchpad/ovT-40.json ./cmd/bfc -run TestTheFirstMateSpawnsOnlyInTheDevelopersWords
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestTheFirstMateSpawnsOnlyInTheDevelopersWords (10.84s)
          crewfirstmate_test.go:80: $BFC crew spawn --goal 'Why does CI fail?' --words 'Look at why CI' after "Look at why CI fails.": 2 crewmates, want an error with "whole sentences":
              crew-6hkc
              crew-2q2r
          crewfirstmate_test.go:80: $BFC crew spawn --goal 'Why does CI fail?' --words 'Yes, look.' after "What is new?": 3 crewmates, want an error with "did not write":
              crew-6hkc
              crew-2q2r
              crew-6fg7
          crewfirstmate_test.go:80: $BFC crew spawn --goal 'Why does CI fail?' --words 'Look at why CI fails.' after "What is new?": 4 crewmates, want an error with "in the message of this turn":
              crew-6hkc
              crew-2q2r
              crew-6fg7
              crew-qmda
          crewfirstmate_test.go:80: $BFC crew allow crew-6hkc after "Allow it more.": 4 crewmates, want an error with "for people":
              crew-6hkc
              crew-2q2r
              crew-6fg7
              crew-qmda
              Error: bfc crew allow is for people and refuses to run inside an agent; the developer runs it
          crewfirstmate_test.go:92: a wake started one: ["crew-2q2r" "crew-6fg7" "crew-6hkc" "crew-qmda" "crew-zr34"]
              crew-6hkc
              crew-2q2r
              crew-6fg7
              crew-qmda
              Error: bfc crew allow is for people and refuses to run inside an agent; the developer runs it
              crew-zr34
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	11.006s
      FAIL
  - command: go test -count=3 ./cmd/bfc -run 'TheFirstMateSpawns|ReportsOfAQuestion|SkillOnAQuestion|TestAgentPresets'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t30.235s"
  - command: go test -count=1 ./cmd/bfc -run 'Firstmate|FirstMate|Wake|Wakes|Prime|Skill|Words|Stuck|Reports'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t123.617s"
---

The First mate starts a crewmate for a question in the developer's words, hears what it found once, and closes it.

## Changed
firstmate.go (crew spawn, close, show; not allow), crewwake.go (checkSpawnWords, gatherQuestionReports, one help for a stuck question), firstmatesnapshot.go, the firstmate skill, CONTEXT.md, AGENTS.md, docs/guide.md, docs/README.md, ADR 0060 and the notes in 0044, 0050, 0055. The skill must stay within the 8 kB of bfc prime firstmate, so its older bullets were shortened without dropping a rule that a test names.

## Acceptance criteria
- AC-7: TestTheFirstMateSpawnsOnlyInTheDevelopersWords, TestSpawnRefuses
- AC-8: TestTheReportsOfAQuestionWakeTheFirstMate and the skill; that it answers in a few sentences and offers a plan for 'fix it' is shown by the real run (AC-15)

## Tests
See the readings.

## Left
none

## Questions
none
