---
author:
  name: admSla99
  email: 188631245+admSla99@users.noreply.github.com
at: 2026-12-22T18:12:44Z
agent: claude-code
task: T-1
done: true
---

The shell gate's reviewer reads the Questions of the session's Task with their answers and knows what bfc push is.

## Changed
Commit a9ba0d5.
- cmd/bfc/hookshell.go: questionText adds the Questions after plan.md (at most 8 KiB, newest kept); the instructions say what an answer settles and what bfc commands are.
- cmd/bfc/implementwork.go: questionLines, shared with retryPrompt, whose output is unchanged.
- ADR 0042 and docs/design.md: what the reviewer is given.

## Acceptance criteria
- AC-1, AC-2: covered by TestShellHookGivesTheReviewerTheQuestionsOfTheTask
- AC-3: covered by TestShellHookBoundsTheQuestionsOfTheTask
- AC-4: covered by TestShellHookTellsTheReviewerWhatAnAnswerSettles
- AC-5: covered by TestShellHookTellsTheReviewerWhatBfcCommandsAre
- AC-6: covered by TestShellHookAsksTheReviewerWhenQuestionsCannotBeRead
- AC-7: covered by TestShellHookDeniesTheFixedCommandsWhateverAnAnswerPermits
- AC-8: covered by TestRetryPromptReadsAsBefore

## Tests
go build ./... and go vet ./cmd/bfc pass. The shell gate, reply, retry and Blocked Task tests of cmd/bfc pass. Each new test passed 3 times in a row and failed against a mutated copy of the code. The full suite and golangci-lint are left to CI.

## Left
none

## Questions
none
