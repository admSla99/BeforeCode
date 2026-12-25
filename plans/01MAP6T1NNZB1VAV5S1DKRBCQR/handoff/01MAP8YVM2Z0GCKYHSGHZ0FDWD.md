---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-25T09:36:50Z
agent: claude-code
task: T-2
done: true
checks:
  - command: go test -count=1 ./cmd/bfc -run 'TheJudgesRead|TestAgentPresetsCommandLine|TestChangeReview|TestReview'
    result: passed
    rejects: true
    output: |-
      Line/Change-review (0.04s)
              agentpresets_test.go:96: claude arguments = "-p\n--output-format\nstream-json\n--verbose\n--strict-mcp-config\n--model\nsonnet\n--effort\nhigh\n--tools\nBash\nRead\nGrep\nGlob\n--allowedTools\nRead\nGrep\nGlob\nBash(git diff:*)\nBash(git log:*)\nBash(git show:*)\nBash(git range-diff:*)\nBash(bfc show:*)\n--\nYou review the change of the plan bfc-7k2m before its pull request exists. You did not write it and have not seen it before; judge it from what you read, not from what the author says.\n\nYour working directory is a read-only checkout of the plan branch at head. Read in this order:\n1. `bfc show bfc-7k2m`: plan.md with its acceptance criteria (AC-1, AC-2, …), and the Handoffs of the Tasks with their Evidence, the checks that were run.\n2. `git diff base head`: the whole change. `git log --stat base..head` lists its commits. Read the files in the checkout with Read, Grep and Glob.\n\nJudge whether the change does what the acceptance criteria say, whether it is correct, and whether the checks of the Evidence cover it. A Review finding is `blocking` when a criterion is not met, the code is wrong, a check that should exist is missing or the change breaks something; everything else you notice is `advice`. Give a file and a line where you can. Report only what you found in the change: no praise, no repeated findings.\n\nChange no file and run no command except `git diff`, `git log`, `git show`, `git range-diff` and `bfc show`; do not run `bfc review`. End your answer with one ```json fence that holds only this object, and nothing after it:\n\n```json\n{\"verdict\": \"pass\" or \"blocking\", \"summary\": \"<two or three sentences>\", \"findings\": [{\"severity\": \"blocking\" or \"advice\", \"file\": \"<path>\", \"line\": <number>, \"text\": \"<what is wrong and why>\"}]}\n```\n\nThe verdict is `blocking` exactly when a finding is blocking. `file` and `line` may be left out.\n", want ["-p" "--output-format" "stream-json" "--verbose" "--strict-mcp-config" "--model" "sonnet" "--effort" "high" "--permission-mode" "dontAsk" "--tools" "Bash" "Read" "Grep" "Glob" "--allowedTools" "Read" "Grep" "Glob" "Bash(git diff:*)" "Bash(git log:*)" "Bash(git show:*)" "Bash(git range-diff:*)" "Bash(bfc show:*)" "Bash(RTK_DISABLED=1 git diff:*)" "Bash(RTK_DISABLED=1 git log:*)" "Bash(RTK_DISABLED=1 git show:*)" "Bash(RTK_DISABLED=1 git range-diff:*)" "Bash(rtk bfc show:*)" "--" "You review the change of the plan bfc-7k2m before its pull request exists. You did not write it and have not seen it before; judge it from what you read, not from what the author says.\n\nYour working directory is a read-only checkout of the plan branch at head. Read in this order:\n1. `bfc show bfc-7k2m`: plan.md with its acceptance criteria (AC-1, AC-2, …), and the Handoffs of the Tasks with their Evidence, the checks that were run.\n2. `git diff base head`: the whole change. `git log --stat base..head` lists its commits. Read the files in the checkout with Read, Grep and Glob.\n\nJudge whether the change does what the acceptance criteria say, whether it is correct, and whether the checks of the Evidence cover it. A Review finding is `blocking` when a criterion is not met, the code is wrong, a check that should exist is missing or the change breaks something; everything else you notice is `advice`. Give a file and a line where you can. Report only what you found in the change: no praise, no repeated findings.\n\nChange no file and run no command except `git diff`, `git log`, `git show`, `git range-diff` and `bfc show`; do not run `bfc review`. End your answer with one ```json fence that holds only this object, and nothing after it:\n\n```json\n{\"verdict\": \"pass\" or \"blocking\", \"summary\": \"<two or three sentences>\", \"findings\": [{\"severity\": \"blocking\" or \"advice\", \"file\": \"<path>\", \"line\": <number>, \"text\": \"<what is wrong and why>\"}]}\n```\n\nThe verdict is `blocking` exactly when a finding is blocking. `file` and `line` may be left out."]
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	13.069s
      FAIL
  - command: go test -count=1 ./internal/docscheck -run .
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/docscheck\t0.436s"
  - command: go test -count=1 ./internal/shellgate -run .
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/shellgate\t0.683s"
  - command: go test -count=1 ./cmd/bfc -run 'Judges|AgentPresets|Rtk|ShellHook|Settings|CommandsThat'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t40.670s"
  - command: go test -count=1 ./cmd/bfc -run Check
    result: failed
    rejects: false
    output: |-
      --- FAIL: TestACheckTurnOnlyReadsAndRecords (9.46s)
          checkturn_test.go:66: task = {Prompt:Check pull request #7 against plan bfc-gc3d: run `bfc prime check bfc-gc3d` and follow it. Write `RTK_DISABLED=1` before every `git diff`, `git log` and `git show`, as in `RTK_DISABLED=1 git show HEAD`: without it a hook of the developer may cut the output, and then the command is refused. Run a refused one again with it. Store the result with `bfc check record` and send it with `bfc push`. Change no file, and write nothing to GitHub. End your answer with one line that counts the criteria met, not met and that you could not verify. Session: Tools:[] AllowedTools:[Bash(gh pr view:*) Bash(git fetch:*) Bash(git diff:*) Bash(git log:*) Bash(git show:*) Bash(git cat-file:*) Bash(bfc prime:*) Bash(bfc pull:*) Bash(bfc bootstrap:*) Bash(bfc check record:*) Bash(bfc check find:*) Bash(bfc push:*) Read Grep Glob] MCPConfig: PermissionMode:dontAsk Model: Effort: Dir:C:/Users/Adam/AppData/Local/Temp/TestACheckTurnOnlyReadsAndRecords2830432574/001/repo Env:[BFC_RUN=bfc-gc3d/check] Words:<nil>}; want a new session in the default permission mode
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	55.577s
      FAIL
  - command: go test -count=1 ./cmd/bfc -run Review
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t69.993s"
  - command: go test -count=1 ./cmd/bfc -run 'TestCheck|TestACheck'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t11.308s"
  - command: go test -count=1 ./cmd/bfc -run 'TestDone|TestRun'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t81.566s"
  - command: go test -count=1 ./internal/docscheck -run .
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/internal/docscheck\t0.431s"
  - command: go test -count=1 ./cmd/bfc -run 'FirstMate|Judges|AgentPresets|Rtk'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t16.872s"
  - command: go test -count=1 ./cmd/bfc -run Review
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t66.066s"
  - command: go test -count=1 ./cmd/bfc -run 'Implement|PullRequest'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t71.434s"
---

The Change review and the plan check read the whole diff past rtk, and the real run of AC-8 passed.

## Changed
roles.go (rtkForm in the role table, withRtk), the prompts and dontAsk in changereview.go and checkturn.go, ADR 0059 with notes in ADR 0035 and 0040, design.md, guide.md. Two existing assertions that the review and the check have no permission mode now ask for dontAsk (AC-5).

## Acceptance criteria
AC-5: TestAgentPresetsCommandLine, TestTheJudgesReadTheWholeDiff. AC-8: real run in two throwaway repositories, goes into a pull request comment.

## Tests
The new tests failed before the change and pass now.

## Left
none. Known limit: without bfc setup claude a Task is refused rtk wc, rtk ls and rtk head, which Claude Code permits on its own without rtk; AC-4 allows no more entries.

## Questions
none
