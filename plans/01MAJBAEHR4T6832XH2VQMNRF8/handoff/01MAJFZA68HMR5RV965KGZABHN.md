---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-23T22:22:28Z
agent: claude-code
task: T-1
done: true
checks:
  - command: go test -count=1 ./cmd/bfc -run 'TestShellHookJudgesTheFixSession|TestSessionsThatBfcStartsAreMarked'
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestShellHookJudgesTheFixSessionLikeATask (4.40s)
          hookshell_test.go:669: "npm ci": decision = "", reason = ""; want allow
          hookshell_test.go:669: "go test ./...": decision = "", reason = ""; want allow
          hookshell_test.go:669: "node --check x.mjs": decision = "", reason = ""; want allow
          hookshell_test.go:669: "git add a.go": decision = "", reason = ""; want allow
          hookshell_test.go:669: "git commit -m x": decision = "", reason = ""; want allow
          hookshell_test.go:677: "git push --force origin bfc-x": the advice "bfc hook shell denied this command (fixed): no force push: git push --force rewrites what the remote has. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, release your Task without --done: it is Blocked in the Inbox with this command and reason." is not the fix session's
          hookshell_test.go:677: "git push origin main": the advice "bfc hook shell denied this command (fixed): no push to the default branch: the refspec main updates the default branch main. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, release your Task without --done: it is Blocked in the Inbox with this command and reason." is not the fix session's
          hookshell_test.go:677: "bfc approve bfc-0z8c": the advice "bfc hook shell denied this command (fixed): no Gate: bfc approve is a Gate, which is for people. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, release your Task without --done: it is Blocked in the Inbox with this command and reason." is not the fix session's
          hookshell_test.go:677: "cat C:/Users/Adam/AppData/Local/Temp/TestShellHookJudgesTheFixSessionLikeATask1479993805/001/repo/main.go": the advice "bfc hook shell denied this command (fixed): no path outside the worktree: C:/Users/Adam/AppData/Local/Temp/TestShellHookJudgesTheFixSessionLikeATask1479993805/001/repo/main.go resolves to C:/Users/Adam/AppData/Local/Temp/TestShellHookJudgesTheFixSessionLikeATask1479993805/001/repo/main.go, outside the worktree C:/Users/Adam/AppData/Local/Temp/bfc-cmd-test323274204/worktrees/repo-e7a6f1dc/bfc-0z8c/T-1 that this session works in; name only paths inside it. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, release your Task without --done: it is Blocked in the Inbox with this command and reason." is not the fix session's
          hookshell_test.go:677: "curl https://example.com/x": the advice "bfc hook shell denied this command (table): `curl https://example.com/x` sends or loads over the network; only a person can permit it, with the entry \"curl\" in gate.allow of the default branch's .beforecode/config.yaml. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, release your Task without --done: it is Blocked in the Inbox with this command and reason." is not the fix session's
      --- FAIL: TestSessionsThatBfcStartsAreMarkedWithBfcRun (0.00s)
          --- FAIL: TestSessionsThatBfcStartsAreMarkedWithBfcRun/a_fix_session_of_the_Change_review (11.32s)
              hookshell_test.go:554: BFC_RUN of the fix session = "bfc-zzzz/T-9", want "bfc-0z8c/review-fix"
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	11.488s
      FAIL
  - command: go build ./...
    result: passed
    rejects: false
    output: ""
  - command: go test -count=3 ./cmd/bfc -run 'TestShellHook|TestSessionsThatBfcStarts|TestUnattendedSessions'
    result: failed
    rejects: false
    output: |-
      --- FAIL: TestShellHookJudgesTheFixSessionLikeATask (6.84s)
          hookshell_test.go:677: "cat C:/Users/Adam/AppData/Local/Temp/TestShellHookJudgesTheFixSessionLikeATask954654997/001/repo/main.go": the advice "bfc hook shell denied this command (fixed): no path outside the worktree: C:/Users/Adam/AppData/Local/Temp/TestShellHookJudgesTheFixSessionLikeATask954654997/001/repo/main.go resolves to C:/Users/Adam/AppData/Local/Temp/TestShellHookJudgesTheFixSessionLikeATask954654997/001/repo/main.go, outside the worktree C:/Users/Adam/AppData/Local/Temp/bfc-cmd-test1499358621/worktrees/repo-d1ca1157/bfc-5w6x/T-1 that this session works in; name only paths inside it. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, leave the finding as it is, and say in your last answer which command was refused and why." is not the fix session's
      --- FAIL: TestShellHookJudgesTheFixSessionLikeATask (4.08s)
          hookshell_test.go:677: "cat C:/Users/Adam/AppData/Local/Temp/TestShellHookJudgesTheFixSessionLikeATask2769808488/001/repo/main.go": the advice "bfc hook shell denied this command (fixed): no path outside the worktree: C:/Users/Adam/AppData/Local/Temp/TestShellHookJudgesTheFixSessionLikeATask2769808488/001/repo/main.go resolves to C:/Users/Adam/AppData/Local/Temp/TestShellHookJudgesTheFixSessionLikeATask2769808488/001/repo/main.go, outside the worktree C:/Users/Adam/AppData/Local/Temp/bfc-cmd-test1499358621/worktrees/repo-d3e3bcce/bfc-5w6x/T-1 that this session works in; name only paths inside it. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, leave the finding as it is, and say in your last answer which command was refused and why." is not the fix session's
      --- FAIL: TestShellHookJudgesTheFixSessionLikeATask (3.67s)
          hookshell_test.go:677: "cat C:/Users/Adam/AppData/Local/Temp/TestShellHookJudgesTheFixSessionLikeATask755392607/001/repo/main.go": the advice "bfc hook shell denied this command (fixed): no path outside the worktree: C:/Users/Adam/AppData/Local/Temp/TestShellHookJudgesTheFixSessionLikeATask755392607/001/repo/main.go resolves to C:/Users/Adam/AppData/Local/Temp/TestShellHookJudgesTheFixSessionLikeATask755392607/001/repo/main.go, outside the worktree C:/Users/Adam/AppData/Local/Temp/bfc-cmd-test1499358621/worktrees/repo-564b550e/bfc-5w6x/T-1 that this session works in; name only paths inside it. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, leave the finding as it is, and say in your last answer which command was refused and why." is not the fix session's
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	57.379s
      FAIL
  - command: go test -count=1 ./cmd/bfc -run 'TestShellHookAllowsNothing|TestUnattendedSessions'
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestShellHookAllowsNothingToAnUnknownSession (4.24s)
          hookshell_test.go:635: "review": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want none
          hookshell_test.go:635: "review-fix-1": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want none
          hookshell_test.go:635: "review-fixes": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want none
          hookshell_test.go:635: "x/review-fix": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want none
          hookshell_test.go:635: "T-": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want none
          hookshell_test.go:635: "T-1/review-fix": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want none
          hookshell_test.go:635: "T-1x": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want none
          hookshell_test.go:635: "new": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want none
          hookshell_test.go:635: "": decision = "allow", reason = "bfc hook shell: no rule refuses it"; want none
          hookshell_test.go:640: a mark without a plan: decision = "allow", reason = "bfc hook shell: no rule refuses it"; want none
      --- FAIL: TestUnattendedSessionsTakeNoGateInWords (5.04s)
          words_test.go:199: bfc ["submit" "bfc-q6gg" "--words" "Approve the plan."]: the refusal lacks "for a person":
              Error: bfc-q6gg is in-review; only a draft can be submitted
          words_test.go:199: bfc ["approve" "bfc-q6gg" "--words" "Approve the plan."] was not refused:
              bfc-q6gg  approved (1 of 1 approvals)
          words_test.go:199: bfc ["approve" "bfc-q6gg" "--words" "Approve the plan."]: the refusal lacks "for a person":
              bfc-q6gg  approved (1 of 1 approvals)
          words_test.go:199: bfc ["approve" "bfc-q6gg" "--words" "Approve the plan."] wrote to the Plans ref
          words_test.go:199: bfc ["request-changes" "bfc-q6gg" "--words" "Approve the plan."]: the refusal lacks "for a person":
              Error: bfc request-changes: bfc-q6gg was approved after the developer wrote that; tell the developer what is there now and ask again
          words_test.go:199: bfc ["withdraw" "bfc-q6gg" "--words" "Approve the plan."]: the refusal lacks "for a person":
              Error: bfc withdraw: bfc-q6gg was approved after the developer wrote that; tell the developer what is there now and ask again
          words_test.go:199: bfc ["close" "bfc-q6gg" "--words" "Approve the plan."]: the refusal lacks "for a person":
              Error: bfc close: bfc-q6gg was approved after the developer wrote that; tell the developer what is there now and ask again
          words_test.go:199: bfc ["done" "bfc-q6gg" "--words" "Approve the plan."]: the refusal lacks "for a person":
              Error: bfc done: bfc-q6gg was approved after the developer wrote that; tell the developer what is there now and ask again
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	5.182s
      FAIL
  - command: go test -count=1 ./cmd/bfc -run 'TestShellHookJudgesTheFixSession|TestSessionsThatBfcStarts'
    result: passed
    rejects: true
    output: |-
      --- FAIL: TestShellHookJudgesTheFixSessionLikeATask (4.00s)
          hookshell_test.go:669: "npm ci": decision = "", reason = ""; want allow
          hookshell_test.go:669: "go test ./...": decision = "", reason = ""; want allow
          hookshell_test.go:669: "node --check x.mjs": decision = "", reason = ""; want allow
          hookshell_test.go:669: "git add a.go": decision = "", reason = ""; want allow
          hookshell_test.go:669: "git commit -m x": decision = "", reason = ""; want allow
          hookshell_test.go:677: "git push --force origin bfc-x": the advice "bfc hook shell denied this command (fixed): no force push: git push --force rewrites what the remote has. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, release your Task without --done: it is Blocked in the Inbox with this command and reason." is not the fix session's
          hookshell_test.go:677: "git push origin main": the advice "bfc hook shell denied this command (fixed): no push to the default branch: the refspec main updates the default branch main. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, release your Task without --done: it is Blocked in the Inbox with this command and reason." is not the fix session's
          hookshell_test.go:677: "bfc approve bfc-1v1e": the advice "bfc hook shell denied this command (fixed): no Gate: bfc approve is a Gate, which is for people. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, release your Task without --done: it is Blocked in the Inbox with this command and reason." is not the fix session's
          hookshell_test.go:677: "cat C:/Users/Adam/AppData/Local/Temp/TestShellHookJudgesTheFixSessionLikeATask1091781298/001/repo/main.go": the advice "bfc hook shell denied this command (fixed): no path outside the worktree: C:/Users/Adam/AppData/Local/Temp/TestShellHookJudgesTheFixSessionLikeATask1091781298/001/repo/main.go resolves to C:/Users/Adam/AppData/Local/Temp/TestShellHookJudgesTheFixSessionLikeATask1091781298/001/repo/main.go, outside the worktree C:/Users/Adam/AppData/Local/Temp/bfc-cmd-test3579234936/worktrees/repo-641de9bf/bfc-1v1e/T-1 that this session works in; name only paths inside it. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, release your Task without --done: it is Blocked in the Inbox with this command and reason." is not the fix session's
          hookshell_test.go:677: "curl https://example.com/x": the advice "bfc hook shell denied this command (table): `curl https://example.com/x` sends or loads over the network; only a person can permit it, with the entry \"curl\" in gate.allow of the default branch's .beforecode/config.yaml. Do not reach the same effect another way, with another command, option or path. If you cannot go on without it, release your Task without --done: it is Blocked in the Inbox with this command and reason." is not the fix session's
      --- FAIL: TestSessionsThatBfcStartsAreMarkedWithBfcRun (0.00s)
          --- FAIL: TestSessionsThatBfcStartsAreMarkedWithBfcRun/a_fix_session_of_the_Change_review (11.10s)
              hookshell_test.go:554: BFC_RUN of the fix session = "bfc-zzzz/T-9", want "bfc-1v1e/review-fix"
      FAIL
      FAIL	github.com/admSla99/BeforeCode/cmd/bfc	11.271s
      FAIL
  - command: go test -count=3 ./cmd/bfc -run 'TestShellHook|TestSessionsThatBfcStarts|TestUnattendedSessions'
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t58.489s"
  - command: go test -count=1 ./cmd/bfc
    result: passed
    rejects: false
    output: "ok  \tgithub.com/admSla99/BeforeCode/cmd/bfc\t411.299s"
  - command: go vet ./cmd/bfc
    result: passed
    rejects: false
    output: ""
