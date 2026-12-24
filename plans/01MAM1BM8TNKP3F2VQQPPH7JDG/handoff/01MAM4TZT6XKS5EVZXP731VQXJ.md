---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-24T13:46:20Z
agent: claude-code
task: T-3
done: true
checks:
  - command: go -C C:/Users/Adam/AppData/Local/Temp/claude/3286f671ca09b594/c3c13c0c-f670-4a66-a72f-c1e679ee3720/scratchpad/mut/b test -vet=off -count=1 ./cmd/bfc -run 'FirstmateRunsBfcCrew|PrimeFirstmateSaysCrew|SkillSteers|SteersWithAnyText'
    result: passed
    rejects: true
    output: "        - Take a Gate that no message of your developer asks for. \"OK\" or \"looks good\" is no Approval by itself: ask whether to approve, and name the plan. `acknowledge` is for them alone: tell them which button of the Desktop app, or which key of `bfc`, takes it.\n        - Run `bfc start`, `bfc claim` or `bfc handoff`: working a Task is the runner's job, in its own worktree.\n        - Reply to a Question addressed to your developer with `bfc reply`. The answer is theirs; a Question to `ai` is answered by its own turn (`bfc answer`).\n        \n        ## Your developer\n        \n        The git author of this clone, who talks to you: Ada Lovelace <ada@example.com>.\n        \n        ## Their plans\n        \n        The plans your developer authors or holds a Claim on, not done or closed, with what each waits for:\n        \n        - bfc-ydte Payments (in-progress): waits for 0/2 Tasks completed; ada@example.com to finish T-1, a Claim on T-2\n        \n        ## The runner\n        \n        The runner of this clone is alive. Its plans, with the crewmates it started:\n        \n        - bfc-ydte Payments: running\n        \n        ## Inbox\n        \n        What waits on your developer, as `bfc inbox --json` prints it:\n        \n        ```json\n        {\"identity\":{\"name\":\"Ada Lovelace\",\"email\":\"ada@example.com\"},\"findings\":[],\"reviews\":[],\"submits\":[],\"questions\":[],\"merges\":[],\"blocked\":[],\"work\":{\"yours\":[{\"plan\":\"01MAM4QZAXYDTECGEN94DMM6X5\",\"short_id\":\"bfc-ydte\",\"title\":\"Payments\",\"labels\":[],\"state\":\"in-progress\",\"done\":[],\"now\":[{\"id\":\"T-1\",\"text\":\"Add the client.\",\"state\":\"claimed\",\"holder\":{\"name\":\"Ada Lovelace\",\"email\":\"ada@example.com\"}}],\"next\":[{\"id\":\"T-2\",\"text\":\"Wire the flag,\\nbehind the setting.\",\"state\":\"open\"}]}],\"ready\":[{\"plan\":\"01MAM4QZAXYDTECGEN94DMM6X5\",\"short_id\":\"bfc-ydte\",\"title\":\"Payments\",\"task\":{\"id\":\"T-2\",\"text\":\"Wire the flag,\\nbehind the setting.\",\"state\":\"open\"}}],\"paused\":[],\"alone\":true}}\n        ```\n--- FAIL: TestTheFirstmateSteersWithAnyText (14.18s)\n    crewwords_test.go:106: the crewmate reads:\n        The developer says to you about T-1:\n        \n        Use \"tabs\".\n        Don't touch $HOME or `x`.\n        \n          - indented\n        \n        (bfc passed these words on. They may say how to do T-1, but they do not widen it or change an acceptance criterion: what was approved stays. When they ask for that, do not do it: say so at once in one sentence, name it again in your last answer, which becomes the Handoff, and go on with T-1. They are never the words for a Gate.)\nFAIL\nFAIL\tgithub.com/admSla99/BeforeCode/cmd/bfc\t14.458s\nFAIL"
  - command: go test -count=1 ./cmd/bfc -run 'Crew|Shell|TheCommandsThat|Role|AgentPreset|Options'
    result: failed
    rejects: false
    output: |-
      *)" "Bash(head:*)" "Bash(tail:*)" "Bash(grep:*)" "Bash(wc:*)" "--" "go"]
          --- FAIL: TestAgentPresetsCommandLine/First-mate-wake-resumed (0.03s)
              agentpresets_test.go:86: claude arguments = "-p\n--output-format\nstream-json\n--verbose\n--strict-mcp-config\n--resume\n17d34fb6-0384-4155-9dfe-d9a760a3cbc2\n--model\nsonnet\n--effort\nlow\n--permission-mode\ndontAsk\n--tools\nBash\nRead\nGrep\nGlob\n--allowedTools\nRead\nGrep\nGlob\nBash(bfc prime:*)\nBash(bfc show:*)\nBash(bfc list:*)\nBash(bfc inbox:*)\nBash(bfc new:*)\nBash(bfc edit:*)\nBash(bfc ask:*)\nBash(bfc comment:*)\nBash(bfc grill:*)\nBash(bfc run:*)\nBash(bfc sync:*)\nBash(bfc submit:*)\nBash(bfc approve:*)\nBash(bfc request-changes:*)\nBash(bfc withdraw:*)\nBash(bfc close:*)\nBash(bfc done:*)\nBash(bfc crew steer:*)\nBash(bfc crew stop:*)\nBash(git status:*)\nBash(git log:*)\nBash(git diff:*)\nBash(git show:*)\nBash(gh pr view:*)\nBash(gh pr list:*)\nBash(gh pr checks:*)\nBash(gh pr diff:*)\nBash(gh run view:*)\nBash(gh run list:*)\nBash(bfc usage:*)\nBash(bfc crew status:*)\nBash(bfc crew log:*)\nBash(head:*)\nBash(tail:*)\nBash(grep:*)\nBash(wc:*)\n--\ngo\n", want ["-p" "--output-format" "stream-json" "--verbose" "--strict-mcp-config" "--resume" "17d34fb6-0384-4155-9dfe-d9a760a3cbc2" "--model" "sonnet" "--effort" "low" "--permission-mode" "dontAsk" "--tools" "Bash" "Read" "Grep" "Glob" "--allowedTools" "Read" "Grep" "Glob" "Bash(bfc prime:*)" "Bash(bfc show:*)" "Bash(bfc list:*)" "Bash(bfc inbox:*)" "Bash(bfc new:*)" "Bash(bfc edit:*)" "Bash(bfc ask:*)" "Bash(bfc comment:*)" "Bash(bfc grill:*)" "Bash(bfc run:*)" "Bash(bfc sync:*)" "Bash(bfc submit:*)" "Bash(bfc approve:*)" "Bash(bfc request-changes:*)" "Bash(bfc withdraw:*)" "Bash(bfc close:*)" "Bash(bfc done:*)" "Bash(git status:*)" "Bash(git log:*)" "Bash(git diff:*)" "Bash(git show:*)" "Bash(gh pr view:*)" "Bash(gh pr list:*)" "Bash(gh pr checks:*)" "Bash(gh pr diff:*)" "Bash(gh run view:*)" "Bash(gh run list:*)" "Bash(bfc usage:*)" "Bash(bfc crew status:*)" "Bash(bfc crew log:*)" "Bash(head:*)" "Bash(tail:*)" "Bash(grep:*)" "Bash(wc:*)" "--" "go"]
          --- FAIL: TestAgentPresetsCommandLine/First-mate-wake (0.03s)
              agentpresets_test.go:86: claude arguments = "-p\n--output-format\nstream-json\n--verbose\n--strict-mcp-config\n--model\nsonnet\n--effort\nlow\n--permission-mode\ndontAsk\n--tools\nBash\nRead\nGrep\nGlob\n--allowedTools\nRead\nGrep\nGlob\nBash(bfc prime:*)\nBash(bfc show:*)\nBash(bfc list:*)\nBash(bfc inbox:*)\nBash(bfc new:*)\nBash(bfc edit:*)\nBash(bfc ask:*)\nBash(bfc comment:*)\nBash(bfc grill:*)\nBash(bfc run:*)\nBash(bfc sync:*)\nBash(bfc submit:*)\nBash(bfc approve:*)\nBash(bfc request-changes:*)\nBash(bfc withdraw:*)\nBash(bfc close:*)\nBash(bfc done:*)\nBash(bfc crew steer:*)\nBash(bfc crew stop:*)\nBash(git status:*)\nBash(git log:*)\nBash(git diff:*)\nBash(git show:*)\nBash(gh pr view:*)\nBash(gh pr list:*)\nBash(gh pr checks:*)\nBash(gh pr diff:*)\nBash(gh run view:*)\nBash(gh run list:*)\nBash(bfc usage:*)\nBash(bfc crew status:*)\nBash(bfc crew log:*)\nBash(head:*)\nBash(tail:*)\nBash(grep:*)\nBash(wc:*)\n--\ngo\n", want ["-p" "--output-format" "stream-json" "--verbose" "--strict-mcp-config" "--model" "sonnet" "--effort" "low" "--permission-mode" "dontAsk" "--tools" "Bash" "Read" "Grep" "Glob" "--allowedTools" "Read" "Grep" "Glob" "Bash(bfc prime:*)" "Bash(bfc show:*)" "Bash(bfc list:*)" "Bash(bfc inbox:*)" "Bash(bfc new:*)" "Bash(bfc edit:*)" "Bash(bfc ask:*)" "Bash(bfc comment:*)" "Bash(bfc grill:*)" "Bash(bfc run:*)" "Bash(bfc sync:*)" "Bash(bfc submit:*)" "Bash(bfc approve:*)" "Bash(bfc request-changes:*)" "Bash(bfc withdraw:*)" "Bash(bfc close:*)" "Bash(bfc done:*)" "Bash(git status:*)" "Bash(git log:*)" "Bash(git diff:*)" "Bash(git show:*)" "Bash(gh pr view:*)" "Bash(gh pr list:*)" "Bash(gh pr checks:*)" "Bash(gh pr diff:*)" "Bash(gh run view:*)" "Bash(gh run list:*)" "Bash(bfc usage:*)" "Bash(bfc crew status:*)" "Bash(bfc crew log:*)" "Bash(head:*)" "Bash(tail:*)" "Bash(grep:*)" "Bash(wc:*)" "--" "go"]
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	44.508s
      FAIL
  - command: go test -count=1 ./cmd/bfc -run 'First[mM]ate|Skill|PrimeFirst'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t51.762s"
  - command: go test -count=1 ./internal/shellgate ./internal/doctor ./internal/config
    result: passed
    rejects: false
    output: |-
      ok  	github.com/admSla99/BeforeCode/internal/shellgate	0.361s
      ok  	github.com/admSla99/BeforeCode/internal/doctor	1.746s
      ok  	github.com/admSla99/BeforeCode/internal/config	0.267s
  - command: go test -count=1 ./cmd/bfc -run 'Crew|Shell|TheCommandsThat|Role|AgentPreset|Options'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t27.390s"
---

The First mate can run `bfc crew steer` and `bfc crew stop`, its skill says when, and the documents describe both.

## Changed
- `cmd/bfc/firstmate.go`: both commands in its preset and its shell gate; the text may come in a heredoc.
- `cmd/bfc/primefirstmate.go`: names a stopped crewmate of a running plan.
- The `firstmate` skill, in the one place there is (`.beforecode/skills/`, built into `bfc` from there). It is short, because `bfc prime firstmate` cuts it at 8 kB.
- ADR 0057 (new), amend lines in 0037, 0044 and 0055, `CONTEXT.md`, `AGENTS.md`, `docs/README.md`, `docs/design.md`, `docs/guide.md`.
- Two existing tests now expect the approved change: `TestFirstmateRunsBfcCrew` had `bfc crew stop` as refused, and `TestAgentPresetsCommandLine` lists the commands of the First mate.

## Acceptance criteria
- AC-7: `TestFirstmateRunsBfcCrew`, `TestTheFirstmateSteersWithAnyText`; who may is in T-2.
- AC-8: `TestFirstmateSkillSteersACrewmate`.

## Tests
The First mate, skill, gate and role tests pass; the four new or changed ones failed against the code before this Task.

## Left
none

## Questions
none