---

The fix session of the Change review is marked BFC_RUN=<Short ID>/review-fix and the shell gate treats it like a Task.

## Changed
Commit 319f0a3. reviewFixTask sets the mark; allowedMark in hookshell.go names the two kinds of session that get an allow; denialAdvice gives the fix session its own advice. ADR 0042, CONTEXT.md, docs/design.md and docs/guide.md name the fix session.

## Acceptance criteria
- AC-1: covered, TestSessionsThatBfcStartsAreMarkedWithBfcRun/a_fix_session_of_the_Change_review (bfc review runs with a BFC_RUN of another session)
- AC-2, AC-3, AC-4: covered, TestShellHookJudgesTheFixSessionLikeATask
- AC-5: covered, TestShellHookAllowsNothingToAnUnknownSession, TestShellHookLeavesTheToolListOfOtherSessionsInCharge, TestUnattendedSessionsTakeNoGateInWords (now with review-fix)
- AC-6: covered by a manual run on 2026-12-23 with the real Claude Code 2.1.356 in a throwaway repository with a local bare remote: round 1 blocking (3 findings), the fix session ran npm ci, node --check and npm test and committed, bfc merged it, round 2 passed, no person involved. gate.log has 7 lines of bfc-899f/review-fix (6 allow, 1 deny). The test plan was a draft, because bfc review needs no Approval and no Gate was taken; claude.exempt let the edit hook pass src/ and test/. The lines go into the pull request.

## Tests
go build ./..., go vet ./cmd/bfc, go test -count=1 ./cmd/bfc and the hook tests three times: pass. Each new or edited test was seen to fail against code it should reject.

## Left
none. Seen and out of scope: the gate refused a heredoc that writes JavaScript with a division, because it reads the lone / as the root (ADR 0042 names such refusals); the session went on with other tools.

## Questions
none
